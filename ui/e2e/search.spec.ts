import { test, expect } from '@playwright/test';
import {
  registerNewUser,
  navigateToSettings,
  navigateToFlags,
  createProject,
  createFlag,
  openGlobalSearch,
  searchForFlag,
} from './helpers';

test.describe('Global Search', () => {
  test('should open search modal with Cmd/Ctrl+K', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Press Cmd+K (Mac) or Ctrl+K (other platforms)
    await page.keyboard.press('Meta+k');

    // Search modal should be visible
    await expect(page.locator('input[placeholder="Search flags..."]').last()).toBeVisible({ timeout: 5000 });
  });

  test('should open search modal by clicking search button', async ({ page }) => {
    await registerNewUser(page);
    await expect(page.locator('h1')).toContainText('Dashboard');

    // Click search button in header (redesigned button just says "Search...")
    const searchButton = page.locator('button').filter({ hasText: /Search\.\.\./ });
    await expect(searchButton).toBeVisible({ timeout: 10000 });
    await searchButton.click();

    // Search modal should be visible
    await expect(page.locator('input[placeholder="Search flags..."]').last()).toBeVisible({ timeout: 5000 });
  });

  test('should close search modal with Escape', async ({ page }) => {
    await registerNewUser(page);
    await openGlobalSearch(page);

    // Press Escape
    await page.keyboard.press('Escape');

    // Search modal should be hidden
    await expect(page.locator('input[placeholder="Search flags..."]').last()).not.toBeVisible({ timeout: 5000 });
  });

  test('should show message when no project selected', async ({ page }) => {
    // Register user but don't create a project
    await registerNewUser(page);
    await openGlobalSearch(page);

    // Should show "Please select a project first" message
    await expect(page.locator('text=Please select a project first')).toBeVisible({ timeout: 5000 });
  });

  test('should show no flags message for empty project', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `SearchEmpty_${Date.now()}`;
    await createProject(page, projectName);

    // Navigate to dashboard to ensure project is selected
    await page.goto('/');
    await page.waitForTimeout(500);

    await openGlobalSearch(page);

    // Should show empty state
    await expect(page.locator('text=No flags in this project')).toBeVisible({ timeout: 10000 });
  });

  test('should search and filter flags by name', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `SearchTest_${Date.now()}`;
    await createProject(page, projectName);

    // Create multiple flags
    await navigateToFlags(page);
    await createFlag(page, 'Feature Alpha', `alpha-${Date.now()}`);
    await createFlag(page, 'Feature Beta', `beta-${Date.now()}`);
    await createFlag(page, 'Feature Gamma', `gamma-${Date.now()}`);

    // Navigate to dashboard
    await page.goto('/');
    await page.waitForTimeout(500);

    await openGlobalSearch(page);

    // Search for "Beta"
    const searchInput = page.locator('input[placeholder="Search flags..."]').last();
    await searchInput.fill('Beta');

    // Should show only Beta flag
    await expect(page.locator('[role="option"]').filter({ hasText: 'Feature Beta' })).toBeVisible({ timeout: 5000 });
    await expect(page.locator('[role="option"]').filter({ hasText: 'Feature Alpha' })).not.toBeVisible();
    await expect(page.locator('[role="option"]').filter({ hasText: 'Feature Gamma' })).not.toBeVisible();
  });

  test('should search and filter flags by key', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `SearchKeyTest_${Date.now()}`;
    await createProject(page, projectName);

    // Create flags with distinct keys
    await navigateToFlags(page);
    const alphaKey = `alpha-key-${Date.now()}`;
    await createFlag(page, 'Feature One', alphaKey);

    // Navigate to dashboard
    await page.goto('/');
    await page.waitForTimeout(500);

    await openGlobalSearch(page);

    // Search by key
    const searchInput = page.locator('input[placeholder="Search flags..."]').last();
    await searchInput.fill('alpha-key');

    // Should show the flag
    await expect(page.locator('[role="option"]').filter({ hasText: 'Feature One' })).toBeVisible({ timeout: 5000 });
  });

  test('should navigate to flag detail on selection', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `SearchNav_${Date.now()}`;
    await createProject(page, projectName);

    // Create a flag
    await navigateToFlags(page);
    const flagName = 'Searchable Flag';
    await createFlag(page, flagName, `searchable-${Date.now()}`);

    // Navigate to dashboard
    await page.goto('/');
    await page.waitForTimeout(500);

    await openGlobalSearch(page);

    // Wait for flags to load
    await page.waitForTimeout(500);

    // Click on the flag
    await page.locator('[role="option"]').filter({ hasText: flagName }).click();

    // Should navigate to flag detail
    await expect(page.locator('h1')).toContainText(flagName, { timeout: 10000 });
    await expect(page.url()).toContain('/flags/');
  });

  test('should show no results message for non-matching query', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `SearchNoMatch_${Date.now()}`;
    await createProject(page, projectName);

    // Create a flag
    await navigateToFlags(page);
    await createFlag(page, 'Test Flag', `test-${Date.now()}`);

    // Navigate to dashboard
    await page.goto('/');
    await page.waitForTimeout(500);

    await openGlobalSearch(page);

    // Search for something that doesn't exist
    const searchInput = page.locator('input[placeholder="Search flags..."]').last();
    await searchInput.fill('xyz-nonexistent-flag');

    // Should show no results message
    await expect(page.locator('text=No flags found for')).toBeVisible({ timeout: 5000 });
  });

  test('should show keyboard shortcuts hint', async ({ page }) => {
    await registerNewUser(page);
    await openGlobalSearch(page);

    // Should show keyboard hints
    await expect(page.locator('text=to navigate')).toBeVisible({ timeout: 5000 });
    await expect(page.locator('text=to select')).toBeVisible({ timeout: 5000 });
    await expect(page.locator('text=to close')).toBeVisible({ timeout: 5000 });
  });

  test('search should work from any page', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `SearchFromAnywhere_${Date.now()}`;
    await createProject(page, projectName);

    // Create a flag
    await navigateToFlags(page);
    await createFlag(page, 'Search Test Flag', `search-test-${Date.now()}`);

    // Navigate to segments page
    await page.goto('/segments');
    await expect(page.locator('h1')).toContainText('Segments');

    // Open search from segments page
    await openGlobalSearch(page);

    // Should be able to search
    const searchInput = page.locator('input[placeholder="Search flags..."]').last();
    await expect(searchInput).toBeVisible({ timeout: 5000 });
    await searchInput.fill('Search Test');

    // Should find the flag
    await expect(page.locator('text=Search Test Flag')).toBeVisible({ timeout: 5000 });
  });
});
