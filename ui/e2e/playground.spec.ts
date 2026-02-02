import { test, expect } from '@playwright/test';
import {
    setupUserWithProject,
    navigateToPlayground,
    navigateToFlags,
    navigateToSegments,
    createFlag,
    createEnvironment,
    selectGlobalEnvironment,
} from './helpers';

test.describe('Evaluation Playground', () => {
    test('should navigate to playground and show empty states', async ({ page }) => {
        await setupUserWithProject(page);
        await navigateToPlayground(page);

        await expect(page.locator('h1')).toContainText('Evaluation Playground');
        // Redesigned empty state text
        await expect(page.locator('text=No flags found matching your filter.')).toBeVisible();
    });

    test('should evaluate a flag in the playground', async ({ page }) => {
        await setupUserWithProject(page);

        await createEnvironment(page, 'QA', 'qa');

        await navigateToFlags(page);
        await createFlag(page, 'Test Flag', 'test-flag');

        await navigateToPlayground(page);

        // Project and environment are now selected globally in the header
        // The project should be auto-selected since it's the only one
        // Select QA environment from header dropdown
        await selectGlobalEnvironment(page, 'QA');

        // Wait for flag to appear
        await expect(page.getByText('Test Flag')).toBeVisible({ timeout: 15000 });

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

        // Verify URL contains flag param (project/env are now global so no longer in URL)
        await expect(page).toHaveURL(/\/playground\?flag=.*/);

        // Verify Playground loaded with correct context
        await expect(page.locator('h1')).toContainText('Evaluation Playground');

        // Use the testing target logic which should auto-open based on URL
        await expect(page.locator('h3')).toContainText('Test Targeting: Detail Test Flag', { timeout: 15000 });
    });

    test('should switch between flags and segments tabs', async ({ page }) => {
        await setupUserWithProject(page);
        await navigateToPlayground(page);

        await page.getByRole('button', { name: 'Segments' }).click();
        await expect(page.locator('text=No segments found matching your filter.')).toBeVisible();

        await page.getByRole('button', { name: 'Feature Flags' }).click();
        await expect(page.locator('text=No flags found matching your filter.')).toBeVisible();
    });
});
