import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';

test.describe('02 BlogPosting Page Creation', () => {
  test('should create a new BlogPosting page with random data', async ({ page }) => {
    // Generate random test data using faker
    const testName = `Test Post ${faker.string.alphanumeric(6)}`;
    const testDescription = faker.lorem.paragraphs(2);
    const testText = faker.lorem.paragraphs(5);

    // Navigate to admin page list
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    // Click on BlogPosting schema link
    await page.click("a[hx-get='/admin/page/list/BlogPosting']");
    await page.waitForLoadState('networkidle');

    // Navigate to create page
    await page.goto('/admin/page/create/BlogPosting');
    await page.waitForLoadState('networkidle');

    // Fill in the form fields
    // Fill name (required, secondary identifier)
    await page.fill('input[name="field-name"]', testName);

    // Fill description
    await page.fill('input[name="field-description"]', testDescription);

    // Fill text (textarea)
    await page.fill('textarea[name="field-text"]', testText);

    // Enable the page
    await page.check('input[name="is-enabled"]');

    // Expand the Meta section (it's in a <details> element)
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);

    // Fill meta fields
    await page.fill('input[name="meta-title"]', `Meta: ${testName}`);
    await page.fill('textarea[name="meta-description"]', `Meta description for ${testName}`);
    await page.fill('input[name="meta-og-title"]', `OG: ${testName}`);
    await page.fill('textarea[name="meta-og-description"]', `OG description for ${testName}`);

    // Click the Create button
    await page.click("button[type='submit']:has-text('Create')");

    // Wait for redirect to list page
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    // Wait for HTMX to load the list content
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    // Search for the newly created page
    await page.fill('input[name="search"]', testName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');

    // Wait for HTMX to load the filtered list
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    // Verify the page was created by checking if it appears in the filtered list
    await expect(page.locator(`#page-list-content td:has-text("${testName}")`)).toBeVisible({ timeout: 5000 });

    // Take a screenshot for verification
    await page.screenshot({ path: '/tmp/ts-test-create-blog-posting-success.png', fullPage: true });
  });
});