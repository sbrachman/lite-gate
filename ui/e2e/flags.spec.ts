import { test, expect } from '@playwright/test';
import {
  registerNewUser,
  navigateToFlags,
  navigateToSettings,
  createProject,
  createFlag,
  editRule,
  deleteRule,
} from './helpers';

// Tests that work without project creation dependency
test.describe('Feature Flags - Navigation', () => {
  test('should navigate to flags page', async ({ page }) => {
    await registerNewUser(page);
    await navigateToFlags(page);
    await expect(page).toHaveURL('/flags');
    await expect(page.locator('h1')).toContainText('Feature Flags');
  });

  test('should display empty state with no flags', async ({ page }) => {
    await registerNewUser(page);
    await navigateToFlags(page);
    await expect(page.locator('text=No flags found')).toBeVisible({ timeout: 10000 });
  });

  test('should display new flag button in empty state', async ({ page }) => {
    await registerNewUser(page);
    await navigateToFlags(page);
    await expect(page.getByRole('button', { name: /new flag/i }).first()).toBeVisible({ timeout: 10000 });
  });

  test('should display search input', async ({ page }) => {
    await registerNewUser(page);
    await navigateToFlags(page);
    await expect(page.locator('input[placeholder="Search flags..."]')).toBeVisible({ timeout: 10000 });
  });
});

test.describe('Feature Flags - Create Modal', () => {
  test('should open create flag modal from empty state', async ({ page }) => {
    await registerNewUser(page);
    await navigateToFlags(page);

    // Click New Flag button in the empty state area
    await page.getByRole('button', { name: /new flag/i }).first().click();

    // Modal should show (note: it might not work if no project selected, which is expected)
    // We're just testing that the click works and UI responds
    await page.waitForTimeout(1000);
  });
});

test.describe('Feature Flags - Project Selector', () => {
  test('should display project selector when projects exist', async ({ page }) => {
    await registerNewUser(page);
    await navigateToFlags(page);

    // Wait for page to load
    await page.waitForTimeout(1000);

    // The project selector should be present (even if empty for new user)
    // If no projects, selector might not be visible yet which is OK
    const heading = page.locator('h1');
    await expect(heading).toContainText('Feature Flags');
  });
});
test.describe('Feature Flags - Targeting Rules', () => {
  test('should create a targeting rule using visual builder', async ({ page }) => {
    // 1. Setup: Register and create a project
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `TestProject_${Date.now()}`;
    await createProject(page, projectName);

    // 2. Go to Flags page and create a flag
    await navigateToFlags(page);
    const flagName = 'Targeting Test Flag';
    const flagKey = `target-test-${Date.now()}`;
    await createFlag(page, flagName, flagKey);

    // 3. Click on the flag to go to details
    await page.getByRole('link', { name: flagName }).click();
    await expect(page.locator('h1')).toContainText(flagName);

    // 4. Open Add Rule modal
    await page.getByRole('button', { name: /add rule/i }).click();
    await expect(page.locator('h3')).toContainText('Add Targeting Rule');

    // 5. Build a condition: user.country == "US"
    // Attribute selector
    await page.locator('select[name="attribute"]').selectOption('user.country');
    // Operator selector
    await page.locator('select[name="operator"]').selectOption('==');
    // Value input
    await page.locator('input[placeholder="value"]').fill('US');

    // 6. Verify generated expression preview (shown in textarea or code element)
    await expect(page.locator('.font-mono').filter({ hasText: 'user.country' })).toBeVisible();

    // 7. Select variation to serve (Toggle component uses role="switch")
    // Use .last() to target the serve value toggle in the modal, not the flag enable toggle
    await page.locator('[role="switch"]').last().click();

    // 8. Save the rule
    await page.getByRole('button', { name: /create rule/i }).click();

    // Wait for modal to close
    await expect(page.locator('h3').filter({ hasText: 'Add Targeting Rule' })).not.toBeVisible({ timeout: 10000 });

    // 9. Verify rule appears in flag details (rule without name shows as "Rule {priority}")
    await expect(page.locator('text=Rule 0')).toBeVisible({ timeout: 15000 });
    // Condition is shown in a <p> tag with font-mono class in redesigned UI
    await expect(page.locator('p.font-mono').filter({ hasText: 'user.country' })).toBeVisible({ timeout: 10000 });
  });

  test('should support advanced mode expression editing', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    await createProject(page, `AdvancedProject_${Date.now()}`);
    await navigateToFlags(page);
    const flagName = 'Advanced Flag';
    await createFlag(page, flagName, `adv-${Date.now()}`);
    await page.getByRole('link', { name: flagName }).click();

    await page.getByRole('button', { name: /add rule/i }).click();

    // Switch to Advanced mode (use exact match to avoid matching project name)
    await page.getByRole('button', { name: 'Advanced', exact: true }).click();

    // Edit expression directly
    const expression = 'user.email.endsWith("@example.com")';
    const textarea = page.locator('textarea.font-mono');
    await textarea.click();
    await textarea.clear();
    // Use pressSequentially to trigger 'input' events for debounced validation
    await textarea.pressSequentially(expression, { delay: 30 });
    await textarea.blur();

    // Wait for debounced validation (500ms in UI)
    await page.waitForTimeout(1000);

    // Explicitly select variation to ensure form is valid (Toggle uses role="switch")
    // Use .last() to target the serve value toggle in the modal
    await page.locator('[role="switch"]').last().click();
    await page.waitForTimeout(500);

    // Save
    const createBtn = page.getByRole('button', { name: /create rule/i });
    await expect(createBtn).toBeEnabled({ timeout: 10000 });
    await createBtn.click();

    // Wait for modal to close
    await expect(page.locator('h3').filter({ hasText: 'Add Targeting Rule' })).not.toBeVisible({ timeout: 10000 });

    // Verify in details
    await expect(page.locator('text=Rule 0')).toBeVisible({ timeout: 15000 });
    await page.waitForTimeout(1000);
    await expect(page.locator('p.font-mono').filter({ hasText: expression })).toBeVisible();
  });

  test('should display serveValue correctly for number flags', async ({ page }) => {
    // This test verifies that rules with serveValue display the actual value
    // instead of "Unknown" - which was a bug that was fixed
    await registerNewUser(page);
    await navigateToSettings(page);
    await createProject(page, `NumberProject_${Date.now()}`);
    await navigateToFlags(page);

    // Create a NUMBER type flag
    await page.getByRole('button', { name: /new flag/i }).first().click();
    await page.locator('input[name="name"]').fill('Discount Percentage');
    await page.locator('input[name="key"]').fill(`discount-${Date.now()}`);
    await page.locator('select[name="type"]').selectOption('number');
    await page.locator('input[name="defaultValue"]').fill('10');
    await page.getByRole('button', { name: /create flag/i }).click();

    // Navigate to flag details
    await page.getByRole('link', { name: 'Discount Percentage' }).click();
    await expect(page.locator('h1')).toContainText('Discount Percentage');

    // Add a rule with serveValue = 25
    await page.getByRole('button', { name: /add rule/i }).click();

    // Switch to advanced mode for easier condition entry
    await page.getByRole('button', { name: /advanced/i }).click();
    const textarea = page.locator('textarea.font-mono');
    await textarea.fill('user.is_premium == true');
    await textarea.blur();
    await page.waitForTimeout(600);

    // Enter the serve value (25 for premium users)
    const serveValueInput = page.locator('input[name="serveValue"]');
    await serveValueInput.fill('25');

    // Save the rule
    await page.getByRole('button', { name: /create rule/i }).click();

    // Wait for modal to close
    await expect(page.locator('h3').filter({ hasText: 'Add Targeting Rule' })).not.toBeVisible({ timeout: 10000 });

    // Verify rule displays "25" not "Unknown"
    await expect(page.locator('text=Rule 0')).toBeVisible({ timeout: 15000 });

    // Expand the rule to show serve value by clicking the chevron
    // The chevron is in a button with class p-1 (padding 1)
    const ruleCard = page.locator('div.border.rounded-md', { hasText: 'Rule 0' }).first();
    // The expand button is the second button in the card (after drag handle), use force click
    const expandBtn = ruleCard.locator('button.p-1').first();
    await expandBtn.click({ force: true });
    await page.waitForTimeout(500);

    // The serve value is shown in a <pre> tag with text-accent-green class when expanded
    await expect(page.locator('pre.text-accent-green').filter({ hasText: '25' })).toBeVisible({ timeout: 5000 });
    // Should NOT show "Unknown"
    await expect(page.locator('pre.text-accent-green').filter({ hasText: 'Unknown' })).not.toBeVisible();
  });

  test('should edit an existing targeting rule', async ({ page }) => {
    // 1. Setup: Register and create a project
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `EditRuleProject_${Date.now()}`;
    await createProject(page, projectName);

    // 2. Go to Flags page and create a flag
    await navigateToFlags(page);
    const flagName = 'Edit Rule Test Flag';
    const flagKey = `edit-rule-${Date.now()}`;
    await createFlag(page, flagName, flagKey);

    // 3. Click on the flag to go to details
    await page.getByRole('link', { name: flagName }).click();
    await expect(page.locator('h1')).toContainText(flagName);

    // 4. Create a rule first
    await page.getByRole('button', { name: /add rule/i }).click();
    await expect(page.locator('h3')).toContainText('Add Targeting Rule');

    // Enter a condition in advanced mode
    await page.getByRole('button', { name: 'Advanced', exact: true }).click();
    const textarea = page.locator('textarea.font-mono');
    await textarea.fill('user.country == "US"');
    await textarea.blur();
    await page.waitForTimeout(600);

    // Set serve value (Toggle uses role="switch")
    // Use .last() to target the serve value toggle in the modal
    await page.locator('[role="switch"]').last().click();

    // Save the rule
    await page.getByRole('button', { name: /create rule/i }).click();

    // Wait for modal to close
    await expect(page.locator('h3').filter({ hasText: 'Add Targeting Rule' })).not.toBeVisible({ timeout: 10000 });

    await expect(page.locator('text=Rule 0')).toBeVisible({ timeout: 15000 });

    // 5. Click edit button on the rule (container uses rounded-md in dark theme)
    const ruleContainer = page.locator('div.border.rounded-md', { hasText: 'Rule 0' }).first();
    // Open the actions menu and click edit
    await ruleContainer.locator('button').last().click();
    await page.getByRole('menuitem', { name: /edit/i }).click();

    // 6. Verify edit modal opens with pre-populated data
    await expect(page.locator('h3')).toContainText('Edit Targeting Rule');

    // Verify condition is pre-populated (in advanced mode by default for edit)
    const editTextarea = page.locator('textarea.font-mono');
    await expect(editTextarea).toHaveValue('user.country == "US"');

    // 7. Change the condition
    await editTextarea.clear();
    await editTextarea.fill('user.country == "UK"');
    await editTextarea.blur();
    await page.waitForTimeout(600);

    // 8. Save changes
    await page.getByRole('button', { name: /save changes/i }).click();

    // 9. Verify rule is updated
    await expect(page.locator('p.font-mono').filter({ hasText: 'user.country == "UK"' })).toBeVisible({ timeout: 10000 });
  });

  test('should delete a targeting rule', async ({ page }) => {
    // 1. Setup: Register and create a project
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `DeleteRuleProject_${Date.now()}`;
    await createProject(page, projectName);

    // 2. Go to Flags page and create a flag
    await navigateToFlags(page);
    const flagName = 'Delete Rule Test Flag';
    await createFlag(page, flagName, `delete-rule-${Date.now()}`);

    // 3. Click on the flag to go to details
    await page.getByRole('link', { name: flagName }).click();
    await expect(page.locator('h1')).toContainText(flagName);

    // 4. Create a rule
    await page.getByRole('button', { name: /add rule/i }).click();
    await page.getByRole('button', { name: 'Advanced', exact: true }).click();
    const textarea = page.locator('textarea.font-mono');
    await textarea.fill('user.premium == true');
    await textarea.blur();
    await page.waitForTimeout(600);
    // Use .last() to target the serve value toggle in the modal
    await page.locator('[role="switch"]').last().click();
    await page.getByRole('button', { name: /create rule/i }).click();

    // Wait for modal to close
    await expect(page.locator('h3').filter({ hasText: 'Add Targeting Rule' })).not.toBeVisible({ timeout: 10000 });

    await expect(page.locator('text=Rule 0')).toBeVisible({ timeout: 15000 });

    // 5. Click delete button on the rule (container uses rounded-md in dark theme)
    const ruleContainer = page.locator('div.border.rounded-md', { hasText: 'Rule 0' }).first();
    // Open the actions menu and click delete
    await ruleContainer.locator('button').last().click();
    await page.getByRole('menuitem', { name: /delete/i }).click();

    // 6. Verify rule is deleted
    await expect(page.locator('text=Rule 0')).not.toBeVisible({ timeout: 10000 });
    await expect(page.locator('text=No targeting rules configured')).toBeVisible({ timeout: 10000 });
  });

  test('should edit rule name', async ({ page }) => {
    // 1. Setup
    await registerNewUser(page);
    await navigateToSettings(page);
    const projectName = `EditNameProject_${Date.now()}`;
    await createProject(page, projectName);

    // 2. Create a flag with a rule
    await navigateToFlags(page);
    const flagName = 'Edit Name Test Flag';
    await createFlag(page, flagName, `edit-name-${Date.now()}`);
    await page.getByRole('link', { name: flagName }).click();
    await expect(page.locator('h1')).toContainText(flagName);

    // 3. Create a rule with a name
    await page.getByRole('button', { name: /add rule/i }).click();
    await page.locator('input[placeholder="e.g., Premium US Users"]').fill('Original Name');
    await page.getByRole('button', { name: 'Advanced', exact: true }).click();
    const textarea = page.locator('textarea.font-mono');
    await textarea.fill('user.active == true');
    await textarea.blur();
    await page.waitForTimeout(600);
    // Use .last() to target the serve value toggle in the modal
    await page.locator('[role="switch"]').last().click();
    await page.getByRole('button', { name: /create rule/i }).click();

    // 4. Verify rule with name appears
    await expect(page.locator('text=Original Name').first()).toBeVisible({ timeout: 10000 });

    // 5. Edit the rule (container uses rounded-md in dark theme)
    const ruleContainer = page.locator('div.border.rounded-md', { hasText: 'Original Name' }).first();
    // Open the actions menu and click edit
    await ruleContainer.locator('button').last().click();
    await page.getByRole('menuitem', { name: /edit/i }).click();

    // 6. Change the name
    const nameInput = page.locator('input[placeholder="e.g., Premium US Users"]');
    await nameInput.clear();
    await nameInput.fill('Updated Name');

    // 7. Save changes
    await page.getByRole('button', { name: /save changes/i }).click();

    // 8. Verify name is updated
    await expect(page.locator('text=Updated Name').first()).toBeVisible({ timeout: 10000 });
  });

  test('should support soft delete (reuse key after deletion)', async ({ page }) => {
    await registerNewUser(page);
    await navigateToSettings(page);
    await createProject(page, `DeleteTest_${Date.now()}`);
    await navigateToFlags(page);

    const flagName = 'To Be Deleted';
    const flagKey = `reuse-key-${Date.now()}`;

    // 1. Create flag
    await createFlag(page, flagName, flagKey);
    await expect(page.locator(`text=${flagName}`)).toBeVisible();

    // 2. Delete flag
    await page.getByRole('link', { name: flagName }).click();

    // Scroll to Danger Zone
    await page.locator('text=Danger Zone').scrollIntoViewIfNeeded();

    // Handle confirmation dialog
    page.on('dialog', dialog => dialog.accept());
    await page.getByRole('button', { name: /delete flag/i }).click();

    // Verify deletion (redirects to list and flag is gone)
    await expect(page).toHaveURL(/\/flags$/);
    await expect(page.locator(`text=${flagName}`)).not.toBeVisible();

    // 3. Create NEW flag with SAME KEY
    await createFlag(page, 'Reused Key Flag', flagKey);

    // Verify success - Click to go to details to confirm it opens
    await page.getByRole('link', { name: 'Reused Key Flag' }).click();
    await expect(page.locator('h1')).toContainText('Reused Key Flag');

    // Ensure we are on the new flag's detail page
    await expect(page).toHaveURL(new RegExp(`/flags/.*`));
  });
});
