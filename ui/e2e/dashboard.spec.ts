import { test, expect } from '@playwright/test';
import {
  registerNewUser,
  navigateToSettings,
  navigateToFlags,
  navigateToSegments,
  createProject,
  createFlag,
} from './helpers';

test.describe('Dashboard', () => {
  test('should display dashboard after login', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');
  });

  test('should display stats cards', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Check that all three stats cards are visible
    const statsGrid = page.locator('[data-testid="stats-grid"]');
    await expect(statsGrid.locator('text=Projects')).toBeVisible({ timeout: 10000 });
    await expect(statsGrid.locator('text=Feature Flags')).toBeVisible({ timeout: 10000 });
    await expect(statsGrid.locator('text=Segments')).toBeVisible({ timeout: 10000 });
  });

  test('should display correct stats counts', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `DashTest_${Date.now()}`;
    await createProject(page, projectName);

    // Go to flags and create one
    await navigateToFlags(page);
    await createFlag(page, 'Dashboard Test Flag', `dash-flag-${Date.now()}`);

    // Navigate back to dashboard
    await page.goto('/');
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Wait for data to load
    await page.waitForTimeout(1000);

    // Should show at least 1 project and 1 flag
    const statsGrid = page.locator('[data-testid="stats-grid"]');
    const projectsCard = statsGrid.locator('text=Projects').locator('..');
    await expect(projectsCard).toContainText('1');

    const flagsCard = statsGrid.locator('text=Feature Flags').locator('..');
    await expect(flagsCard).toContainText('1');
  });

  test('Projects stat card should navigate to settings', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Find and click the Projects card
    const statsGrid = page.locator('[data-testid="stats-grid"]');
    const projectsCard = statsGrid.locator('a[href="/settings"]').filter({ hasText: 'Projects' });
    await expect(projectsCard).toBeVisible({ timeout: 10000 });
    await projectsCard.click();

    await expect(page).toHaveURL('/settings');
    await expect(page.locator('h1')).toContainText('Settings');
  });

  test('Feature Flags stat card should navigate to flags page', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Find and click the Feature Flags card
    const statsGrid = page.locator('[data-testid="stats-grid"]');
    const flagsCard = statsGrid.locator('a[href="/flags"]').filter({ hasText: 'Feature Flags' });
    await expect(flagsCard).toBeVisible({ timeout: 10000 });
    await flagsCard.click();

    await expect(page).toHaveURL('/flags');
    await expect(page.locator('h1')).toContainText('Feature Flags');
  });

  test('Segments stat card should navigate to segments page', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Find and click the Segments card
    const statsGrid = page.locator('[data-testid="stats-grid"]');
    const segmentsCard = statsGrid.locator('a[href="/segments"]').filter({ hasText: 'Segments' });
    await expect(segmentsCard).toBeVisible({ timeout: 10000 });
    await segmentsCard.click();

    await expect(page).toHaveURL('/segments');
    await expect(page.locator('h1')).toContainText('Segments');
  });

  test('should display recent flags section', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Check for Recent Flags section header
    await expect(page.locator('main').locator('text=Recent Flags')).toBeVisible({ timeout: 10000 });
  });

  test('should display quick actions section', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Check for Quick Actions section header
    await expect(page.locator('main').locator('text=Quick Actions')).toBeVisible({ timeout: 10000 });
  });

  test('quick action Flags card should navigate to flags', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Wait for quick actions to load
    await page.waitForTimeout(500);

    // Find quick action card (different from stat card)
    const quickActions = page.locator('[data-testid="quick-actions"]');
    const flagsQuickAction = quickActions.locator('a[href="/flags"]').filter({ hasText: 'Configure feature flags' });
    await expect(flagsQuickAction).toBeVisible({ timeout: 10000 });
    await flagsQuickAction.click();

    await expect(page).toHaveURL('/flags');
  });

  test('quick action Segments card should navigate to segments', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Wait for quick actions to load
    await page.waitForTimeout(500);

    // Find quick action card
    const quickActions = page.locator('[data-testid="quick-actions"]');
    const segmentsQuickAction = quickActions.locator('a[href="/segments"]').filter({ hasText: 'Manage user groups' });
    await expect(segmentsQuickAction).toBeVisible({ timeout: 10000 });
    await segmentsQuickAction.click();

    await expect(page).toHaveURL('/segments');
  });

  test('quick action Settings card should navigate to settings', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Wait for quick actions to load
    await page.waitForTimeout(500);

    // Find quick action card
    const quickActions = page.locator('[data-testid="quick-actions"]');
    const settingsQuickAction = quickActions.locator('a[href="/settings"]').filter({ hasText: 'Project configuration' });
    await expect(settingsQuickAction).toBeVisible({ timeout: 10000 });
    await settingsQuickAction.click();

    await expect(page).toHaveURL('/settings');
  });

  test('recent flags should link to flag details', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `RecentFlagTest_${Date.now()}`;
    await createProject(page, projectName);

    // Create a flag
    await navigateToFlags(page);
    const flagName = 'Recent Flag Test';
    await createFlag(page, flagName, `recent-flag-${Date.now()}`);

    // Navigate back to dashboard
    await page.goto('/');
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Wait for data to load
    await page.waitForTimeout(1000);

    // Click on the flag in recent flags section
    await page.locator('text=Recent Flags').locator('..').locator('..').locator(`text=${flagName}`).click();

    // Should navigate to flag detail page
    await expect(page.locator('h1')).toContainText(flagName);
    await expect(page.url()).toContain('/flags/');
  });
});
