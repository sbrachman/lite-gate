import { test, expect, Page } from '@playwright/test';
import {
    registerNewUser,
    navigateToSettings
} from './helpers';

// Helper to register a user with specific credentials
async function registerUser(page: Page, name: string, email: string, password: string): Promise<void> {
    await page.goto('/');
    await page.evaluate(() => localStorage.clear());
    await page.reload();
    await expect(page.locator('#email')).toBeVisible({ timeout: 10000 });

    await page.locator('button[type="button"]').filter({ hasText: 'Register' }).click();
    await expect(page.locator('#name')).toBeVisible();
    await page.locator('#name').fill(name);
    await page.locator('#email').fill(email);
    await page.locator('#password').fill(password);
    await page.locator('button[type="submit"]').click();

    await expect(page.locator('h1')).toContainText('Dashboard', { timeout: 15000 });
}

test.describe('Data Isolation (UI)', () => {
    test('should show different users have separate sessions', async ({ page }) => {
        const timestamp = Date.now();
        const user1Email = `user1_${timestamp}@example.com`;
        const user2Email = `user2_${timestamp}@example.com`;
        const password = 'Password123!';

        // 1. Register User 1
        await registerUser(page, 'User One', user1Email, password);

        // Verify user 1 is logged in
        await expect(page.locator(`text=${user1Email}`)).toBeVisible({ timeout: 10000 });

        // 3. Logout User 1
        await page.evaluate(() => localStorage.clear());
        await page.goto('/');
        await expect(page.locator('#email')).toBeVisible({ timeout: 10000 });

        // 4. Register User 2
        await registerUser(page, 'User Two', user2Email, password);

        // 5. Verify User 2 is logged in (different from User 1)
        await expect(page.locator(`text=${user2Email}`)).toBeVisible({ timeout: 10000 });
        await expect(page.locator(`text=${user1Email}`)).not.toBeVisible();
    });
});
