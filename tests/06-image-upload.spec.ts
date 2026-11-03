import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';
import * as fs from 'fs';
import * as path from 'path';

test.describe('06 Image Upload', () => {
  let imagePageName: string;
  let imagePageIdentifier: string;
  let uploadedImageName: string;

  test('should upload image, verify thumbnail, alt text, delete, re-upload, preview, and public view', async ({ page }) => {
    // Find a test image file
    const tmpDir = '/mnt/zoli/work/github/zhero/tmp';
    const imageFiles = fs.readdirSync(tmpDir).filter(f => f.startsWith('pic') && f.endsWith('.jpg'));

    if (imageFiles.length === 0) {
      // Create a test image if none exists
      test.skip('No test image files found in /tmp/pic*.jpg');
      return;
    }

    const testImagePath = path.join(tmpDir, imageFiles[0]);
    uploadedImageName = imageFiles[0];
    console.log('Using test image:', testImagePath);

    // Create a new page with image upload
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    await page.click('a[hx-get="/admin/page/list/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    await page.click('a[href="/admin/page/create/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    // Fill mandatory fields
    imagePageName = `Image Post ${faker.string.alphanumeric(6)}`;
    const testDescription = faker.lorem.paragraphs(2);
    const testText = faker.lorem.paragraphs(5);

    await page.fill('input[name="field-name"]', imagePageName);
    await page.fill('input[name="field-description"]', testDescription);
    await page.fill('textarea[name="field-text"]', testText);
    await page.check('input[name="is-enabled"]');

    // Upload image
    const imageInput = page.locator('input[name="image-file"]');
    await imageInput.setInputFiles(testImagePath);

    // Wait for upload to complete (HTMX indicator)
    await page.waitForSelector('#file-progress-image:not(.htmx-indicator)', { timeout: 5000 }).catch(() => {});
    await page.waitForTimeout(2000);

    // Verify thumbnail appears
    await expect(page.locator('#file-result-image a')).toBeVisible({ timeout: 5000 });

    // Fill image alt text
    await page.fill('input[name="alt-text-image"]', `Alt text for ${uploadedImageName}`);

    // Fill thumbnail alt text
    await page.fill('input[name="alt-text-thumbnail"]', `Thumbnail alt text for ${uploadedImageName}`);

    // Expand Meta section
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);
    await page.fill('input[name="meta-title"]', `Meta: ${imagePageName}`);
    await page.fill('textarea[name="meta-description"]', `Meta description for ${imagePageName}`);
    await page.fill('input[name="meta-og-title"]', `OG: ${imagePageName}`);
    await page.fill('textarea[name="meta-og-description"]', `OG description for ${imagePageName}`);

    // Click Create button
    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    // Search for the page to get its identifier
    await page.fill('input[name="search"]', imagePageName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    // Get the identifier
    const identifierCell = page.locator(`#page-list-content tr:has-text("${imagePageName}") td:first-child`);
    imagePageIdentifier = await identifierCell.textContent() || '';
    console.log('Image page identifier:', imagePageIdentifier);

    // Test delete image - click delete icon
    await page.goto('/admin/page/edit/BlogPosting/' + imagePageIdentifier);
    await page.waitForLoadState('networkidle');

    // Click delete button for image (icon button with trash icon)
    // The hx-confirm triggers a modal dialog (#file-delete-modal)
    await page.click('#file-result-image button[hx-delete="/admin/file"]');
    await page.waitForTimeout(500);

    // Confirmation modal should appear
    await expect(page.locator('#file-delete-modal')).toBeVisible({ timeout: 5000 });

    // Press Cancel - should not delete
    await page.click('#file-delete-modal .btn-error');
    await page.waitForTimeout(500);

    // Image should still be there
    await expect(page.locator('#file-result-image a')).toBeVisible({ timeout: 5000 });

    // Click delete again and confirm
    await page.click('#file-result-image button[hx-delete="/admin/file"]');
    await page.waitForTimeout(500);
    await expect(page.locator('#file-delete-modal')).toBeVisible({ timeout: 5000 });
    await page.click('#confirm-file-delete-button');
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(1000);

    // Image should be deleted, alt texts cleared
    await expect(page.locator('#file-result-image a')).not.toBeVisible({ timeout: 5000 });
    await expect(page.locator('input[name="alt-text-image"]')).toHaveValue('');
    await expect(page.locator('input[name="alt-text-thumbnail"]')).toHaveValue('');

    // Upload a new image
    await page.locator('input[name="image-file"]').setInputFiles(testImagePath);
    await page.waitForTimeout(2000);
    await expect(page.locator('#file-result-image a')).toBeVisible({ timeout: 5000 });

    // Fill alt texts again
    await page.fill('input[name="alt-text-image"]', `New alt text for ${uploadedImageName}`);
    await page.fill('input[name="alt-text-thumbnail"]', `New thumbnail alt text for ${uploadedImageName}`);

    // Save the page
    await page.click("button[type='submit']:has-text('Update')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    // Preview the page - image should be visible
    await page.goto('http://localhost:18080/preview/BlogPosting/' + imagePageIdentifier);
    await page.waitForLoadState('networkidle');

    // Verify image is visible on preview page
    await expect(page.locator('img[alt="New alt text for ' + uploadedImageName + '"]')).toBeVisible({ timeout: 5000 });

    // Verify page is enabled and check public view via direct URL (search on listing doesn't filter)
    await page.goto('/admin/page/edit/BlogPosting/' + imagePageIdentifier);
    await page.waitForLoadState('networkidle');
    const enabledCheckbox = page.locator('input[name="is-enabled"]');
    await expect(enabledCheckbox).toBeChecked({ timeout: 5000 });
    // Explicitly save to ensure enabled state is persisted
    await page.click("button[type='submit']:has-text('Update')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });
    await page.waitForTimeout(1000);

    // Access the page directly by identifier to verify it's publicly accessible
    await page.goto(`http://localhost:18080/BlogPosting/${imagePageIdentifier}`);
    await page.waitForLoadState('networkidle');

    // Verify page content is visible on the direct page
    await expect(page.locator(`text=${imagePageName}`)).toBeVisible({ timeout: 5000 });

    // Verify image is loaded on detailed page
    await expect(page.locator('img[alt="New alt text for ' + uploadedImageName + '"]')).toBeVisible({ timeout: 5000 });

    // Take screenshot
    await page.screenshot({ path: '/tmp/image-upload-success.png', fullPage: true });
  });
});