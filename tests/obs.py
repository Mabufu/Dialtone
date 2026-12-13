"""Local integration test. Uses a fake authenticated OBS 5 server and N3 reports."""
import base64
import hashlib
import json
import os
import subprocess
import threading
import time
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
from websockets.sync.server import serve
from websockets.exceptions import ConnectionClosed


def digest(value):
    return base64.b64encode(hashlib.sha256(value.encode()).digest()).decode()


password = "test-only 🔒"
messages = []
clients = []
errors = []
scene = "Camera"
volume = -12
visible = True


def handle(socket):
    global scene, volume, visible

    def send(op, data):
        socket.send(json.dumps({"op": op, "d": data}))

    try:
        send(0, {"rpcVersion": 1, "authentication": {"salt": "SALT", "challenge": "CHALLENGE"}})
        hello = json.loads(socket.recv(timeout=6))
        assert hello["op"] == 1 and hello["d"]["rpcVersion"] == 1
        assert hello["d"]["eventSubscriptions"] == 0
        if hello["d"].get("authentication") != digest(digest(password + "SALT") + "CHALLENGE"):
            socket.close(4009, "Authentication failed")
            return
        clients.append(socket)
        send(2, {"negotiatedRpcVersion": 1})
        for message in socket:
            req = json.loads(message)
            assert req["op"] == 6
            d = req["d"]
            op = d["requestType"]
            args = d.get("requestData", {})
            result = {
                "GetSceneList": {"scenes": [{"sceneName": "Camera"}, {"sceneName": "Gameplay"}]},
                "GetInputList": {"inputs": [{"inputName": "Mic/Aux"}]},
                "GetSceneTransitionList": {"transitions": [{"transitionName": "Fade"}]},
                "GetSceneItemList": {"sceneItems": [{"sourceName": "Webcam"}]},
                "GetSceneItemId": {"sceneItemId": 42},
                "GetSceneItemEnabled": {"sceneItemEnabled": visible},
                "GetInputVolume": {"inputVolumeDb": volume},
                "GetStudioModeEnabled": {"studioModeEnabled": True},
                "GetCurrentProgramScene": {"currentProgramSceneName": scene},
                "GetStreamStatus": {"outputActive": False},
                "GetReplayBufferStatus": {"outputActive": True},
                "GetRecordStatus": {"outputActive": True, "outputPaused": False},
            }.get(op, {})
            if op == "SetCurrentProgramScene":
                scene = args["sceneName"]
            if op == "SetInputVolume":
                volume = args["inputVolumeDb"]
            if op == "SetSceneItemEnabled":
                visible = args["sceneItemEnabled"]
            messages.append((op, args))
            success = args.get("inputName") != "Missing"
            send(7, {"requestId": d["requestId"], "requestType": op,
                     "requestStatus": {"result": success, "code": 100 if success else 600,
                                       "comment": "" if success else "Missing input"},
                     "responseData": result})
    except ConnectionClosed:
        pass
    except Exception as exc:
        errors.append(str(exc))
        raise


def wait_for(predicate):
    deadline = time.monotonic() + 9
    while time.monotonic() < deadline:
        if predicate():
            return
        time.sleep(.04)
    raise AssertionError(messages[-12:])


with serve(handle, "127.0.0.1", 0, subprotocols=["obswebsocket.json"]) as server, sync_playwright() as pw:
    threading.Thread(target=server.serve_forever, daemon=True).start()
    port = server.socket.getsockname()[1]
    proc = subprocess.Popen([str(Path("rotary-check").resolve()), "-test.run=^TestRotaryEditor$"],
                            env={**os.environ, "DIALTONE_TEST_MODEL": "n3"},
                            stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    browser = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM"))
    page = browser.new_page(viewport={"width": 1440, "height": 935})
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("dialog", lambda dialog: dialog.accept())
    page.set_default_timeout(6500)

    def shot(name):
        if os.environ.get("PREVIEW_DIR"):
            page.mouse.move(0, 0)
            page.screenshot(path=str(Path(os.environ["PREVIEW_DIR"])/(name+".png")), full_page=True)

    def action(label):
        page.locator("#library button").filter(has_text=label).first.click()

    def set_field(name, value):
        page.get_by_label("OBS " + name, exact=True).fill(value)

    def send(*codes):
        proc.stdin.write("\n".join(codes) + "\n")
        proc.stdin.flush()

    try:
        page.goto(proc.stdout.readline().strip())
        expect(page.locator("#saved")).to_have_text("Saved locally")
        page.click("#theme")
        page.check('#finish input[value="white"]')
        page.click("#obsSetup")
        expect(page.locator("#obsPort")).to_have_value("4455")
        shot("setup")
        page.fill("#obsPort", str(port))
        page.fill("#obsPassword", "wrong")
        page.click("#obsConnect")
        expect(page.locator("#obsNote")).to_contain_text("password")
        page.fill("#obsPassword", password)
        page.click("#obsConnect")
        expect(page.locator("dialog")).not_to_be_visible()
        expect(page.locator("#obsScene")).to_have_text("Camera")
        expect(page.locator("#obsFlags")).to_contain_text("REC")
        page.click("#settings")
        page.click("#pause")
        expect(page.locator("#pause")).to_have_text("Pause actions")
        page.click("#close")
        page.fill("#find input", "OBS")
        action("Switch scene")
        expect(page.locator("#value datalist option")).to_have_count(2)
        set_field("Scene", "Gameplay")
        page.click('[data-index="1"]')
        action("Recording")
        page.fill("#label", "Record")
        page.click('[data-index="2"]')
        action("Replay buffer")
        page.click('[data-index="3"]')
        action("Source visibility")
        set_field("Scene", "Gameplay")
        expect(page.locator('#value datalist').last.locator('option')).to_have_count(1)
        set_field("Source", "Webcam")
        page.fill("#label", "Webcam")
        page.click('[data-index="4"]')
        action("Streaming")
        page.fill("#label", "Stream")
        page.click('[data-index="5"]')
        action("Transitions")
        page.fill("#label", "Take")
        page.click('[data-index="10"]')
        for direction in [0, 2, 1]:
            page.click(f'[data-dir="{direction}"]')
            action("Audio input")
            expect(page.locator("#value datalist option")).to_have_count(1)
            set_field("Audio input", "Mic/Aux")
        page.click("#save")
        expect(page.locator("#saved")).to_have_text("Saved locally")
        page.click('[data-index="0"]')
        expect(page.locator("#toast")).to_have_text("", timeout=5500)
        shot("actions")
        raw = page.evaluate("async () => JSON.stringify(await api('state'))")
        assert password not in raw and '"Password"' not in raw
        page.reload()
        expect(page.locator('#obsScene')).to_have_text("Camera")
        expect(page.get_by_label('OBS Scene', exact=True)).to_have_value("Gameplay")
        send("01", "02", "03", "04", "05", "06", "50", "50", "51", "35")
        wait_for(lambda: ("ToggleInputMute", {"inputName": "Mic/Aux"}) in messages)
        assert volume == -13 and scene == "Gameplay" and not visible
        for op in ("ToggleStream", "ToggleRecord", "SaveReplayBuffer", "TriggerStudioModeTransition"):
            assert (op,{}) in messages
        assert ("SetSceneItemEnabled", {"sceneName":"Gameplay","sceneItemId":42,"sceneItemEnabled":False}) in messages
        expect(page.locator("#obsScene")).to_have_text("Gameplay")
        for op in ("StartStream", "StopStream"):
            page.select_option('.obsFields select', op)
            page.click("#test")
            wait_for(lambda: (op, {}) in messages)
        page.select_option('.obsFields select', 'SetCurrentPreviewScene')
        page.click("#test")
        wait_for(lambda: ("SetCurrentPreviewScene", {"sceneName":"Gameplay"}) in messages)
        page.select_option('.obsFields select', 'SetCurrentSceneTransition')
        expect(page.locator('#value datalist option')).to_have_count(1)
        set_field("Transition","Fade")
        page.click("#test")
        wait_for(lambda: ("SetCurrentSceneTransition", {"transitionName":"Fade"}) in messages)
        page.select_option('.obsFields select', 'ToggleStudioMode')
        page.click("#test")
        wait_for(lambda: ("SetStudioModeEnabled", {"studioModeEnabled":False}) in messages)
        page.select_option('.obsFields select', 'MuteInput')
        set_field("Audio input","Missing")
        page.click("#test")
        expect(page.locator('#toast')).to_contain_text("Missing input")
        page.fill("#find input","Multi-action")
        action("Multi-action")
        page.select_option('select.kind','obs')
        page.select_option('.obsFields select','StartReplayBuffer')
        page.click("#save")
        expect(page.locator("#saved")).to_have_text("Saved locally")
        clients[-1].close()
        wait_for(lambda: len(clients) == 2)
        expect(page.locator("#obsScene")).to_have_text("Gameplay")
        page.close()
        send("01")
        wait_for(lambda: ("StartReplayBuffer", {}) in messages)
        assert messages.count(("ToggleStream", {})) == 1
        assert not errors, errors
        print("OBS login, selectors, studio, replay, audio, visibility, errors, reconnect and tray actions passed")
    except Exception:
        if not page.is_closed():
            shot("failure")
            print(errors, page.locator("body").inner_text()[-500:])
        raise
    finally:
        browser.close()
        proc.stdin.close()
        proc.wait(timeout=4)
