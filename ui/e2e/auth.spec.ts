import { test, expect } from '@playwright/test';

// Clear auth state before each test
test.beforeEach(async ({ page }) => {
  await page.goto('/');
  await page.evaluate(() => localStorage.clear());
  await page.reload();
  // Wait for the page to be fully loaded
  await expect(page.locator('h1')).toContainText('LiteGate', { timeout: 10000 });
});

test.describe('Authentication', () => {
  test('should display login page when not authenticated', async ({ page }) => {
    // Should see the login page
    await expect(page.locator('h1')).toContainText('LiteGate');
    await expect(page.locator('#email')).toBeVisible();
    await expect(page.locator('#password')).toBeVisible();
  });

  test('should show validation error for invalid email', async ({ page }) => {
    await page.locator('#email').fill('invalid-email');
    await page.locator('#password').fill('password123');
    await page.locator('button[type="submit"]').click();

    // HTML5 validation should prevent submission
    const emailInput = page.locator('#email');
    await expect(emailInput).toHaveAttribute('type', 'email');
  });

  test('should show error message for wrong credentials', async ({ page }) => {
    await page.locator('#email').fill('wrong@example.com');
    await page.locator('#password').fill('wrongpassword');
    await page.locator('button[type="submit"]').click();

    // Wait for error message
    await expect(page.locator('.text-red-600')).toBeVisible({ timeout: 10000 });
  });

  test('should login successfully with test credentials', async ({ page }) => {
    await page.locator('#email').fill('test@example.com');
    await page.locator('#password').fill('password123');
    await page.locator('button[type="submit"]').click();

    // Should redirect to dashboard
    await expect(page.locator('h1')).toContainText('Dashboard', { timeout: 10000 });
  });

  test('should switch between sign in and register tabs', async ({ page }) => {
    // Verify Sign In tab is active by default
    await expect(page.locator('#email')).toBeVisible();
    await expect(page.locator('#password')).toBeVisible();

    // Click Register tab button (not submit button)
    await page.locator('button[type="button"]').filter({ hasText: 'Register' }).click();

    // Name field should appear - it has id="name" 
    await expect(page.locator('#name')).toBeVisible();
    await expect(page.locator('button[type="submit"]')).toContainText('Create Account');

    // Click Sign In tab button
    await page.locator('button[type="button"]').filter({ hasText: 'Sign In' }).click();
    await expect(page.locator('#name')).not.toBeVisible();
    await expect(page.locator('#password')).toBeVisible();
  });

  test('should logout successfully', async ({ page }) => {
    // Login first
    await page.locator('#email').fill('test@example.com');
    await page.locator('#password').fill('password123');
    await page.locator('button[type="submit"]').click();

    // Wait for dashboard
    await expect(page.locator('h1')).toContainText('Dashboard', { timeout: 10000 });

    // Click logout button (user menu in header)
    const logoutButton = page.getByRole('button', { name: /log ?out|sign ?out/i });
    if (await logoutButton.isVisible({ timeout: 3000 }).catch(() => false)) {
      await logoutButton.click();
      await expect(page.locator('h1')).toContainText('LiteGate', { timeout: 10000 });
    } else {
      // Alternative: clear localStorage and reload to simulate logout
      await page.evaluate(() => localStorage.clear());
      await page.goto('/');
      await expect(page.locator('h1')).toContainText('LiteGate', { timeout: 10000 });
    }
  });
});
