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
            await expect(page.getByRole('heading', { name: 'EcommercePlatform Details' })).toBeVisible({ timeout: 10000 });

            // Wait for environments section to load
            await expect(page.getByRole('heading', { name: 'Environments' })).toBeVisible({ timeout: 10000 });

            // Default environments should already exist: Development, Staging, Production
            await expect(page.getByText('Staging', { exact: true })).toBeVisible({ timeout: 10000 });
            await expect(page.getByText('Production', { exact: true })).toBeVisible({ timeout: 10000 });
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
            const toggle = page.getByRole('switch').first();
            if (!(await toggle.isChecked())) {
                await toggle.click();
                await expect(page.locator('text=Flag enabled')).toBeVisible({ timeout: 10000 });
            }

            // Add Rule
            await page.getByRole('button', { name: 'Add Rule' }).click();

            // Switch to Advanced Mode for simpler E2E input
            await page.getByRole('button', { name: 'Advanced' }).click();

            // Fill CEL Expression
            await page.locator('textarea').first().fill('user.email contains "@internal.com"');

            // Name the rule
            await page.getByPlaceholder('e.g., Premium US Users').fill('Internal Users');

            // Select 'On' variation using ServeValue checkbox
            await page.locator('#serveValue').check();

            // Save Rule
            await page.getByRole('button', { name: 'Create' }).click();

            await expect(page.locator('text=Rule created')).toBeVisible();
        });

        // 5. Configure Production (Disable)
        await test.step('Configure Production: Ensure disabled', async () => {
            await page.getByRole('button', { name: 'Production' }).click();
            await expect(page.getByRole('button', { name: 'Production' })).toHaveAttribute('data-active', 'true', { timeout: 5000 }).catch(() => { });
            const toggle = page.getByRole('switch').first();
            // Flag should already be disabled in production by default
            await expect(toggle).not.toBeChecked({ timeout: 10000 });
        });

        // 6. Verification via Playground
        await test.step('Verify via Playground', async () => {
            await navigateToPlayground(page);

            // Select Project (label should match what was created: 'EcommercePlatform')
            await page.selectOption('select >> nth=0', { label: 'EcommercePlatform' });

            // Wait for envs to load
            await expect(page.locator('select >> nth=1')).toBeVisible({ timeout: 10000 });

            // Test Staging: Match
            await page.selectOption('select >> nth=1', { label: 'Staging' });
            await page.locator(`text=New Checkout Flow`).first().click();

            // Fill context (use correct EvaluationContext structure)
            await page.locator('textarea').first().fill(JSON.stringify({
                entities: {
                    user: {
                        key: "user-123",
                        attributes: { email: "dev@internal.com" }
                    }
                }
            }, null, 2));

            await page.getByRole('button', { name: 'Run Evaluation' }).click();

            // Expect TRUE
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('true', { timeout: 10000 });

            // Test Staging: No Match (change email)
            await page.locator('textarea').first().fill(JSON.stringify({
                entities: {
                    user: {
                        key: "user-123",
                        attributes: { email: "user@gmail.com" }
                    }
                }
            }, null, 2));
            await page.getByRole('button', { name: 'Run Evaluation' }).click();

            // Expect FALSE and reason 'default' since email doesn't match and default is now Off
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('false', { timeout: 10000 });
            await expect(page.locator('text=Reason:').locator('xpath=..')).toContainText('default', { timeout: 10000 });

            // Navigate directly to Settings (modal doesn't block navigation)
        });

        // 7. Verify via SDK API
        await test.step('Verify via SDK API', async () => {
            // Force navigation to Settings (bypassing modal overlay)
            await page.goto('/settings');
            await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible({ timeout: 10000 });
            // Select the project to ensure environments are visible
            await page.getByRole('button', { name: 'EcommercePlatform' }).first().click();
            await expect(page.getByRole('heading', { name: 'EcommercePlatform Details' })).toBeVisible({ timeout: 10000 });

            // Extract keys by finding code elements that contain the SDK key prefix
            const stagingKey = await page.locator('code:text-matches("^sdk_staging_")').first().innerText();
            const prodKey = await page.locator('code:text-matches("^sdk_production_")').first().innerText();

            console.log(`Staging Key: ${stagingKey}, Prod Key: ${prodKey}`);

            const stagingResponse = await request.post('http://localhost:8080/sdk/v1/evaluate', {
                headers: { 'X-SDK-Key': stagingKey },
                data: {
                    flagKey: flagKey,
                    context: {
                        entities: {
                            user: {
                                key: 'user-123',
                                attributes: { email: 'dev@internal.com' }
                            }
                        }
                    }
                }
            });
            expect(stagingResponse.ok()).toBeTruthy();
            const stagingJson = await stagingResponse.json();
            expect(stagingJson.value).toBe(true);

            const prodResponse = await request.post('http://localhost:8080/sdk/v1/evaluate', {
                headers: { 'X-SDK-Key': prodKey },
                data: {
                    flagKey: flagKey,
                    context: {
                        entities: {
                            user: {
                                key: 'user123',
                                attributes: { email: 'dev@internal.com' }
                            }
                        }
                    }
                }
            });
            expect(prodResponse.ok()).toBeTruthy();
            const prodJson = await prodResponse.json();
            expect(prodJson.value).toBe(false);
        });
    });
});
