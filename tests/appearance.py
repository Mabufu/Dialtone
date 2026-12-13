"""Check the actual editor with alternate colors and a fresh controller process."""
import os
from pathlib import Path
import subprocess
import tempfile

from playwright.sync_api import sync_playwright, expect


def start(folder, browser):
    proc = subprocess.Popen(
        [str(Path("editor-check").resolve())], stdout=subprocess.PIPE, text=True,
        env={**os.environ, "XDG_CONFIG_HOME": folder},
    )
    page = browser.new_page(viewport={"width": 1366, "height": 825})
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.set_default_timeout(5000)
    page.goto(proc.stdout.readline().strip())
    page.wait_for_function("ready === true")
    return proc, page


def check(theme, finish):
    expect(page.locator("#theme")).to_be_enabled()
    expect(page.locator("html")).to_have_attribute("data-theme", theme)
    expect(page.locator("#theme")).to_have_attribute("aria-pressed", str(theme == "dark").lower())
    expect(page.locator("#deck")).to_have_attribute("data-finish", finish)
    expect(page.locator("#finish :checked")).to_have_value(finish)
    assert page.evaluate("""() => {
        const mode = getComputedStyle(document.documentElement).colorScheme;
        const fill = getComputedStyle(document.querySelector('#deck')).backgroundImage;
        return (mode === 'dark') === (document.documentElement.dataset.theme === 'dark')
            && fill.includes(document.querySelector('#deck').dataset.finish === 'white'
                ? 'rgb(255, 255, 255)' : 'rgb(54, 56, 59)');
    }""")


def snapshot(name):
    if os.environ.get("PREVIEW_DIR"):
        path = Path(os.environ["PREVIEW_DIR"]) / (name + ".png")
        page.mouse.move(0, 0)
        page.screenshot(path=str(path), animations="disabled", full_page=True)


def choose(model):
    page.select_option("#model", model)
    page.wait_for_selector(f'#deck[data-model="{model}"]')
    page.wait_for_function("ready === true")


def finish(color):
    page.check(f'#finish [value="{color}"]')
    expect(page.locator("#theme")).to_be_enabled()


errors = []
with tempfile.TemporaryDirectory() as folder, sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM"))
    proc, page = start(folder, browser)
    try:
        models = page.locator("#model option").evaluate_all("opts => opts.map(o => o.value)")
        assert len(models) == 14
        for model in models:
            if model != "n3":
                choose(model)
            path = Path(folder) / "Dialtone" / ("layout.json" if model == "n3" else f"layout-{model}.json")
            original = path.read_bytes()
            check("light", "black")
            if model == "n3":
                snapshot("light-black")
            finish("white")
            check("light", "white")
            if model == "n3":
                snapshot("light-white")
            page.click("#theme")
            check("dark", "white")
            snapshot(model)
            if model == "n3":
                for w,h in ((390,844),(1024,720),(871,760),(1440,900)):
                    page.set_viewport_size({"width": w, "height": h})
                    assert page.evaluate("document.body.scrollWidth <= window.innerWidth"), w
                    snapshot(f"dark-white-{w}")
                page.set_viewport_size({"width":1366,"height":825})
                for button in ("#settings", "#changeIcon", "#manage"):
                    page.click(button)
                    snapshot(button[1:])
                    page.click("#close")
            finish("black")
            check("dark", "black")
            if model == "n3":
                snapshot("dark-black")
                finish("white")
            page.click("#theme")
            check("light", "white" if model == "n3" else "black")
            assert path.read_bytes() == original
            expect(page.locator("#save")).to_be_disabled()
            print(model, "four combinations passed", flush=True)
        choose("n3")
        check("light", "white")
        page.fill("#label", "Draft")
        page.click("#theme")
        check("dark", "white")
        expect(page.locator("#label")).to_have_value("Draft")
        expect(page.locator("#save")).to_be_enabled()
        page.close()
        proc.terminate()
        proc.wait(timeout=4)
        proc, page = start(folder, browser)
        check("dark", "white")
        choose("n1")
        check("dark", "black")
        assert not errors, errors
        print("Controller restart, separate finishes and draft preservation passed")
    finally:
        proc.terminate()
        proc.wait(timeout=4)
        browser.close()
