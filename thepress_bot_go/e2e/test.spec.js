const { test, expect } = require('@playwright/test');

test('test null string unpacking', async ({ page }) => {
  await page.context().setHTTPCredentials({
    username: 'admin',
    password: 'admin'
  });
  await page.goto('http://127.0.0.1:8080');
  await expect(page.locator('text=ThePress Bot')).toBeVisible();

  await page.locator('#nav-queue').click();
  await page.waitForTimeout(2000);
});
