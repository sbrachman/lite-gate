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

        // Verify Header (redesigned page uses "Analytics")
        await expect(page.locator('h1')).toContainText('Analytics');

        // Verify stats cards exist
        await expect(page.locator('text=Total Evaluations')).toBeVisible();
        await expect(page.locator('text=Unique Users')).toBeVisible();
        await expect(page.locator('text=Active Flags')).toBeVisible();
    });

    test('should display analytics sections', async ({ page }) => {
        await page.goto('/insights');

        // Verify main sections (redesigned page uses "Top Flags" instead of "Flags by Usage")
        await expect(page.locator('text=Top Flags')).toBeVisible();
        await expect(page.locator('text=Select a Flag')).toBeVisible();

        // Verify period selector buttons exist
        await expect(page.locator('button:has-text("1h")')).toBeVisible();
        await expect(page.locator('button:has-text("24h")')).toBeVisible();
        await expect(page.locator('button:has-text("7d")')).toBeVisible();
    });
});
