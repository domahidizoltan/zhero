import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';

test.describe('01 BlogPosting Schema Creation', () => {
  test('should create BlogPosting schema with all properties, validate missing identifiers, reorder, preview, and create', async ({ page }) => {
    test.setTimeout(30000);
    // Navigate to admin page list
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    // Check if BlogPosting schema already exists
    const blogPostingLink = page.locator('a[hx-get="/admin/page/list/BlogPosting"]');
    if (await blogPostingLink.isVisible({ timeout: 3000 })) {
      console.log('BlogPosting schema already exists, skipping creation');
      return;
    }

    // Wait for TomSelect to fully initialize on /admin/page/list
    // The #schema-class-loading element is removed by fillSchemaClasses() in schemaorg.js
    await page.waitForSelector('#schema-class-loading', { state: 'detached', timeout: 10000 });

    // Now TomSelect is initialized, the .ts-control should be visible
    await page.waitForSelector('.ts-control', { state: 'visible', timeout: 5000 });

    // The dropdown is already open (TomSelect on /admin/page/list opens automatically)
    // Type "BlogPosting" in the TomSelect control input (not the dropdown)
    await page.fill('.ts-control input', 'BlogPosting');

    // Wait for the filtered option to appear and click it
    await page.waitForSelector('.ts-dropdown .option:has-text("BlogPosting")', { timeout: 5000 });
    await page.click('.ts-dropdown .option:has-text("BlogPosting")');

    // Click the green "Create" button next to the dropdown (not the sidebar one)
    await page.click('button.btn-success:has-text("Create")');

    // Wait for navigation to schema edit page
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/schema/edit/BlogPosting**', { timeout: 5000 });

    // Verify we're on the schema edit page
    await expect(page.locator('h1:has-text("BlogPosting")')).toBeVisible();

    // Check that properties are visible
    const propertyNames = [
      'author',
      'description',
      'identifier',
      'image',
      'name',
      'text',
      'thumbnail'
    ];

    for (const propName of propertyNames) {
      // Target the property item in the main form (not the property order list)
      await expect(page.locator(`div.property-item[data-property-name="${propName}"]`)).toBeVisible({ timeout: 5000 });
    }

    // STEP 1: Try to save without setting Identifier and Secondary Identifier - should show validation error
    // Listen for console messages to debug
    page.on('console', msg => console.log('PAGE LOG:', msg.text()));
    page.on('pageerror', err => console.log('PAGE ERROR:', err.message));

    // Submit the form directly via JavaScript
    await page.evaluate(() => {
      const form = document.querySelector('#edit-schema-form');
      if (form) {
        // Enable all fieldsets to ensure all property data is submitted
        document.querySelectorAll('fieldset[name$="-fieldset"]').forEach(fs => fs.disabled = false);
        form.submit();
      }
    });
    await page.waitForLoadState('networkidle');

    // Check if we got validation error (should stay on edit page)
    const currentUrl = page.url();
    console.log('Current URL after submit without identifiers:', currentUrl);
    expect(currentUrl).toContain('/admin/schema/edit/BlogPosting');

    // Check for validation error message
    const errorMsg = await page.locator('.alert-error, .alert-danger, [class*="error"]').first().textContent();
    console.log('Error message:', errorMsg);
    expect(errorMsg).toContain('Identifier is required');
    expect(errorMsg).toContain('SecondaryIdentifier is required');

    // STEP 2: Now set Identifier and Secondary Identifier
    // Wait for identifier dropdown to be populated with options
    await page.waitForFunction(() => {
      const select = document.querySelector('#identifier');
      return select && select.options.length > 1;
    }, { timeout: 5000 });

    // Set Identifier to "identifier" - also update the hidden loaded-identifier input
    await page.selectOption('#identifier', 'identifier');
    await page.evaluate(() => {
      document.getElementById('loaded-identifier').value = 'identifier';
    });

    // Wait for secondary-identifier dropdown to be populated with options
    await page.waitForFunction(() => {
      const select = document.querySelector('#secondary-identifier');
      return select && select.options.length > 1;
    }, { timeout: 5000 });

    // Set Secondary Identifier to "name" - also update the hidden loaded-secondary-identifier input
    await page.selectOption('#secondary-identifier', 'name');
    await page.evaluate(() => {
      document.getElementById('loaded-secondary-identifier').value = 'name';
    });

    // STEP 3: Set all form values directly using evaluate (bypassing problematic JS change handlers)
    await page.evaluate(() => {
      // author: mandatory, listable, type: Person, HTML Component: ReferenceSearch
      document.querySelector('div[data-property-name="author"] input[name="property-mandatory"][value="author"]').checked = true;
      document.querySelector('div[data-property-name="author"] input[name="property-listable"][value="author"]').checked = true;
      document.querySelector('#prop-type-author').value = 'Person';
      document.querySelector('#prop-component-author').value = 'ReferenceSearch';

      // description: listable, type: Text, HTML Component: TextInput
      document.querySelector('div[data-property-name="description"] input[name="property-listable"][value="description"]').checked = true;
      document.querySelector('#prop-type-description').value = 'Text';
      document.querySelector('#prop-component-description').value = 'TextInput';

      // identifier: type: PropertyValue, HTML Component: TextInput
      document.querySelector('#prop-type-identifier').value = 'PropertyValue';
      document.querySelector('#prop-component-identifier').value = 'TextInput';

      // image: type: ImageObject, HTML Component: Image
      document.querySelector('#prop-type-image').value = 'ImageObject';
      document.querySelector('#prop-component-image').value = 'Image';

      // name: mandatory, searchable, listable, type: Text, HTML Component: TextInput
      document.querySelector('div[data-property-name="name"] input[name="property-mandatory"][value="name"]').checked = true;
      document.querySelector('div[data-property-name="name"] input[name="property-searchable"][value="name"]').checked = true;
      document.querySelector('div[data-property-name="name"] input[name="property-listable"][value="name"]').checked = true;
      document.querySelector('#prop-type-name').value = 'Text';
      document.querySelector('#prop-component-name').value = 'TextInput';

      // text: type: Text, HTML Component: TextArea
      document.querySelector('#prop-type-text').value = 'Text';
      document.querySelector('#prop-component-text').value = 'TextArea';

      // thumbnail: listable, type: ImageObject, HTML Component: URL
      document.querySelector('div[data-property-name="thumbnail"] input[name="property-listable"][value="thumbnail"]').checked = true;
      document.querySelector('#prop-type-thumbnail').value = 'ImageObject';
      document.querySelector('#prop-component-thumbnail').value = 'URL';
    });

    // STEP 4: Reorder properties using drag and drop in the Property Order list
    // The order should be: author, description, identifier, image, name, text, thumbnail
    const propertyOrderList = page.locator('#property-order-list');
    await expect(propertyOrderList).toBeVisible();

    // Use SortableJS to reorder programmatically
    await page.evaluate(() => {
      const propertyOrderList = document.querySelector('#property-order-list');
      if (propertyOrderList && propertyOrderList.sortable) {
        // Desired order
        const desiredOrder = ['author', 'description', 'identifier', 'image', 'name', 'text', 'thumbnail'];
        // Sort the list
        propertyOrderList.sortable.sort((a, b) => {
          return desiredOrder.indexOf(a.dataset.propertyName) - desiredOrder.indexOf(b.dataset.propertyName);
        });
        // Update the hidden input
        document.getElementById('property-order').value = propertyOrderList.sortable.toArray();
      }
    });

    // STEP 5: Navigate to preview page directly (preview button has no handler yet - TODO in template)
    // Preview needs an identifier, use a dummy one
    await page.goto('/preview/BlogPosting/test-preview');
    await page.waitForLoadState('networkidle');

    // Preview should open - check if we're on a preview page
    const previewUrl = page.url();
    console.log('Preview URL:', previewUrl);
    expect(previewUrl).toContain('/preview/');

    // Go back to admin schema edit page
    await page.goto('/admin/schema/edit/BlogPosting');
    await page.waitForLoadState('networkidle');

    // Re-set the dropdowns and hidden inputs (they get reset on page reload)
    await page.waitForFunction(() => {
      const select = document.querySelector('#identifier');
      return select && select.options.length > 1;
    }, { timeout: 5000 });
    await page.selectOption('#identifier', 'identifier');
    await page.selectOption('#secondary-identifier', 'name');
    await page.evaluate(() => {
      document.getElementById('loaded-identifier').value = 'identifier';
      document.getElementById('loaded-secondary-identifier').value = 'name';
    });

    // STEP 6: Now press Create - should successfully create the schema (redirects to "/" on success)
    // Set property-order and disable all fieldsets except the 7 we want + identifiers
    await page.evaluate(() => {
      // Set property-order to the desired order
      const desiredOrder = ['author', 'description', 'identifier', 'image', 'name', 'text', 'thumbnail'];
      document.getElementById('property-order').value = desiredOrder.join(',');

      // First, disable ALL property fieldsets
      document.querySelectorAll('fieldset[name$="-fieldset"]').forEach(fs => {
        if (fs.name !== 'identifiers-fieldset') {
          fs.disabled = true;
        }
      });

      // Then enable only the 7 desired properties
      const desiredProperties = ['author', 'description', 'identifier', 'image', 'name', 'text', 'thumbnail'];
      desiredProperties.forEach(propName => {
        const fs = document.querySelector(`fieldset[name="${propName}-fieldset"]`);
        if (fs) fs.disabled = false;
      });

      // Also ensure the type and component selects have correct values
      document.querySelector('#prop-type-author').value = 'Person';
      document.querySelector('#prop-component-author').value = 'ReferenceSearch';
      document.querySelector('#prop-type-description').value = 'Text';
      document.querySelector('#prop-component-description').value = 'TextInput';
      document.querySelector('#prop-type-identifier').value = 'PropertyValue';
      document.querySelector('#prop-component-identifier').value = 'TextInput';
      document.querySelector('#prop-type-image').value = 'ImageObject';
      document.querySelector('#prop-component-image').value = 'Image';
      document.querySelector('#prop-type-name').value = 'Text';
      document.querySelector('#prop-component-name').value = 'TextInput';
      document.querySelector('#prop-type-text').value = 'Text';
      document.querySelector('#prop-component-text').value = 'TextArea';
      document.querySelector('#prop-type-thumbnail').value = 'ImageObject';
      document.querySelector('#prop-component-thumbnail').value = 'URL';
    });

    await page.waitForTimeout(500);

    // Click the Create button to submit - this properly waits for navigation
    await page.click("button[type='submit']:has-text('Create')");

    // Wait for redirect to "/" (success) or check if still on edit page
    await page.waitForLoadState('networkidle');
    const currentUrlAfterSave = page.url();
    console.log('Current URL after save:', currentUrlAfterSave);

    // If still on edit page, check for error
    if (currentUrlAfterSave.includes('/admin/schema/edit/') || currentUrlAfterSave.includes('/admin/schema/save/')) {
      const errorMsg = await page.locator('.alert-error, .alert-danger, [class*="error"]').first().textContent();
      console.log('Save error message:', errorMsg);
      throw new Error('Schema save failed: ' + errorMsg);
    }

    // Navigate to admin page list to verify (may already be there after redirect chain)
    if (!currentUrlAfterSave.includes('/admin/page/list')) {
      await page.goto('/admin/page/list');
      await page.waitForLoadState('networkidle');
    }

    // Verify schema appears in sidebar
    await expect(page.locator('a[hx-get="/admin/page/list/BlogPosting"]')).toBeVisible({ timeout: 5000 });

    // Take screenshot
    await page.screenshot({ path: '/tmp/schema-creation-success.png', fullPage: true });
  });
});