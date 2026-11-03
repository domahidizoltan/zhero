import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';

test.describe('05 Age Verification', () => {
  let adultPageName: string;
  let adultPageIdentifier: string;

  test('should create page with custom route, mark as adult, verify age curtain behavior', async ({ page }) => {
    // Create a new page with custom route and adult content
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    await page.click('a[hx-get="/admin/page/list/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    await page.click('a[href="/admin/page/create/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    // Fill mandatory fields
    adultPageName = `Adult Post ${faker.string.alphanumeric(6)}`;
    const testDescription = faker.lorem.paragraphs(2);
    const testText = faker.lorem.paragraphs(5);
    const customRoute = `testing-${faker.string.alphanumeric(6)}`;
    const slugifiedRoute = customRoute.toLowerCase();

    await page.fill('input[name="field-name"]', adultPageName);
    await page.fill('input[name="field-description"]', testDescription);
    await page.fill('textarea[name="field-text"]', testText);
    await page.check('input[name="is-enabled"]');

    // Expand Meta section
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(500);

    // Set custom route to unique value
    await page.fill('input[name="route"]', customRoute);
    await page.waitForTimeout(500); // Wait for slug validation

    // Mark as Adult content - ensure checkbox is visible first
    const adultCheckbox = page.locator('input[name="meta-rating-adult"]');
    await expect(adultCheckbox).toBeVisible({ timeout: 5000 });
    await adultCheckbox.check();
    await page.waitForTimeout(300);

    // Fill other meta fields
    await page.fill('input[name="meta-title"]', `Meta: ${adultPageName}`);
    await page.fill('textarea[name="meta-description"]', `Meta description for ${adultPageName}`);
    await page.fill('input[name="meta-og-title"]', `OG: ${adultPageName}`);
    await page.fill('textarea[name="meta-og-description"]', `OG description for ${adultPageName}`);

    // Click Create button
    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    // Search for the page to get its identifier
    await page.fill('input[name="search"]', adultPageName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    // Get the identifier first
    const identifierCell = page.locator(`#page-list-content tr:has-text("${adultPageName}") td:first-child`);
    adultPageIdentifier = await identifierCell.textContent() || '';
    console.log('Adult page identifier:', adultPageIdentifier);

    // Verify the page is saved with adult rating by checking edit page
    await page.goto(`/admin/page/edit/BlogPosting/${adultPageIdentifier}`);
    await page.waitForLoadState('networkidle');
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);
    const adultCheckboxVerify = page.locator('input[name="meta-rating-adult"]');
    await expect(adultCheckboxVerify).toBeChecked({ timeout: 5000 });
    await page.goBack();
    await page.waitForLoadState('networkidle');

    // Now test public page at /<slugifiedRoute> (slugified to lowercase)

    // Clear sessionStorage on public port to ensure age verification shows
    await page.goto('http://localhost:18080');
    await page.evaluate(() => sessionStorage.removeItem('zhero-ageConfirmed'));
    await page.waitForTimeout(100);

    await page.goto(`http://localhost:18080/${slugifiedRoute}`);
    await page.waitForLoadState('networkidle');

    // Debug: check meta tags - use evaluate to avoid timeout
    const pageContent = await page.content();
    console.log('Page length:', pageContent.length);
    console.log('Page contains adult:', pageContent.includes('adult'));
    console.log('Page contains age-modal:', pageContent.includes('age-modal'));
    console.log('Page contains meta rating:', pageContent.includes('meta name="rating"'));
    console.log('Full page content:', pageContent);

    // Verify age verification curtain is visible
    await expect(page.locator('#age-modal')).toBeVisible({ timeout: 5000 });
    await expect(page.locator('#age-modal:has-text("Age Verification")')).toBeVisible();

    // Reload without consenting - curtain should appear again
    await page.reload();
    await page.waitForLoadState('networkidle');
    await expect(page.locator('#age-modal')).toBeVisible({ timeout: 5000 });

    // Now consent by clicking "I am 18+ years old"
    await page.click('#age-confirm-btn');
    await page.waitForTimeout(500);

    // Curtain should close
    await expect(page.locator('#age-modal')).not.toBeVisible({ timeout: 5000 });

    // Reload with consent - curtain should NOT appear
    await page.reload();
    await page.waitForLoadState('networkidle');
    await expect(page.locator('#age-modal')).not.toBeVisible({ timeout: 5000 });

    // Verify page content is visible
    await expect(page.locator(`text=${testDescription}`)).toBeVisible({ timeout: 5000 });
    await expect(page.locator(`text=${testText}`)).toBeVisible({ timeout: 5000 });

    // Verify URL is /<slugifiedRoute>
    await expect(page).toHaveURL(`http://localhost:18080/${slugifiedRoute}`, { timeout: 5000 });

    // Take screenshot
    await page.screenshot({ path: '/tmp/age-verification-success.png', fullPage: true });
  });
});