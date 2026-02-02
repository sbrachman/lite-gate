import { test, expect } from '@playwright/test';
import {
    registerNewUser,
    createProject,
    createFlag,
    navigateToFlags,
    navigateToPlayground,
    navigateToSettings,
    selectGlobalEnvironment,
} from '../helpers';

test.describe('Scenario 1: Feature Launch Lifecycle', () => {
    test('should manage full feature lifecycle from staging to production', async ({ page, request }) => {
        page.on('console', msg => console.log(`BROWSER LOG: ${msg.text()}`));
        // 1. Setup
        await test.step('Setup: Register and create project', async () => {
            const email = await registerNewUser(page);
            await navigateToSettings(page);
            await createProject(page, 'EcommercePlatform');
            return { email };
        });

        // 2. Environment Setup
        await test.step('Setup: Verify default environments', async () => {
            await navigateToSettings(page);

            // Wait for Settings page to load
            await page.waitForLoadState('networkidle');

            // Explicitly Select Project to ensure details load (project appears in sidebar)
            // Use a more specific selector to avoid matching multiple elements
            const projectButton = page.getByRole('button', { name: /EcommercePlatform/i }).first();
            await projectButton.click({ force: true });

            // Wait for project details to load
            await page.waitForTimeout(1000);

            // Wait for environments section to load
            await expect(page.getByText('Environments').first()).toBeVisible({ timeout: 10000 });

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

            // Select Staging Environment (use the tab button with exact text match)
            await page.getByText('Staging', { exact: true }).click();

            // Enable Flag
            const toggle = page.getByRole('switch').first();
            if (!(await toggle.isChecked())) {
                await toggle.click();
                await expect(page.locator('text=Flag enabled')).toBeVisible({ timeout: 10000 });
            }

            // Add Rule
            await page.getByRole('button', { name: 'Add Rule' }).click();

            // Switch to Advanced Mode
            await page.getByRole('button', { name: 'Advanced' }).click();

            // Fill CEL Expression using name attribute
            await page.locator('textarea[name="condition"]').fill('user.email contains "@internal.com"');

            // Name the rule
            await page.getByPlaceholder('e.g., Premium US Users').fill('Internal Users');

            // Select 'On' variation using Toggle (role="switch")
            // Use .last() to target the serve value toggle in the modal
            await page.locator('[role="switch"]').last().click();

            // Save Rule
            await page.getByRole('button', { name: 'Create Rule' }).click();

            await expect(page.locator('text=Rule created')).toBeVisible();
        });

        // 5. Configure Production (Disable)
        await test.step('Configure Production: Ensure disabled', async () => {
            await page.getByText('Production', { exact: true }).click();
            const toggle = page.getByRole('switch').first();
            await expect(toggle).not.toBeChecked({ timeout: 10000 });
        });

        // 6. Verification via Playground
        await test.step('Verify via Playground', async () => {
            await navigateToPlayground(page);

            // Project and environment are now selected globally in the header
            // Select Staging environment from header dropdown
            await selectGlobalEnvironment(page, 'Staging');

            // Wait for the flag to appear in the playground
            await expect(page.getByText('New Checkout Flow')).toBeVisible({ timeout: 15000 });
            await page.locator(`text=New Checkout Flow`).first().click();

            // Fill context using name attribute
            await page.locator('textarea[name="context"]').fill(JSON.stringify({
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

            // Test Staging: No Match
            await page.locator('textarea[name="context"]').fill(JSON.stringify({
                entities: {
                    user: {
                        key: "user-123",
                        attributes: { email: "user@gmail.com" }
                    }
                }
            }, null, 2));
            await page.getByRole('button', { name: 'Run Evaluation' }).click();

            // Expect FALSE
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('false', { timeout: 10000 });
        });

        // 7. Verify via SDK API
        await test.step('Verify via SDK API', async () => {
            await page.goto('/settings');

            // Ensure no dropdowns/menus are open from previous steps
            await page.keyboard.press('Escape');
            await page.waitForTimeout(500);

            await page.getByRole('button', { name: 'EcommercePlatform' }).first().click();
            await page.waitForTimeout(1000);



            const rotateEnvKey = async (envName: string) => {
                // Find the environment row by locating the paragraph containing the env name
                const envNameParagraph = page.locator(`p:text-is("${envName}")`).first();
                const row = envNameParagraph.locator('xpath=ancestor::div[contains(@class, "group")]').first();
                await row.scrollIntoViewIfNeeded();

                // Click rotate button
                const rotateButton = row.getByTitle('Rotate Key');
                await expect(rotateButton).toBeVisible({ timeout: 5000 });

                // Mock window.confirm to return true (bypass native dialog)
                await page.evaluate(() => {
                    window.confirm = () => true;
                });

                // Use dispatchEvent to trigger React's onClick handler directly
                await rotateButton.dispatchEvent('click');

                await expect(page.locator('text=SDK key rotated successfully')).toBeVisible({ timeout: 15000 });

                // Wait for DOM to update after rotation
                await page.waitForTimeout(500);

                // Re-query for the fresh SDK key value after rotation
                const freshRow = page.locator(`p:text-is("${envName}")`).first().locator('xpath=ancestor::div[contains(@class, "group")]').first();
                const newKey = await freshRow.locator('code').innerText();
                return newKey;
            };

            const stagingKey = await rotateEnvKey('Staging');
            const prodKey = await rotateEnvKey('Production');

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
