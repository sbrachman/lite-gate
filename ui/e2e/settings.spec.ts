import { test, expect } from '@playwright/test';
import {
    registerNewUser,
    navigateToSettings
} from './helpers';

test.describe('Settings - Navigation', () => {
    test('should navigate to settings page', async ({ page }) => {
        await registerNewUser(page);
        await navigateToSettings(page);
        await expect(page).toHaveURL('/settings');
        await expect(page.locator('h1')).toContainText('Settings');
    });

    test('should display projects section', async ({ page }) => {
        await registerNewUser(page);
        await navigateToSettings(page);
        await expect(page.locator('h2:has-text("Projects")')).toBeVisible({ timeout: 10000 });
    });

    test('should display no projects message for new user', async ({ page }) => {
        await registerNewUser(page);
        await navigateToSettings(page);
        await expect(page.locator('text=No projects yet')).toBeVisible({ timeout: 10000 });
    });

    test('should have add project button', async ({ page }) => {
        await registerNewUser(page);
        await navigateToSettings(page);

        const projectsHeader = page.locator('h2:has-text("Projects")');
        const projectsSection = projectsHeader.locator('..');
        const addBtn = projectsSection.locator('button').first();
        await expect(addBtn).toBeVisible({ timeout: 5000 });
    });

    test('should open create project modal', async ({ page }) => {
        await registerNewUser(page);
        await navigateToSettings(page);

        const projectsHeader = page.locator('h2:has-text("Projects")');
        const projectsSection = projectsHeader.locator('..');
        const addBtn = projectsSection.locator('button').first();
        await addBtn.click();

        await expect(page.locator('h3:has-text("Create New Project")')).toBeVisible({ timeout: 10000 });
    });

    test('should have project name and key fields in modal', async ({ page }) => {
        await registerNewUser(page);
        await navigateToSettings(page);

        const projectsHeader = page.locator('h2:has-text("Projects")');
        const projectsSection = projectsHeader.locator('..');
        const addBtn = projectsSection.locator('button').first();
        await addBtn.click();

        await expect(page.locator('h3:has-text("Create New Project")')).toBeVisible({ timeout: 10000 });
        await expect(page.getByLabel('Project Name')).toBeVisible();
        await expect(page.getByLabel('Project Key')).toBeVisible();
    });

    test('should close modal on cancel', async ({ page }) => {
        await registerNewUser(page);
        await navigateToSettings(page);

        const projectsHeader = page.locator('h2:has-text("Projects")');
        const projectsSection = projectsHeader.locator('..');
        const addBtn = projectsSection.locator('button').first();
        await addBtn.click();

        await expect(page.locator('h3:has-text("Create New Project")')).toBeVisible({ timeout: 10000 });

        await page.getByRole('button', { name: 'Cancel' }).click();

        await expect(page.locator('h3:has-text("Create New Project")')).not.toBeVisible({ timeout: 5000 });
    });
});
