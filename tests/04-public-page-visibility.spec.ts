import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';

test.describe('04 Public Page Visibility', () => {
  let createdPageName: string;
  let createdPageIdentifier: string;

  test('should verify disabled page not visible on public, enable it, and verify visible with listable properties', async ({ page }) => {
    // First, create a page via admin
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    await page.click('a[hx-get="/admin/page/list/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    await page.click('a[href="/admin/page/create/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    // Fill mandatory fields
    createdPageName = `Test Post ${faker.string.alphanumeric(6)}`;
    const testDescription = faker.lorem.paragraphs(2);
    const testText = faker.lorem.paragraphs(5);

    await page.fill('input[name="field-name"]', createdPageName);
    await page.fill('input[name="field-description"]', testDescription);
    await page.fill('textarea[name="field-text"]', testText);
    await page.check('input[name="is-enabled"]');

    // Expand Meta section
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);
    await page.fill('input[name="meta-title"]', `Meta: ${createdPageName}`);
    await page.fill('textarea[name="meta-description"]', `Meta description for ${createdPageName}`);
    await page.fill('input[name="meta-og-title"]', `OG: ${createdPageName}`);
    await page.fill('textarea[name="meta-og-description"]', `OG description for ${createdPageName}`);

    // Save as disabled
    await page.uncheck('input[name="is-enabled"]');

    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    // Search for the page to get its identifier
    await page.fill('input[name="search"]', createdPageName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    // Get the identifier from the first column
    const identifierCell = page.locator(`#page-list-content tr:has-text("${createdPageName}") td:first-child`);
    createdPageIdentifier = await identifierCell.textContent() || '';
    console.log('Created page identifier:', createdPageIdentifier);

    // Now test public page - the created page should NOT be visible
    await page.goto('http://localhost:18080/BlogPosting');
    await page.waitForLoadState('networkidle');

    // Check that our specific page is NOT in the listing
    await expect(page.locator(`a:has-text("${createdPageName}")`)).not.toBeVisible({ timeout: 5000 });

    // Now enable the page from admin - use the identifier directly in the edit URL
    await page.goto(`/admin/page/edit/BlogPosting/${createdPageIdentifier}`);
    await page.waitForLoadState('networkidle');

    // Toggle the enabled checkbox
    await page.check('input[name="is-enabled"]');
    await page.waitForTimeout(300);

    // Submit the form
    await page.click("button[type='submit']:has-text('Update')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });
    await page.waitForTimeout(1000);

    // Now check public page - the created page should be visible via direct URL
    // (search on listing doesn't filter, so use direct identifier access)
    await page.goto(`http://localhost:18080/BlogPosting/${createdPageIdentifier}`);
    await page.waitForLoadState('networkidle');

    // Verify URL is /BlogPosting/<pageID>
    await expect(page).toHaveURL(new RegExp(`/BlogPosting/${createdPageIdentifier}`), { timeout: 5000 });

    // Verify all properties are visible on the detailed page
    await expect(page.locator(`text=${testDescription}`)).toBeVisible({ timeout: 5000 });
    await expect(page.locator(`text=${testText}`)).toBeVisible({ timeout: 5000 });

    // Verify meta properties are rendered
    await expect(page.locator('meta[name="description"]')).toHaveAttribute('content', `Meta description for ${createdPageName}`);
    await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', `OG: ${createdPageName}`);
    await expect(page.locator('meta[property="og:description"]')).toHaveAttribute('content', `OG description for ${createdPageName}`);

    // Take screenshot
    await page.screenshot({ path: '/tmp/public-page-visibility-success.png', fullPage: true });
  });
});