import { test, expect } from '@playwright/test';
import { faker } from '@faker-js/faker';

test.describe('09 Cross-Page References', () => {
  let author1PageName: string;
  let author1PageIdentifier: string;
  let author2PageName: string;
  let author2PageIdentifier: string;
  let blogPageName: string;
  let blogPageIdentifier: string;
  let targetBlogPageName: string;
  let targetBlogPageIdentifier: string;

  test('should create Person pages, then BlogPosting with author reference and BlogPosting reference, verify public display', async ({ page }) => {
    // ============================================
    // Step 1: Create two Person pages (authors)
    // Person schema has: name, birthPlace, identifier, image
    // ============================================
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    // Click on Person schema link
    const personLink = page.locator('a[hx-get="/admin/page/list/Person"]');
    await expect(personLink).toBeVisible({ timeout: 5000 });
    await personLink.click();
    await page.waitForLoadState('networkidle');

    // Create first author
    await page.click('a[href="/admin/page/create/Person"]');
    await page.waitForLoadState('networkidle');

    author1PageName = `Author ${faker.person.firstName()} ${faker.person.lastName()} ${faker.string.alphanumeric(4)}`;
    const author1BirthPlace = `${faker.location.city()} ${faker.string.alphanumeric(4)}`;

    await page.fill('input[name="field-name"]', author1PageName);
    await page.fill('input[name="field-birthPlace"]', author1BirthPlace);
    await page.check('input[name="is-enabled"]');

    // Expand Meta section
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);
    await page.fill('input[name="meta-title"]', `Author: ${author1PageName}`);
    await page.fill('textarea[name="meta-description"]', `Author bio for ${author1PageName}`);
    await page.fill('input[name="meta-og-title"]', `Author: ${author1PageName}`);
    await page.fill('textarea[name="meta-og-description"]', `Author bio for ${author1PageName}`);

    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    // Create second author
    await page.click('a[href="/admin/page/create/Person"]');
    await page.waitForLoadState('networkidle');

    author2PageName = `Author ${faker.person.firstName()} ${faker.person.lastName()} ${faker.string.alphanumeric(4)}`;
    const author2BirthPlace = `${faker.location.city()} ${faker.string.alphanumeric(4)}`;

    await page.fill('input[name="field-name"]', author2PageName);
    await page.fill('input[name="field-birthPlace"]', author2BirthPlace);
    await page.check('input[name="is-enabled"]');

    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    // Search for authors to get their identifiers
    await page.fill('input[name="search"]', author1PageName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    let authorIdCell = page.locator(`#page-list-content tr:has-text("${author1PageName}") td:first-child`);
    author1PageIdentifier = await authorIdCell.textContent() || '';
    console.log('Author 1 identifier:', author1PageIdentifier);

    await page.fill('input[name="search"]', author2PageName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    authorIdCell = page.locator(`#page-list-content tr:has-text("${author2PageName}") td:first-child`);
    author2PageIdentifier = await authorIdCell.textContent() || '';
    console.log('Author 2 identifier:', author2PageIdentifier);

    // ============================================
    // Step 2: Create a target BlogPosting to reference in "text" field
    // ============================================
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    await page.click('a[hx-get="/admin/page/list/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    await page.click('a[href="/admin/page/create/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    targetBlogPageName = `Target Blog Post ${faker.string.alphanumeric(4)}`;
    const targetBlogDescription = faker.lorem.paragraphs(2);

    await page.fill('input[name="field-name"]', targetBlogPageName);
    await page.fill('input[name="field-description"]', targetBlogDescription);
    await page.check('input[name="is-enabled"]');

    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    await page.fill('input[name="search"]', targetBlogPageName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    const targetBlogIdCell = page.locator(`#page-list-content tr:has-text("${targetBlogPageName}") td:first-child`);
    targetBlogPageIdentifier = await targetBlogIdCell.textContent() || '';
    console.log('Target BlogPosting identifier:', targetBlogPageIdentifier);

    // ============================================
    // Step 3: Create main BlogPosting with:
    // - author reference in "author" field (Person)
    // - BlogPosting reference in "text" field
    // ============================================
    await page.goto('/admin/page/list');
    await page.waitForLoadState('networkidle');

    await page.click('a[hx-get="/admin/page/list/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    await page.click('a[href="/admin/page/create/BlogPosting"]');
    await page.waitForLoadState('networkidle');

    blogPageName = `Blog Post by ${author1PageName} ${faker.string.alphanumeric(4)}`;
    const blogDescription = faker.lorem.paragraphs(2);

    await page.fill('input[name="field-name"]', blogPageName);
    await page.fill('input[name="field-description"]', blogDescription);

    // --- Add author reference in "author" field ---
    // The "author" field is a ReferenceSearch component with data-field-type="Person", so modal directly shows reference list
    await page.click('input[name="field-author"]');
    await page.keyboard.type('#');
    await page.waitForTimeout(500);

    await page.waitForSelector('#search-reference', { timeout: 5000 });
    await page.waitForSelector('#select-ref', { timeout: 5000 });

    await page.selectOption('#select-ref', author1PageIdentifier);
    await page.waitForTimeout(300);

    await page.fill('input[name="link-text"]', author1PageName);
    await page.fill('input[name="alt-text"]', author1PageName);
    await page.locator('#search-reference button:has-text("Create")').click();
    await page.waitForTimeout(500);
    await expect(page.locator('#search-reference')).not.toBeVisible({ timeout: 2000 });

    // --- Add BlogPosting reference in "text" field ---
    const textArea = page.locator('textarea[name="field-text"]');
    await textArea.click();
    await page.keyboard.type(faker.lorem.paragraphs(2));
    await page.keyboard.press('Enter');
    await page.keyboard.press('Enter');
    await page.keyboard.type('See also: ');

    // Type # to trigger reference modal
    await page.keyboard.type('#');
    await page.waitForTimeout(500);

    await page.waitForSelector('#search-reference', { timeout: 5000 });
    await page.waitForSelector('#select-ref-type', { timeout: 5000 });

    // Select BlogPosting type
    await page.selectOption('#select-ref-type', 'BlogPosting');
    await page.click('button:has-text("Select")');
    await page.waitForSelector('#select-ref', { timeout: 5000 });

    await page.selectOption('#select-ref', targetBlogPageIdentifier);
    await page.waitForTimeout(300);

    await page.fill('input[name="link-text"]', targetBlogPageName);
    await page.fill('input[name="alt-text"]', 'Related article');
    await page.locator('#search-reference button:has-text("Create")').click();
    await page.waitForTimeout(500);
    await expect(page.locator('#search-reference')).not.toBeVisible({ timeout: 2000 });

    // Add more text after the reference
    await page.keyboard.press('Enter');
    await page.keyboard.press('Enter');
    await page.keyboard.type(faker.lorem.paragraphs(2));

    await page.check('input[name="is-enabled"]');

    // Expand Meta section for blog post
    await page.click('details summary:has-text("Meta")');
    await page.waitForTimeout(300);
    await page.fill('input[name="meta-title"]', `Blog: ${blogPageName}`);
    await page.fill('textarea[name="meta-description"]', `Blog post by ${author1PageName}`);
    await page.fill('input[name="meta-og-title"]', `Blog: ${blogPageName}`);
    await page.fill('textarea[name="meta-og-description"]', `Blog post by ${author1PageName}`);

    await page.click("button[type='submit']:has-text('Create')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');

    // Search for the blog page to get its identifier
    await page.fill('input[name="search"]', blogPageName);
    await page.click('button:has-text("Search")');
    await page.waitForLoadState('networkidle');
    await page.waitForSelector('#page-list-content', { timeout: 5000 });
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    const blogIdCell = page.locator(`#page-list-content tr:has-text("${blogPageName}") td:first-child`);
    blogPageIdentifier = await blogIdCell.textContent() || '';
    console.log('Blog page identifier:', blogPageIdentifier);

    // ============================================
    // Step 4: Verify on public BlogPosting page - both references render as links
    // ============================================
    await page.goto('http://localhost:18080/BlogPosting/' + blogPageIdentifier);
    await page.waitForLoadState('networkidle');

    // Verify author name appears as a link
    await expect(page.locator(`a:has-text("${author1PageName}")`)).toBeVisible({ timeout: 5000 });
    const authorLink = page.locator(`a:has-text("${author1PageName}")`).first();
    const authorHref = await authorLink.getAttribute('href');
    expect(authorHref).toContain(author1PageIdentifier);

    // Verify target BlogPosting link appears
    await expect(page.locator(`a:has-text("${targetBlogPageName}")`)).toBeVisible({ timeout: 5000 });
    const blogLink = page.locator(`a:has-text("${targetBlogPageName}")`).first();
    const blogHref = await blogLink.getAttribute('href');
    expect(blogHref).toContain(targetBlogPageIdentifier);

    // ============================================
    // Step 5: Test reference edit - double-click on reference in admin to open modal
    // ============================================
    await page.goto('/admin/page/edit/BlogPosting/' + blogPageIdentifier);
    await page.waitForLoadState('networkidle');

    // Double-click on the author reference in the "author" field
    await page.locator('input[name="field-author"]').dblclick();
    await page.waitForTimeout(500);

    // Wait for modal to appear with the reference pre-filled
    await page.waitForSelector('#search-reference', { timeout: 5000 });

    // Verify the link text is pre-filled
    const linkTextValue = await page.locator('input[name="link-text"]').inputValue();
    expect(linkTextValue).toBe(author1PageName);

    // Update link text
    const newAuthorLinkText = `Updated ${author1PageName}`;
    await page.fill('input[name="link-text"]', newAuthorLinkText);

    // Click Update button in the modal
    await page.locator('#search-reference button:has-text("Update")').click();
    await page.waitForTimeout(500);

    // Modal should close
    await expect(page.locator('#search-reference')).not.toBeVisible({ timeout: 2000 });

    // Save the page
    await page.click("button[type='submit']:has-text('Update')");
    await page.waitForLoadState('networkidle');
    await page.waitForURL('**/admin/page/list**', { timeout: 5000 });

    // Verify updated reference on public page
    await page.goto('http://localhost:18080/BlogPosting/' + blogPageIdentifier);
    await page.waitForLoadState('networkidle');

    await expect(page.locator(`a:has-text("${newAuthorLinkText}")`)).toBeVisible({ timeout: 5000 });

    // ============================================
    // Step 6: Test Preview shows references
    // ============================================
    await page.goto('/admin/page/edit/BlogPosting/' + blogPageIdentifier);
    await page.waitForLoadState('networkidle');

    // Preview button uses hardcoded port 8080 in page.js, but test server runs on 18080
    // Navigate directly to preview URL on correct port
    const previewUrl = `http://localhost:18080/preview/BlogPosting/${blogPageIdentifier}`;
    await page.goto(previewUrl);
    await page.waitForLoadState('networkidle');

    // Verify references appear in preview
    await expect(page.locator(`a:has-text("${newAuthorLinkText}")`)).toBeVisible({ timeout: 5000 });
    await expect(page.locator(`a:has-text("${targetBlogPageName}")`)).toBeVisible({ timeout: 5000 });

    // ============================================
    // Step 7: Verify public page has both references with link and alt texts
    // ============================================
    await page.goto('http://localhost:18080/BlogPosting/' + blogPageIdentifier);
    await page.waitForLoadState('networkidle');

    // Verify both links exist with correct alt texts
    const updatedAuthorLink = page.locator(`a:has-text("${newAuthorLinkText}")`).first();
    await expect(updatedAuthorLink).toBeVisible({ timeout: 5000 });
    const authorAlt = await updatedAuthorLink.getAttribute('alt');
    expect(authorAlt).toBe(author1PageName); // alt text was set to author name

    const targetBlogLink = page.locator(`a:has-text("${targetBlogPageName}")`).first();
    await expect(targetBlogLink).toBeVisible({ timeout: 5000 });
    const blogAlt = await targetBlogLink.getAttribute('alt');
    expect(blogAlt).toBe('Related article'); // alt text was set to "Related article"

    // Take screenshot
    await page.screenshot({ path: '/tmp/references-success.png', fullPage: true });
  });
});