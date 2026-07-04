const { test, expect } = require('@playwright/test');

test.use({
  httpCredentials: {
    username: 'admin',
    password: 'admin',
  },
});

test('Verify null strings are correctly handled in the UI', async ({ page }) => {
  await page.goto('http://127.0.0.1:8080');

  // Wait for page to load
  await page.waitForLoadState('networkidle');

  // Verify dashboard navigation
  await page.click('#nav-queue');

  // Wait for the queue item to load
  await page.waitForSelector('#queue-body tr', { timeout: 10000 });

  // Take screenshot of the queue list to ensure image_url null strings are handled
  await page.screenshot({ path: 'screenshot-queue.png' });

  // Verify that the title is present (our mocked data)
  const titleText = await page.textContent('#queue-body tr td:nth-child(2) div');
  expect(titleText).toContain('Test Article with Nulls');

  // Click on the row to open the preview modal
  await page.click('#queue-body tr');

  // Wait for the modal to be visible
  await page.waitForSelector('#preview-modal', { state: 'visible' });

  // Take screenshot of the preview modal to verify rewritten_content, focus_keywords, category
  await page.screenshot({ path: 'screenshot-preview.png' });

  // Ensure we do not see [object Object] in the badges
  const badgesText = await page.textContent('#prev-badges');
  expect(badgesText).not.toContain('[object Object]');
  expect(badgesText).toContain('Technology');

  // Open edit modal
  await page.click('button:has-text("Խմբագրել")');

  // Wait for edit modal to be visible
  await page.waitForSelector('#edit-modal', { state: 'visible' });

  // Take screenshot of edit modal to verify meta_description, focus_keywords, tags
  await page.screenshot({ path: 'screenshot-edit.png' });

  const keywordsValue = await page.inputValue('#edit-keywords');
  expect(keywordsValue).not.toContain('[object Object]');
  expect(keywordsValue).toBe('mock, test, nulls');
});
