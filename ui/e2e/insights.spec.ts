import { test, expect } from '@playwright/test';
import { setupUserWithProject } from './helpers';

test.describe('Insights Dashboard', () => {
    test.beforeEach(async ({ page }) => {
        await setupUserWithProject(page);
    });

    test('should navigate to insights page', async ({ page }) => {
        // Find and click Insights in navigation
        await page.getByRole('link', { name: /insights/i }).click();

        // Verify URL
        await expect(page).toHaveURL('/insights');

        // Verify Header
        await expect(page.locator('h1')).toContainText('Insights & Analytics');

        // Verify mock stats exist
        await expect(page.locator('text=Total Evaluations')).toBeVisible();
        await expect(page.locator('text=Avg. Latency')).toBeVisible();
    });

    test('should display mock charts', async ({ page }) => {
        await page.goto('/insights');

        // Verify chart elements
        await expect(page.locator('text=Request Volume (24h)')).toBeVisible();
        await expect(page.locator('text=Top Active Flags')).toBeVisible();
    });
});
