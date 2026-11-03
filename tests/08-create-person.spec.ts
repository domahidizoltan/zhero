import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';

test.describe('08 Person Page Creation', () => {
  test('should create Person schema if needed, then create a new Person page with random data', async ({ page }) => {
    test.setTimeout(60000);

    // Navigate to admin page list - this loads the full admin layout with schemaorg.js
    await page.goto('/admin/page/list', { waitUntil: 'domcontentloaded' });
    await page.waitForLoadState('networkidle');

    // Check if Person schema already exists by looking for the schema link
    const personLink = page.locator('a[hx-get="/admin/page/list/Person"]');
    if (await personLink.isVisible({ timeout: 3000 })) {
      console.log('Person schema already exists, skipping creation');
    } else {
      // Create Person schema
      console.log('Creating Person schema...');

      // Click the "Create schema" button in the sidebar to load the schema search via HTMX
      await page.click('a:has-text("Create schema")');
      await page.waitForLoadState('networkidle');

      // Wait for the schema search to load and TomSelect to initialize
      // The #schema-class-loading element is removed by fillSchemaClasses() in schemaorg.js
      await page.waitForSelector('#schema-class-loading', { state: 'detached', timeout: 10000 });
      await page.waitForSelector('.ts-control', { state: 'visible', timeout: 5000 });

      // Type "Person" in the TomSelect control input
      await page.fill('.ts-control input', 'Person');

      // Wait for the filtered option to appear and click it
      await page.waitForSelector('.ts-dropdown .option:has-text("Person")', { timeout: 5000 });
      await page.click('.ts-dropdown .option:has-text("Person")');

      // Click the green "Create" button next to the dropdown
      await page.click('button.btn-success:has-text("Create")');

      // Wait for navigation to schema edit page
      await page.waitForLoadState('networkidle');
      await page.waitForURL('**/admin/schema/edit/Person**', { timeout: 5000 });

      // Verify we're on the schema edit page
      await expect(page.locator('h1:has-text("Person")')).toBeVisible();

      // Check "Show hidden properties" to reveal all properties
      await page.check('#show-hidden-properties-toggle');
      await page.waitForTimeout(500);

      // Set Identifier to "identifier" - also update the hidden loaded-identifier input
      await page.waitForFunction(() => {
        const select = document.querySelector('#identifier');
        return select && select.options.length > 1;
      }, { timeout: 5000 });
      await page.selectOption('#identifier', 'identifier');
      await page.evaluate(() => {
        document.getElementById('loaded-identifier').value = 'identifier';
      });

      // Set Secondary Identifier to "name" - also update the hidden loaded-secondary-identifier input
      await page.waitForFunction(() => {
        const select = document.querySelector('#secondary-identifier');
        return select && select.options.length > 1;
      }, { timeout: 5000 });
      await page.selectOption('#secondary-identifier', 'name');
      await page.evaluate(() => {
        document.getElementById('loaded-secondary-identifier').value = 'name';
      });

      // Configure Person properties using Playwright native methods
      // birthPlace: listable, type: Place, HTML Component: TextInput
      await page.check('div[data-property-name="birthPlace"] input[name="property-listable"][value="birthPlace"]');
      await page.selectOption('#prop-type-birthPlace', 'Place');
      await page.selectOption('#prop-component-birthPlace', 'TextInput');

      // name: mandatory, searchable, listable, type: Text, HTML Component: TextInput
      await page.check('div[data-property-name="name"] input[name="property-mandatory"][value="name"]');
      await page.check('div[data-property-name="name"] input[name="property-searchable"][value="name"]');
      await page.check('div[data-property-name="name"] input[name="property-listable"][value="name"]');
      await page.selectOption('#prop-type-name', 'Text');
      await page.selectOption('#prop-component-name', 'TextInput');

      // identifier: type: PropertyValue, HTML Component: TextInput
      await page.selectOption('#prop-type-identifier', 'PropertyValue');
      await page.selectOption('#prop-component-identifier', 'TextInput');

      // image: type: ImageObject, HTML Component: Image
      await page.selectOption('#prop-type-image', 'ImageObject');
      await page.selectOption('#prop-component-image', 'Image');

      // Set property order
      await page.evaluate(() => {
        const desiredOrder = ['birthPlace', 'identifier', 'image', 'name'];
        document.getElementById('property-order').value = desiredOrder.join(',');

        // Disable ALL property fieldsets first
        document.querySelectorAll('fieldset[name$="-fieldset"]').forEach(fs => {
          if (fs.name !== 'identifiers-fieldset') {
            fs.disabled = true;
          }
        });

        // Enable only the desired properties
        const desiredProperties = ['birthPlace', 'identifier', 'image', 'name'];
        desiredProperties.forEach(propName => {
          const fs = document.querySelector(`fieldset[name="${propName}-fieldset"]`);
          if (fs) fs.disabled = false;
        });

        // Ensure types and components are set correctly
        document.querySelector('#prop-type-birthPlace').value = 'Place';
        document.querySelector('#prop-component-birthPlace').value = 'TextInput';
        document.querySelector('#prop-type-identifier').value = 'PropertyValue';
        document.querySelector('#prop-component-identifier').value = 'TextInput';
        document.querySelector('#prop-type-image').value = 'ImageObject';
        document.querySelector('#prop-component-image').value = 'Image';
        document.querySelector('#prop-type-name').value = 'Text';
        document.querySelector('#prop-component-name').value = 'TextInput';
      });

      await page.waitForTimeout(500);

      // Click the Create button to submit
      await page.click("button[type='submit']:has-text('Create')");

      // Wait for redirect
      await page.waitForLoadState('networkidle');

      // Navigate to admin page list
      await page.goto('/admin/page/list');
      await page.waitForLoadState('networkidle');

      // Verify Person schema appears in sidebar
      await expect(page.locator('a[hx-get="/admin/page/list/Person"]')).toBeVisible({ timeout: 5000 });
    }

    // Now create a Person page
    // Generate random test data using faker
    const testName = `Test Person ${faker.string.alphanumeric(6)}`;
    const testBirthPlace = `${faker.location.city()} ${faker.string.alphanumeric(4)}`;

    // Click on Person schema link
    await page.click("a[hx-get='/admin/page/list/Person']");
    await page.waitForLoadState('networkidle');

    // Navigate to create page
    await page.goto('/admin/page/create/Person');
    await page.waitForLoadState('networkidle');

    // Fill in the form fields
    // Fill name (required)
    await page.fill('input[name="field-name"]', testName);

    // Fill birth place
    await page.fill('input[name="field-birthPlace"]', testBirthPlace);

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
    await page.screenshot({ path: '/tmp/create-person-success.png', fullPage: true });
  });
});