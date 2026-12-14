"""Exercise the Linux test harness with simulated HID codes while paused."""
import os
import re
import subprocess
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

# Left, press, right for the first physical dial of each rotary model.
dials = {
    "n3": ("50", "35", "51"),
    "n1": ("32", "23", "33"),
    "n4": ("a0", "37", "a1"),
    "n4pro": ("a0", "37", "a1"),
    "m3": ("a0", "37", "a1"),
    "k1pro": ("50", "25", "51"),
}


def exercise(browser, model, codes):
    proc = subprocess.Popen(
        [str(Path("rotary-check").resolve()), "-test.run=^TestRotaryEditor$"],
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
        env={**os.environ, "DIALTONE_TEST_MODEL": model},
    )
    page = browser.new_page(viewport={"width": 1366, "height": 825})
    page.set_default_timeout(3500)
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    left, press, right = codes

    def send(*inputs):
        proc.stdin.write("\n".join(inputs) + "\n")
        proc.stdin.flush()

    def check_inputs(indices, *inputs):
        send(*inputs)
        hit = re.compile(r"\bhit\b")
        for index in indices:
            expect(page.locator(".dial").nth(index)).to_have_class(hit)
        expect(page.locator(".dial.hit")).to_have_count(len(indices))
        expect(page.locator(".dial.hit")).to_have_count(0)
        assert page.evaluate("!window.dialMoved"), (model, inputs)

    try:
        page.goto(proc.stdout.readline().strip())
        expect(page.locator("#saved")).to_have_text("Saved locally")
        expect(page.locator("#model")).to_have_value(model)
        expect(page.locator("#connection span")).to_have_text("Actions paused")
        # Sample the entire gesture, including the brief input highlight.
        page.evaluate("""()=>{
          const pose = () => JSON.stringify(Array.from(document.querySelectorAll('.dial'), d =>
            [d, ...d.children].map(el => [null, '::before', '::after'].map(pseudo => {
              const css = getComputedStyle(el, pseudo);
              return [css.transform, css.rotate, css.scale];
            }))
          ));
          const initial = pose();
          window.dialMoved = false;
          function sample() {
            if (pose() !== initial) window.dialMoved = true;
            requestAnimationFrame(sample);
          }
          sample();
        }""")
        expect(page.locator("#deck")).to_have_attribute("data-finish", "black")
        check_inputs([0], right)
        check_inputs([0], left, left, left, left)
        check_inputs([0], press)
        page.click("#theme")
        page.check('#finish [value="white"]')
        expect(page.locator("#deck")).to_have_attribute("data-finish", "white")
        check_inputs([0], *([right] * 10 + [left] * 3))
        if model == "n3":
            check_inputs([1], "91")
            check_inputs([2], "60")
            page.locator(".dial").first.click()
            check_inputs([0, 1, 2], "91", "60", "91", "60", "91", "51")
        if model == "n1":
            assert page.locator(".dial canvas").evaluate("el=>getComputedStyle(el).transform==='none'")
        page.emulate_media(reduced_motion="reduce")
        check_inputs([0], right, right)
        assert not errors, errors
        print(model, "static dial feedback passed", flush=True)
    finally:
        page.close()
        proc.stdin.close()
        proc.wait(timeout=5)


if __name__ == "__main__":
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM"))
        for model, codes in dials.items():
            exercise(browser, model, codes)
        browser.close()
