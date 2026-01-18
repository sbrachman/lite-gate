import { test, expect } from '@playwright/test';
import {
    setupUserWithProject,
    navigateToPlayground,
    navigateToFlags,
    navigateToSegments,
    createFlag,
    createEnvironment,
} from './helpers';

test.describe('Evaluation Playground', () => {
    test('should navigate to playground and show empty states', async ({ page }) => {
        await setupUserWithProject(page);
        await navigateToPlayground(page);

        await expect(page.locator('h1')).toContainText('Evaluation Playground');
        await expect(page.locator('text=No flags found')).toBeVisible();
    });

    test('should evaluate a flag in the playground', async ({ page }) => {
        const { projectName } = await setupUserWithProject(page);

        await createEnvironment(page, 'QA', 'qa');

        await navigateToFlags(page);
        await createFlag(page, 'Test Flag', 'test-flag');

        await navigateToPlayground(page);

        // Wait for options to load
        await expect(page.locator('select >> nth=0')).toContainText(projectName, { timeout: 10000 });
        await page.selectOption('select >> nth=0', { label: projectName });

        await expect(page.locator('select >> nth=1')).toContainText('QA', { timeout: 10000 });
        await page.selectOption('select >> nth=1', { label: 'QA' });

        // Click flag card
        await page.locator('text=Test Flag').first().click();

        // Verify modal
        await expect(page.locator('h3')).toContainText('Test Targeting: Test Flag');

        // Run evaluation
        await page.getByRole('button', { name: 'Run Evaluation' }).click();

        // Verify result
        await expect(page.locator('text=Evaluation Result')).toBeVisible();
        await expect(page.locator('text=Value:')).toBeVisible();
    });

    test('should integrate evaluation from flag details', async ({ page }) => {
        await setupUserWithProject(page);
        await createEnvironment(page, 'QA', 'qa');

        await navigateToFlags(page);
        await createFlag(page, 'Detail Test Flag', 'detail-test-flag');

        // Go to details
        await page.getByRole('listitem')
            .filter({ hasText: 'Detail Test Flag' })
            .getByRole('link', { name: 'Manage' })
            .click();

        await expect(page.locator('h1')).toContainText('Detail Test Flag');

        // Open in Playground
        await page.getByRole('link', { name: /open in playground/i }).click();

        // Verify URL contains correct params (IDs will be UUIDs)
        await expect(page).toHaveURL(/\/playground\?project=.*&env=.*&flag=.*/);

        // Verify Playground loaded with correct context
        await expect(page.locator('h1')).toContainText('Evaluation Playground');

        // Use the testing target logic which should auto-open based on URL
        await expect(page.locator('h3')).toContainText('Test Targeting: Detail Test Flag');
    });

    test('should switch between flags and segments tabs', async ({ page }) => {
        await setupUserWithProject(page);
        await navigateToPlayground(page);

        await page.getByRole('button', { name: 'Segments' }).click();
        await expect(page.locator('text=No segments found')).toBeVisible();

        await page.getByRole('button', { name: 'Feature Flags' }).click();
        await expect(page.locator('text=No flags found')).toBeVisible();
    });
});
