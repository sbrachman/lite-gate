import { test, expect } from '@playwright/test';
import {
    registerNewUser,
    navigateToWebhooks
} from './helpers';

test.describe('Webhooks - Navigation', () => {
    test('should navigate to webhooks page', async ({ page }) => {
        await registerNewUser(page);
        await navigateToWebhooks(page);
        await expect(page).toHaveURL('/webhooks');
        await expect(page.locator('h1')).toContainText('Webhooks');
    });

    test('should display configured webhooks section', async ({ page }) => {
        await registerNewUser(page);
        await navigateToWebhooks(page);
        await expect(page.locator('h2:has-text("Configured Webhooks")')).toBeVisible({ timeout: 10000 });
    });

    test('should display recent deliveries section', async ({ page }) => {
        await registerNewUser(page);
        await navigateToWebhooks(page);
        await expect(page.locator('h2:has-text("Recent Deliveries")')).toBeVisible({ timeout: 10000 });
    });

    test('should display add webhook button', async ({ page }) => {
        await registerNewUser(page);
        await navigateToWebhooks(page);
        await expect(page.getByRole('button', { name: /add webhook/i })).toBeVisible({ timeout: 10000 });
    });

    test('should show empty state messages', async ({ page }) => {
        await registerNewUser(page);
        await navigateToWebhooks(page);
        await expect(page.locator('text=No webhooks configured')).toBeVisible({ timeout: 10000 });
        await expect(page.locator('text=Select a webhook to view delivery history')).toBeVisible({ timeout: 10000 });
    });
});
