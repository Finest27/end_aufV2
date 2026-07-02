import subprocess
import time
import os
import signal
from playwright.sync_api import sync_playwright

def run_cuj(page):
    page.goto("http://127.0.0.1:8080")
    page.wait_for_timeout(500)

    page.click('#nav-queue')
    page.wait_for_timeout(500)

    # Take screenshot at the key moment
    page.screenshot(path="/home/jules/verification/screenshots/verification.png")
    page.wait_for_timeout(1000)

if __name__ == "__main__":
    os.makedirs("/home/jules/verification/videos", exist_ok=True)
    os.makedirs("/home/jules/verification/screenshots", exist_ok=True)

    backend_process = subprocess.Popen(
        "cd thepress_bot_go && ADMIN_USER=admin ADMIN_PASS=admin go run cmd/bot/main.go",
        shell=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        preexec_fn=os.setsid
    )
    time.sleep(10)

    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        context = browser.new_context(
            record_video_dir="/home/jules/verification/videos",
            http_credentials={'username': 'admin', 'password': 'admin'}
        )
        page = context.new_page()
        try:
            run_cuj(page)
        finally:
            context.close()
            browser.close()

    os.killpg(os.getpgid(backend_process.pid), signal.SIGTERM)
