import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';

test.describe('03 Page Creation with Validation', () => {
  test('should create page with validation errors, preview, and save as disabled', async ({ page }) => {
    // Navigate to admin page list
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    // Click on BlogPosting schema link
    await page.click('a[hx-get="/admin/page/list/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    // Click "Create new page" button
    await page.click('a[href="/admin/page/create/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    // Try to create empty page - should show validation errors on mandatory fields
    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForTimeout(1000);

    // Check for validation errors
    const errorAlerts = page.locator('.alert-error, .validator-hint:visible');
    await expect(errorAlerts.first()).toBeVisible({ timeout: 5000 });

    // Fill mandatory fields with random values
    const testName = `Test Post ${faker.string.alphanumeric(6)}`;
    const testDescription = faker.lorem.paragraphs(2);
    const testText = faker.lorem.paragraphs(5);

    // Fill name (mandatory, secondary identifier)
    await page.fill('input[name="field-name"]', testName);

    // Fill description
    await page.fill('input[name="field-description"]', testDescription);

    // Fill text (textarea)
    await page.fill('textarea[name="field-text"]', testText);

    // Enable the page
    await page.check('input[name="is-enabled"]');

    // Expand Meta section
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);

    // Fill meta fields
    await page.fill('input[name="meta-title"]', `Meta: ${testName}`);
    await page.fill('textarea[name="meta-description"]', `Meta description for ${testName}`);
    await page.fill('input[name="meta-og-title"]', `OG: ${testName}`);
    await page.fill('textarea[name="meta-og-description"]', `OG description for ${testName}`);

    // Press Preview button
    await page.click('button:has-text("Preview"):not(:has-text("Create"))');
    await page.waitForLoadState('networkidle');

    // Preview should open in new tab with URL /preview/BlogPosting
    // Since preview opens in new tab, we need to handle that
    // The preview URL should be /preview/BlogPosting (no identifier since not saved yet)
    const previewUrl = page.url();
    console.log('Preview URL:', previewUrl);

    // Go back to edit page
    await page.goto('/admin/page/create/BlogPosting');
    await page.waitForLoadState('networkidle');

    // Re-fill the form (since we navigated away)
    await page.fill('input[name="field-name"]', testName);
    await page.fill('input[name="field-description"]', testDescription);
    await page.fill('textarea[name="field-text"]', testText);
    await page.check('input[name="is-enabled"]');

    // Expand Meta section again
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);
    await page.fill('input[name="meta-title"]', `Meta: ${testName}`);
    await page.fill('textarea[name="meta-description"]', `Meta description for ${testName}`);
    await page.fill('input[name="meta-og-title"]', `OG: ${testName}`);
    await page.fill('textarea[name="meta-og-description"]', `OG description for ${testName}`);

    // Save as disabled (uncheck enabled)
    await page.uncheck('input[name="is-enabled"]');

    // Click Create button
    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    // Wait for HTMX to load the list content
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    // Search for the newly created page
    await page.fill('input[name="search"]', testName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    // Verify the page was created and appears in the list as disabled
    await expect(page.locator(`#page-list-content td:has-text("${testName}")`)).toBeVisible({ timeout: 5000 });

    // Verify it shows as disabled (toggle-off icon)
    const row = page.locator(`#page-list-content tr:has-text("${testName}")`);
    await expect(row.locator('a[onclick*="enable"]')).toBeVisible({ timeout: 5000 }); // toggle-off means disabled, can be enabled

    // Take screenshot
    await page.screenshot({ path: '/tmp/page-creation-success.png', fullPage: true });
  });
});