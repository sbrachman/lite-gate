import { Page } from '@playwright/test';
import { expect } from '@playwright/test';

/**
 * Register a new user and wait for dashboard.
 * Returns the email of the registered user.
 */
export async function registerNewUser(page: Page): Promise<string> {
    const timestamp = Date.now();
    const random = Math.floor(Math.random() * 1000000);
    const email = `testuser_${timestamp}_${random}@example.com`;
    const password = 'Password123!';

    await page.goto('/');
    await page.evaluate(() => localStorage.clear());
    await page.reload();

    await expect(page.locator('#email')).toBeVisible({ timeout: 10000 });

    await page.locator('button[type="button"]').filter({ hasText: 'Register' }).click();
    await expect(page.locator('#name')).toBeVisible();

    await page.locator('#name').fill(`Test User ${timestamp}`);
    await page.locator('#email').fill(email);
    await page.locator('#password').fill(password);
    await page.locator('button[type="submit"]').click();

    // The Dashboard is at "/" once logged in/registered
    await expect(page.locator('h1')).toContainText('Dashboard', { timeout: 15000 });
    return email;
}

/**
 * Navigate to Settings page using sidebar.
 */
export async function navigateToSettings(page: Page): Promise<void> {
    await page.locator('nav a[href="/settings"]').click();
    await expect(page.locator('h1')).toContainText('Settings', { timeout: 10000 });
    await page.waitForTimeout(1000);
}

/**
 * Navigate to Flags page using sidebar.
 */
export async function navigateToFlags(page: Page): Promise<void> {
    // Wait for any modals/overlays to close
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(500);

    // Use direct navigation instead of clicking to avoid overlay issues
    await page.goto('/flags');
    await expect(page.locator('h1')).toContainText('Feature Flags', { timeout: 10000 });
    await page.waitForTimeout(1000);
}

/**
 * Navigate to Segments page using sidebar.
 */
export async function navigateToSegments(page: Page): Promise<void> {
    await page.locator('nav a[href="/segments"]').click();
    await expect(page.locator('h1')).toContainText('Segments', { timeout: 10000 });
    await page.waitForTimeout(1000);
}

/**
 * Navigate to Webhooks page using sidebar.
 */
export async function navigateToWebhooks(page: Page): Promise<void> {
    await page.locator('nav a[href="/webhooks"]').click();
    await expect(page.locator('h1')).toContainText('Webhooks', { timeout: 10000 });
    await page.waitForTimeout(1000);
}

/**
 * Navigate to Playground page using sidebar.
 */
export async function navigateToPlayground(page: Page): Promise<void> {
    await page.locator('nav a[href="/playground"]').click();
    await expect(page.locator('h1')).toContainText('Evaluation Playground', { timeout: 10000 });
    await page.waitForTimeout(1000);
}

/**
 * Create a new project from the Settings page.
 * Must be on Settings page before calling.
 */
export async function createProject(page: Page, projectName: string): Promise<void> {
    await expect(page.locator('h2:has-text("Projects")')).toBeVisible({ timeout: 10000 });

    // Click plus button near Projects header
    const projectsHeader = page.locator('h2:has-text("Projects")');
    const projectsSection = projectsHeader.locator('..');
    const addBtn = projectsSection.locator('button').first();
    await expect(addBtn).toBeVisible({ timeout: 5000 });
    await addBtn.click();

    await expect(page.locator('h3:has-text("Create New Project")')).toBeVisible({ timeout: 10000 });

    await page.getByLabel('Project Name').fill(projectName);

    // Click Create Project button
    await page.waitForTimeout(500);
    const responsePromise = page.waitForResponse(resp => resp.url().includes('/projects') && resp.request().method() === 'POST');
    await page.getByRole('button', { name: 'Create Project' }).click();
    const response = await responsePromise;
    if (!response.ok()) {
        console.log(`CREATE PROJECT FAILED: ${response.status()} ${await response.text()}`);
    }

    // Wait for modal to close (success indicator)
    await expect(page.locator('h3:has-text("Create New Project")')).not.toBeVisible({ timeout: 15000 });
    // Wait for page to update
    await page.waitForTimeout(1000);
}

/**
 * Setup a new user with a project.
 * Should be called at the start of tests that need a project.
 */
export async function setupUserWithProject(page: Page): Promise<{ email: string; projectName: string }> {
    const email = await registerNewUser(page);
    const projectName = `TestProject_${Date.now()}`;

    await navigateToSettings(page);
    await createProject(page, projectName);

    return { email, projectName };
}

/**
 * Select a global environment from the header dropdown.
 */
export async function selectGlobalEnvironment(page: Page, envName: string): Promise<void> {
    // Wait for page to be stable
    await page.waitForLoadState('networkidle');

    // The environment selector in the Playground page sidebar has buttons for each env
    // Look for the env button in the Playground's own environment selector
    const envButton = page.getByRole('button', { name: envName, exact: true }).first();
    await expect(envButton).toBeVisible({ timeout: 10000 });
    await envButton.click();

    // Wait for the selection to take effect
    await page.waitForTimeout(500);
}

/**
 * Create a new feature flag from the Flags page.
 * Must be on Flags page and have a project before calling.
 */
export async function createFlag(page: Page, flagName: string, flagKey: string): Promise<void> {
    // Wait for the page content to fully load
    await page.waitForLoadState('networkidle');

    // Wait for the page to be fully loaded (New Flag button indicates data is ready)
    const newFlagBtn = page.getByRole('button', { name: /new flag/i }).first();
    await expect(newFlagBtn).toBeVisible({ timeout: 10000 });

    // Give the page a moment to finish rendering
    await page.waitForTimeout(500);

    await newFlagBtn.click();

    await expect(page.locator('h3:has-text("Create Feature Flag")')).toBeVisible({ timeout: 10000 });

    await page.getByLabel('Name').fill(flagName);
    await page.getByLabel('Key').fill(flagKey);

    // Wait for creation request to complete
    const responsePromise = page.waitForResponse(resp => resp.url().includes('/flags') && resp.request().method() === 'POST');
    await page.getByRole('button', { name: 'Create Flag' }).click();
    const response = await responsePromise;

    if (!response.ok()) {
        console.log(`CREATE FLAG FAILED: ${response.status()} ${await response.text()}`);
    }
    expect(response.status()).toBe(201);

    // Wait for modal to close
    await expect(page.locator('h3:has-text("Create Feature Flag")')).not.toBeVisible({ timeout: 15000 });

    // Check if the flag appears in the list
    await expect(page.locator(`text=${flagName}`)).toBeVisible({ timeout: 15000 });
}

/**
 * Create a new environment from the Settings page.
 * Must be on Settings page before calling.
 */
export async function createEnvironment(page: Page, envName: string, envKey: string): Promise<void> {
    // Navigate to settings first
    await page.goto('/settings');
    await page.waitForLoadState('networkidle');

    // Click "Add Environment" button (redesigned Settings page)
    const addEnvBtn = page.getByRole('button', { name: /add environment/i }).first();
    await expect(addEnvBtn).toBeVisible({ timeout: 10000 });
    await addEnvBtn.click();

    // Wait for modal to appear (looks for "Create Environment" heading or inputs)
    await page.waitForTimeout(500);

    // Fill environment name and key
    await page.getByLabel('Name').fill(envName);
    await page.getByLabel('Key').fill(envKey);

    await page.getByRole('button', { name: /create environment/i }).click();

    // Wait for success toast
    await expect(page.locator('text=Environment created successfully')).toBeVisible({ timeout: 10000 });

    // Verify it appeared in the list
    await expect(page.locator('text=' + envName).first()).toBeVisible({ timeout: 10000 });
}

/**
 * Open the global search modal.
 * Can be called from any page after login.
 */
export async function openGlobalSearch(page: Page): Promise<void> {
    // Use Cmd+K (Mac) or Ctrl+K (other platforms)
    await page.keyboard.press('Meta+k');
    // Wait for search modal to appear
    await expect(page.locator('input[placeholder="Search flags..."]').last()).toBeVisible({ timeout: 5000 });
}

/**
 * Search for a flag using the global search modal.
 * Opens search and types the query.
 */
export async function searchForFlag(page: Page, query: string): Promise<void> {
    await openGlobalSearch(page);
    const searchInput = page.locator('input[placeholder="Search flags..."]').last();
    await searchInput.fill(query);
    await page.waitForTimeout(300); // Wait for filter to apply
}

/**
 * Navigate to a flag detail page and open the edit modal for a rule.
 * Returns after the edit modal is visible.
 */
export async function editRule(page: Page, ruleIndex: number): Promise<void> {
    // Find the rule card by index (Rule 1, Rule 2, etc.)
    const ruleCard = page.locator(`text=Rule ${ruleIndex + 1}`).locator('..').locator('..');

    // Click the edit (pencil) button
    const editButton = ruleCard.locator('button').filter({ has: page.locator('svg.h-5.w-5') }).first();
    await editButton.click();

    // Wait for edit modal to appear
    await expect(page.locator('h3:has-text("Edit Targeting Rule")')).toBeVisible({ timeout: 5000 });
}

/**
 * Delete a flag from the flag list page.
 * Must be on the flags page.
 */
export async function deleteFlag(page: Page, flagName: string): Promise<void> {
    // Find the flag row
    const flagRow = page.locator(`text=${flagName}`).locator('..').locator('..');

    // Click the delete button (trash icon)
    const deleteButton = flagRow.locator('button').filter({ has: page.locator('svg') }).last();
    await deleteButton.click();

    // Confirm deletion if there's a confirmation dialog
    const confirmButton = page.getByRole('button', { name: /delete|confirm/i });
    if (await confirmButton.isVisible({ timeout: 2000 }).catch(() => false)) {
        await confirmButton.click();
    }

    // Wait for flag to be removed
    await expect(page.locator(`text=${flagName}`)).not.toBeVisible({ timeout: 10000 });
}

/**
 * Delete a rule from the flag detail page.
 * Must be on the flag detail page.
 */
export async function deleteRule(page: Page, ruleIndex: number): Promise<void> {
    // Find the rule card by index
    const ruleCard = page.locator(`text=Rule ${ruleIndex + 1}`).locator('..').locator('..');

    // Click the delete (trash) button
    const deleteButton = ruleCard.locator('button').filter({ has: page.locator('svg') }).last();
    await deleteButton.click();

    // Wait for rule to be removed
    await expect(page.locator(`text=Rule ${ruleIndex + 1}`)).not.toBeVisible({ timeout: 10000 });
}
