import { test, expect } from './fixtures.mjs';

// A card has the buttons of a table's row at its foot, and its picture leads where its headline does. The Go tests say what posts and who has a button; here it is whether it
// works in a browser: the question is asked and answered, the buttons are reachable by keyboard, and a phone does not scroll sideways.

const panel = (page) => page.getByRole('heading', { name: 'Dashboards', level: 2 }).locator('xpath=ancestor::*[@data-view][1]');

test('a card button asks first, and does it when it is told to', async ({ page }) => {
  await page.goto('/admin/activity');
  const button = panel(page).getByRole('button', { name: /^Duplicate Ingest overview/ });
  await expect(button).toBeVisible();
  await button.click();
  await page.getByRole('alertdialog').getByRole('button', { name: /Duplicate/ }).click();
  await expect(page.getByText('Copied Ingest overview').first()).toBeVisible();
});

test('the buttons of a card are stops for the keyboard, and its picture is not', async ({ page }) => {
  await page.goto('/admin/activity');
  const card = panel(page).locator('li.item').first();
  await expect(card.getByRole('link', { name: /^Explore/ })).toBeVisible();
  await expect(card.locator('.item-img-link')).toHaveAttribute('tabindex', '-1');
  await expect(card.locator('.item-img-link')).toHaveAttribute('aria-hidden', 'true');
  await card.getByRole('link', { name: /^Explore/ }).focus();
  await expect(card.getByRole('link', { name: /^Explore/ })).toBeFocused();
});

test('on a phone the buttons of a card stay inside it', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 });
  await page.goto('/admin/activity');
  const card = panel(page).locator('li.item').first();
  const box = await card.boundingBox();
  const foot = await card.locator('.item-actions').boundingBox();
  expect(foot.x + foot.width).toBeLessThanOrEqual(box.x + box.width + 1);
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
  expect(overflow).toBe(false);
});
