const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch();
  const context = await browser.newContext({
    httpCredentials: { username: 'admin', password: 'admin' },
    recordVideo: { dir: '/home/jules/verification/videos' }
  });
  const page = await context.newPage();

  await page.goto('http://127.0.0.1:8080');
  await page.waitForLoadState('networkidle');

  // Verify Queue View
  await page.click('#nav-queue');
  await page.waitForTimeout(1000); // Wait for fetch and render
  await page.screenshot({ path: '/home/jules/verification/screenshots/verification.png' });
  console.log('Saved verification.png');

  // We should try to find an item in the queue to click, if any, to verify modal
  const queueItems = await page.$$('#queue-body tr');
  if (queueItems.length > 0) {
      // Check if it's not the "empty" message
      const text = await queueItems[0].innerText();
      if (!text.includes('Հերթը դատարկ է')) {
        await queueItems[0].click();
        await page.waitForTimeout(1000);
        await page.screenshot({ path: '/home/jules/verification/screenshots/modal_view.png' });
        console.log('Saved modal_view.png');
      } else {
        console.log('Queue is empty, cannot verify modal.');
      }
  }

  await context.close();
  await browser.close();
})();
