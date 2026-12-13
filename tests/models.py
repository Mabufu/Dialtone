"""Check model previews, per-model persistence and the simulated startup switch."""
import json
import os
from pathlib import Path
import subprocess
import tempfile

from playwright.sync_api import sync_playwright, expect

# Model name -> LCD keys, other buttons, rotary encoders.
models = {
    "n3": (6, 3, 3), "n1": (17, 0, 1), "n4": (14, 2, 4), "n4pro": (14, 2, 4),
    "m18": (15, 3, 0), "m3": (15, 0, 3), "293": (15, 0, 0), "293v3": (15, 0, 0),
    "293s": (18, 0, 0), "293sv3": (18, 0, 0), "xl": (32, 6, 0), "mini": (6, 6, 0),
    "k1pro": (6, 0, 3), "h1pro": (12, 0, 0),
}

with tempfile.TemporaryDirectory() as folder, sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM"))
    proc = subprocess.Popen([str(Path("editor-check").resolve())],
                            stdout=subprocess.PIPE, env={**os.environ, "XDG_CONFIG_HOME": folder})
    try:
        page = browser.new_page(viewport={"width": 1366, "height": 825})
        errors = []
        page.on("pageerror", lambda err: errors.append(str(err)))
        page.set_default_timeout(4500)
        page.goto(proc.stdout.readline().decode().strip())
        expect(page.locator("#saved")).to_have_text("Saved locally")
        page.click("#settings")
        checkbox = page.locator("#startup")
        expect(checkbox).to_be_enabled()
        expect(checkbox).not_to_be_checked()
        checkbox.check()
        expect(page.locator("#startupNote")).to_contain_text("Starts in the tray")
        page.click("#close")
        for model, (lcd, buttons, dials) in models.items():
            if model != "n3":
                page.select_option("#model", model)
            page.wait_for_selector(f'#deck[data-model="{model}"]')
            expect(page.locator("#saved")).to_have_text("Saved locally")
            expect(page.locator(".lcd")).to_have_count(lcd)
            expect(page.locator(".round")).to_have_count(buttons)
            expect(page.locator(".dial")).to_have_count(dials)
            for i in range(lcd):
                loc=page.locator(f'[data-index="{i}"]')
                box=loc.bounding_box()
                assert box["width"]>24 and box["height"]>22, (model,box)
            if dials:
                page.locator(".dial").last.click()
                page.click('[data-dir="2"]')
                page.click('#library button:has-text("Mute")')
            page.click(f'[data-index="{lcd-1}"]')
            page.click('#library button:has-text("Media control")')
            page.fill("#label", model)
            page.click("#save")
            expect(page.locator("#saved")).to_have_text("Saved locally")
            cfg=Path(folder)/"Dialtone"/("layout.json" if model=="n3" else "layout-"+model+".json")
            saved=json.loads(cfg.read_text())
            keys=saved["profiles"][0]["pages"][0]["keys"]
            assert len(keys)==lcd+buttons+3*dials
            assert keys[lcd-1]["label"]==model
            assert all(k["jpeg"] for k in keys[:lcd])
            if dials:
                assert keys[-1]["value"]=="Mute"
            if os.environ.get("PREVIEW_DIR"):
                page.screenshot(path=str(Path(os.environ["PREVIEW_DIR"])/(model+".png")),full_page=True)
            print(model, "passed", flush=True)
        page.select_option("#model","n3")
        page.wait_for_selector('#deck[data-model="n3"]')
        page.click('[data-index="5"]')
        expect(page.locator("#label")).to_have_value("n3")
        page.click("#settings")
        expect(checkbox).to_be_checked()
        checkbox.uncheck()
        expect(page.locator("#startupNote")).to_contain_text("Off.")
        assert not errors, errors
        print("Model switching, profile isolation and startup toggle passed.")
    finally:
        proc.terminate()
        proc.wait(timeout=4)
        browser.close()
