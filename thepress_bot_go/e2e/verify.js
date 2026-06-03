const { chromium } = require('playwright');

(async () => {
    console.log("Launching browser...");
    const browser = await chromium.launch({ headless: true });

    // As per memory: The local server enforces ADMIN_USER and ADMIN_PASS via middleware.
    const context = await browser.newContext({
        httpCredentials: {
            username: 'admin',
            password: 'admin'
        }
    });

    const page = await context.newPage();
    console.log("Navigating to dashboard...");

    // Ensure we are going to the correct local server
    await page.goto('http://127.0.0.1:8080');

    console.log("Waiting for network idle...");
    await page.waitForLoadState('networkidle');

    console.log("Taking screenshot of dashboard...");
    await page.screenshot({ path: 'dashboard.png', fullPage: true });

    console.log("Clicking Queue nav button...");
    // Memory explicitly states: navigate using `#nav-queue` ID.
    await page.click('#nav-queue');
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(1000); // Give JS time to fetch and render

    console.log("Taking screenshot of queue...");
    await page.screenshot({ path: 'queue.png', fullPage: true });

    await browser.close();
    console.log("Done.");
})();
