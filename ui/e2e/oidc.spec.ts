import { test, expect } from '@playwright/test';

test.describe('OIDC Authentication', () => {
    test('should display SSO button on login page', async ({ page }) => {
        await page.goto('/login');

        // Redesigned login page uses "Sign in with SSO" text
        const ssoButton = page.getByText('Sign in with SSO');
        await expect(ssoButton).toBeVisible();
        await expect(ssoButton).toHaveAttribute('href', '/auth/oidc/login');
    });

    test('should handle successful login via token in URL', async ({ page }) => {
        // Mock user response
        await page.route('/auth/me', async route => {
            const headers = route.request().headers();
            if (headers['authorization'] === 'Bearer mock-jwt-token') {
                await route.fulfill({
                    status: 200,
                    contentType: 'application/json',
                    body: JSON.stringify({
                        id: 'user-123',
                        email: 'test@example.com',
                        name: 'Test SSO User',
                        avatarUrl: 'https://example.com/avatar.png',
                        createdAt: new Date().toISOString()
                    })
                });
            } else {
                await route.fulfill({ status: 401 });
            }
        });

        // Mock projects list to avoid errors on dashboard load
        await page.route('/api/v1/projects', async route => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify([])
            });
        });

        // Mock flags list to avoid errors
        await page.route('/api/v1/projects/*/flags', async route => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify([])
            });
        });

        // Visit with token
        await page.goto('/?token=mock-jwt-token');

        // Should redirect to dashboard and show user name
        // We check for some dashboard element i.e. "Projects" header or Layout
        // Wait for network idle to ensure auth check completes
        await page.waitForLoadState('networkidle');

        // Check if "Projects" is visible (part of Dashboard)
        await expect(page.getByText('Projects', { exact: true })).toBeVisible();
    });
});
