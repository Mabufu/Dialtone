"""Check pausing and N3 display formats as simulated docks are connected."""
import os
import subprocess
import time
from pathlib import Path
from playwright.sync_api import sync_playwright, expect


def wait(page, condition):
    # The editor's CSP blocks Playwright's wait_for_function.
    for _ in range(80):
        if page.evaluate(condition):
            return
        time.sleep(0.05)
    raise AssertionError(condition)


def start(browser, **env):
    proc = subprocess.Popen(
        [str(Path("rotary-check").resolve()), "-test.run=^TestRotaryEditor$"],
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
        env={**os.environ, "DIALTONE_TEST_MODEL": "n3", **env},
    )
    page = browser.new_page()
    page.set_default_timeout(4000)
    page.goto(proc.stdout.readline().strip())
    expect(page.locator("#saved")).to_have_text("Saved locally")
    wait(page, "ready")
    return proc, page


def stop(proc, page):
    page.close()
    proc.stdin.close()
    proc.wait(timeout=5)


def send(proc, line):
    proc.stdin.write(line + "\n")
    proc.stdin.flush()


def saved_format(page):
    return page.evaluate("""async () => {
      const {config} = await api('state');
      const img = new Image();
      img.src = 'data:image/jpeg;base64,' + config.profiles[0].pages[0].keys[0].jpeg;
      await img.decode();
      return [!!config.legacy, config.rotation, img.width];
    }""")


def choose(page, model):
    page.select_option("#model", model)
    page.wait_for_selector(f'#deck[data-model="{model}"]')
    wait(page, "ready")


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM"))

    # The harness starts paused. Resuming and pausing must work from any model.
    proc, page = start(browser)
    choose(page, "n4")
    state = page.locator("#connection span")
    expect(state).to_have_text("Actions paused")
    page.click("#settings")
    page.click("#pause")
    expect(page.locator("#pause")).to_have_text("Pause actions")
    page.click("#pause")
    expect(page.locator("#pause")).to_have_text("Resume actions")
    page.click("#close")
    choose(page, "n3")
    expect(state).to_have_text("Actions paused")
    stop(proc, page)
    print("Pause covers every model")

    # An older N3 connected after the starter layout was created.
    proc, page = start(browser, DIALTONE_TEST_OFFLINE="1")
    assert saved_format(page) == [False, 90, 64]
    send(proc, "connect 6602:1003")
    wait(page, "cfg.legacy && !dirty && !busy")
    assert saved_format(page) == [True, 0, 60]
    stop(proc, page)

    # Current N3 hardware keeps the current format.
    proc, page = start(browser, DIALTONE_TEST_OFFLINE="1")
    send(proc, "connect 6603:1003")
    wait(page, "status.Online")
    assert saved_format(page) == [False, 90, 64]
    stop(proc, page)

    # Never override a format chosen in Settings.
    proc, page = start(browser, DIALTONE_TEST_OFFLINE="1")
    page.click("#settings")
    page.select_option("#rotation", "180")
    page.click("#close")
    page.click("#save")
    expect(page.locator("#saved")).to_have_text("Saved locally")
    send(proc, "connect 6602:1003")
    wait(page, "status.Online")
    assert saved_format(page) == [False, 180, 64]
    stop(proc, page)

    # Keep a draft open and let the user apply the corrected format.
    proc, page = start(browser, DIALTONE_TEST_OFFLINE="1")
    page.fill("#label", "Draft")
    send(proc, "connect 6602:1003")
    wait(page, "cfg.legacy")
    assert page.evaluate("dirty") and saved_format(page) == [False, 90, 64]
    expect(page.locator("#label")).to_have_value("Draft")
    page.click("#save")
    expect(page.locator("#saved")).to_have_text("Saved locally")
    assert saved_format(page) == [True, 0, 60]
    stop(proc, page)

    # An N4 also uses a 6602 ID, but says nothing about the N3 format.
    proc, page = start(browser, DIALTONE_TEST_MODEL="n4")
    wait(page, "status.Online && status.Device === '6602:1001'")
    choose(page, "n3")
    expect(page.locator("#saved")).to_have_text("Saved locally")
    assert saved_format(page) == [False, 90, 64]
    stop(proc, page)
    print("N3 display formats passed")
    browser.close()
