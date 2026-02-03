import { test, expect } from '@playwright/test';
import { setupUserWithProject, navigateToSegments, navigateToFlags, navigateToPlayground, createFlag } from '../helpers';

test.describe('Scenario 2: Advanced Segmentation Strategy', () => {
    test('should manage segments and verify flag integration', async ({ page, request }) => {
        // 1. Setup
        const { projectName } = await setupUserWithProject(page);

        // 2. Segment Creation
        await test.step('Create Advanced Segment', async () => {
            await navigateToSegments(page);
            // Wait for page to be ready (New Segment button indicates data is loaded)
            const createBtn = page.getByRole('button', { name: /New Segment/ }).first();
            await expect(createBtn).toBeVisible({ timeout: 15000 });
            await createBtn.click({ force: true });

            await expect(page.getByLabel('Name')).toBeVisible({ timeout: 10000 });
            await page.waitForTimeout(1000);

            await page.getByLabel('Name').fill('Beta Testers');
            await page.locator('input').nth(1).fill('beta-testers');

            // Default logic is Match ALL, change to ANY (OR)
            await page.locator('select').filter({ hasText: 'ALL of the following' }).selectOption('OR');

            // Condition Row 1 (dark theme uses bg-dark-bg-secondary)
            const rows = page.locator('div.flex.items-center.gap-2.bg-dark-bg-secondary');
            await rows.first().locator('select').first().selectOption({ label: 'User Email' });
            await rows.first().locator('select').last().selectOption({ label: 'ends with' });
            await rows.first().locator('input').fill('@beta.com');
            await page.keyboard.press('Tab');
            await page.waitForTimeout(500);

            // Add Condition 2 using data-testid
            await page.getByTestId('add-condition-button').first().click({ force: true });
            await page.waitForTimeout(1500);

            // Condition Row 2
            await expect(rows).toHaveCount(2, { timeout: 15000 });
            const row2 = rows.nth(1);
            await row2.locator('select').first().selectOption({ label: 'Custom Attribute...' });
            await page.getByPlaceholder('attribute.path').fill('user.subscription_tier');
            await row2.locator('select').last().selectOption({ label: 'equals' });
            await row2.getByPlaceholder('value').fill('platinum');
            await page.waitForTimeout(500);

            await page.getByRole('button', { name: /Create Segment|Save Changes/ }).last().click({ force: true });
            await expect(page.getByText(/successfully/i)).toBeVisible({ timeout: 15000 });
            await expect(page.getByText('Beta Testers')).toBeVisible();
        });

        // 3. Flag Integration
        const flagKey = 'beta-dashboard';
        await test.step('Create Flag and Link to Segment', async () => {
            await navigateToFlags(page);
            await createFlag(page, 'Beta Dashboard', flagKey);

            // Click the flag to go to details
            await page.getByText('Beta Dashboard').click();

            // Enable in Development
            await page.getByRole('switch').click({ force: true });
            await expect(page.getByText('Flag enabled')).toBeVisible();

            // Add Targeting Rule
            await page.getByRole('button', { name: 'Add Rule' }).click({ force: true });

            // Link to Segment
            // We want to use the default empty condition row, so we don't click 'Add condition'
            // Use specific name selector instead of fragile class selector
            const attributeSelect = page.locator('select[name="attribute"]').last();
            await expect(attributeSelect).toBeVisible();
            await attributeSelect.selectOption('segment');

            // The value select is the last select in the row (after operator)
            // But since the operator select is in the middle, and value is last...
            // Let's refine based on the row structure or just find the value select which appears after attribute selection

            // Re-query for the row context to find the corresponding value select
            const conditionRow = attributeSelect.locator('xpath=..');
            await conditionRow.locator('select').last().selectOption({ label: 'Beta Testers' });

            // Select 'On' variation using Toggle (role="switch")
            // Use .last() to target the serve value toggle in the modal
            await page.locator('[role="switch"]').last().click();

            // Debug: Check condition rows and generated CEL (dark theme)
            const rowCount = await page.locator('.flex.items-center.gap-2.bg-dark-bg-secondary').count();
            console.log(`Condition rows: ${rowCount}`);

            // The generated CEL should be empty (or at least not contain user.country)
            // But if segment-only, the code block might be hidden due to condition=""
            const codeBlock = page.locator('code').first();
            if (await codeBlock.isVisible()) {
                const cel = await codeBlock.textContent();
                console.log(`Generated CEL: ${cel}`);
                if (cel?.includes('user.country')) {
                    throw new Error('CEL contains user.country! Selection failed.');
                }
            } else {
                console.log('Generated CEL is empty/hidden (Correct for segment-only)');
            }

            await page.getByRole('button', { name: 'Create' }).click({ force: true });
            await expect(page.getByText('Rule created')).toBeVisible();
        });

        // 4. Validation (Playground)
        await test.step('Verify via Playground', async () => {
            await navigateToPlayground(page);

            // Project and environment are now selected globally in the header
            // The project was already created and should be auto-selected
            // Wait for the page to load flags
            await expect(page.getByText('Beta Dashboard')).toBeVisible({ timeout: 15000 });
            await page.getByText('Beta Dashboard').click({ force: true });

            // Case 1: Matching email (alice@beta.com)
            await page.locator('textarea').first().fill(JSON.stringify({
                entities: {
                    user: {
                        key: "u1",
                        attributes: { email: "alice@beta.com", tier: "free" }
                    }
                }
            }, null, 2));
            await page.getByRole('button', { name: 'Run Evaluation' }).click({ force: true });
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('true', { timeout: 15000 });

            // Case 2: Matching tier (platinum)
            await page.locator('textarea').first().fill(JSON.stringify({
                entities: {
                    user: {
                        key: "u2",
                        attributes: { subscription_tier: "platinum" }
                    }
                }
            }, null, 2));
            await page.getByRole('button', { name: 'Run Evaluation' }).click({ force: true });
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('true', { timeout: 15000 });

            // Case 3: No match
            await page.locator('textarea').first().fill(JSON.stringify({
                entities: {
                    user: {
                        key: "u3",
                        attributes: { email: "bob@gmail.com", subscription_tier: "free" }
                    }
                }
            }, null, 2));
            await page.getByRole('button', { name: 'Run Evaluation' }).click({ force: true });
            await expect(page.locator('text=Value:').locator('xpath=..')).toContainText('false', { timeout: 15000 });
        });

    });
});
