import { test, expect } from '@playwright/test';
import {
    registerNewUser,
    createProject,
    createEnvironment,
    createFlag,
    navigateToFlags,
    navigateToPlayground,
    navigateToSettings
} from '../helpers';

test.describe('Scenario 1: Feature Launch Lifecycle', () => {
    test('should manage full feature lifecycle from staging to production', async ({ page, request }) => {
        page.on('console', msg => console.log(`BROWSER LOG: ${msg.text()}`));
        // 1. Setup
        const { email } = await test.step('Setup: Register and create project', async () => {
            const email = await registerNewUser(page);
            await navigateToSettings(page);
            await createProject(page, 'EcommercePlatform');
            return { email };
        });

        // 2. Environment Setup
        await test.step('Setup: Verify default environments', async () => {
            await navigateToSettings(page);

            // Explicitly Select Project to ensure details load
            await page.getByRole('button', { name: 'EcommercePlatform' }).first().click();

            // Verify project is selected
            await expect(page.getByText('EcommercePlatform Details')).toBeVisible();

            // Default environments should already exist: Development, Staging, Production
            await expect(page.locator('text=Staging')).toBeVisible();
            await expect(page.locator('text=Production')).toBeVisible();
        });

        // 3. Flag Creation
        const flagKey = 'new-checkout-flow';
        await test.step('Create Feature Flag', async () => {
            await navigateToFlags(page);
            await createFlag(page, 'New Checkout Flow', flagKey);
        });

        // 4. Configure Staging (Enable + Rule)
        await test.step('Configure Staging: Enable and add rule', async () => {
            // Navigate to flag details
            await page.getByRole('link', { name: 'New Checkout Flow' }).click();
            await expect(page.locator('h1')).toContainText('New Checkout Flow');

            // Select Staging Environment
            await page.getByRole('button', { name: 'Staging' }).click();

            // Enable Flag
            // Check current state first to toggle correctly
            const toggle = page.getByRole('switch', { name: /status/i });
            if (!(await toggle.isChecked())) {
                await toggle.click();
                await expect(page.locator('text=Flag enabled')).toBeVisible();
            }

            // Add Rule
            await page.getByRole('button', { name: 'Add Rule' }).click();

            // Switch to Advanced Mode for simpler E2E input
            await page.getByRole('button', { name: 'Advanced' }).click();

            // Fill CEL Expression
            await page.locator('textarea').first().fill('email.contains("@internal.com")');

            // Name the rule
            await page.getByPlaceholder('e.g., Premium US Users').fill('Internal Users');

            // Save Rule
            await page.getByRole('button', { name: 'Create' }).click();

            await expect(page.locator('text=Rule created')).toBeVisible();
        });

        // 5. Configure Production (Disable)
        await test.step('Configure Production: Ensure disabled', async () => {
            await page.getByRole('button', { name: 'Production' }).click();
            const toggle = page.getByRole('switch', { name: /status/i });
            if (await toggle.isChecked()) {
                await toggle.click();
                await expect(page.locator('text=Flag disabled')).toBeVisible();
            }
        });

        // 6. Verification via Playground
        await test.step('Verify via Playground', async () => {
            await navigateToPlayground(page);

            // Select Project
            await page.selectOption('select >> nth=0', { label: 'E-Commerce Platform' });

            // Wait for envs to load
            await expect(page.locator('select >> nth=1')).toBeVisible();

            // Test Staging: Match
            await page.selectOption('select >> nth=1', { label: 'Staging' });
            await page.locator(`text=New Checkout Flow`).first().click();

            // Fill context
            await page.locator('textarea').first().fill(JSON.stringify({
                email: "dev@internal.com"
            }, null, 2));

            await page.getByRole('button', { name: 'Run Evaluation' }).click();

            // Expect TRUE
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('true');

            // Test Staging: No Match (change email)
            await page.locator('textarea').first().fill(JSON.stringify({
                email: "user@gmail.com"
            }, null, 2));
            await page.getByRole('button', { name: 'Run Evaluation' }).click();

            // Expect FALSE (Default variation)
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('false');

            // Test Production
            await page.selectOption('select >> nth=1', { label: 'Production' });
            await page.locator(`text=New Checkout Flow`).first().click();

            // Re-enter context if it clears on env switch
            await page.locator('textarea').first().fill(JSON.stringify({
                email: "dev@internal.com"
            }, null, 2));

            await page.getByRole('button', { name: 'Run Evaluation' }).click();
            // Should be false because disabled
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('false');
        });

        // 7. Verify via SDK API
        await test.step('Verify via SDK API', async () => {
            await navigateToSettings(page);

            // Extract keys using Card Group strategy
            // Staging
            const stagingKey = await page.locator('div').filter({ hasText: /^Staging$/ }).first()
                .locator('xpath=ancestor::div[contains(@class, "rounded-xl")][1]')
                .locator('code').innerText();

            const prodKey = await page.locator('div').filter({ hasText: /^Production$/ }).first()
                .locator('xpath=ancestor::div[contains(@class, "rounded-xl")][1]')
                .locator('code').innerText();

            console.log(`Staging Key: ${stagingKey}, Prod Key: ${prodKey}`);

            const stagingResponse = await request.post('http://localhost:8080/sdk/v1/evaluate', {
                headers: { 'X-SDK-Key': stagingKey },
                data: {
                    flagKey: flagKey,
                    entityId: 'user123',
                    context: { email: 'dev@internal.com' }
                }
            });
            expect(stagingResponse.ok()).toBeTruthy();
            const stagingJson = await stagingResponse.json();
            expect(stagingJson.value).toBe(true);

            const prodResponse = await request.post('http://localhost:8080/sdk/v1/evaluate', {
                headers: { 'X-SDK-Key': prodKey },
                data: {
                    flagKey: flagKey,
                    entityId: 'user123',
                    context: { email: 'dev@internal.com' }
                }
            });
            expect(prodResponse.ok()).toBeTruthy();
            const prodJson = await prodResponse.json();
            expect(prodJson.value).toBe(false);
        });
    });
});
