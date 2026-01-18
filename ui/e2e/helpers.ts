import { Page } from '@playwright/test';
import { expect } from '@playwright/test';

/**
 * Register a new user and wait for dashboard.
 * Returns the email of the registered user.
 */
export async function registerNewUser(page: Page): Promise<string> {
    const timestamp = Date.now();
    const email = `testuser_${timestamp}@example.com`;
    const password = 'password123';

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
    await page.locator('nav a[href="/flags"]').click();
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
 * Create a new feature flag from the Flags page.
 * Must be on Flags page and have a project before calling.
 */
export async function createFlag(page: Page, flagName: string, flagKey: string): Promise<void> {
    // Wait for project selector to be populated (indicating data is loaded)
    await expect(page.locator('select')).toBeVisible({ timeout: 5000 });

    const newFlagBtn = page.getByRole('button', { name: /new flag/i }).first();
    await expect(newFlagBtn).toBeVisible({ timeout: 5000 });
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
    const manageEnvsBtn = page.getByRole('button', { name: /manage envs/i }).first();
    await expect(manageEnvsBtn).toBeVisible({ timeout: 10000 });
    await manageEnvsBtn.click();

    await expect(page.locator('h3:has-text("Manage Environments")')).toBeVisible({ timeout: 10000 });

    await page.getByLabel('Environment Name').fill(envName);
    await page.getByLabel('Environment Key').fill(envKey);

    await page.getByRole('button', { name: 'Create Environment' }).click();

    // Wait for success toast
    await expect(page.locator('text=Environment created successfully')).toBeVisible({ timeout: 10000 });

    // Wait for modal to hide
    await expect(page.locator('h3:has-text("Manage Environments")')).not.toBeVisible({ timeout: 10000 });

    // Verify it appeared in the list
    await expect(page.locator('text=' + envName).first()).toBeVisible({ timeout: 10000 });
}
