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

    def settled(index, angle):
        page.wait_for_function("""([index,angle])=>{
          const m=dialMotion.get(index)
          return m && !m.frame && m.rotor.isConnected &&
            m.rotor.style.transform==='rotate('+angle+'deg)'
        }""",arg=[index,angle])

    try:
        page.goto(proc.stdout.readline().strip())
        expect(page.locator("#saved")).to_have_text("Saved locally")
        expect(page.locator("#model")).to_have_value(model)
        expect(page.locator("#connection span")).to_have_text("Actions paused")
        page.click("#theme")
        page.check('#finish [value="white"]')
        expect(page.locator("#deck")).to_have_attribute("data-finish", "white")
        settled(0,0)
        # Record intermediate frames as well as the final position.
        page.evaluate("""()=>{
          window.samples=[]
          function read(){
            samples.push(dialMotion.get(0).angle)
            if(samples.length<150)requestAnimationFrame(read)
          }
          read()
        }""")
        send(right)
        settled(0,15)
        assert page.evaluate("samples.some(v=>v>0 && v<15)")
        send(left,left,left,left)
        settled(0,-45)
        send(press)
        expect(page.locator(".dial").first).to_have_class(re.compile(r"\bhit\b"))
        settled(0,-45)
        send(*([right]*10+[left]*3))
        # Redrawing the editor during a turn must preserve the motion.
        page.locator(".dial").first.click()
        settled(0,60)
        if model=="n3":
            send("91","60","91","60","91","51")
            settled(0,75)
            settled(1,45)
            settled(2,-30)
            page.click("#after")
            settled(0,75)
            settled(1,45)
            settled(2,-30)
        if model=="n1":
            assert page.locator(".dial canvas").evaluate("el=>getComputedStyle(el).transform==='none'")
        page.emulate_media(reduced_motion="reduce")
        send(right,right)
        settled(0,105 if model=="n3" else 90)
        assert not errors, errors
        print(model, "rotation passed", flush=True)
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
