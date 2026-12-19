import { test, expect } from './fixtures.mjs';

// Cards sort and filter through one popover in the panel head. The Go tests say what it holds and what the address carries; here it is whether it opens, stays
// reachable at a small window, refreshes the panel in place and can be driven from the keyboard.

const panel = (page) => page.getByRole('heading', { name: 'Sites at a glance', level: 2 }).locator('xpath=ancestor::*[@data-view][1]');
const titles = (page) => panel(page).locator('.item-title').allInnerTexts();

test('a filter applied in the popover refreshes the panel in place and counts', async ({ page }) => {
  await page.setViewportSize({ width: 1000, height: 640 });
  await page.goto('/admin/site');
  await page.evaluate(() => { window.__kept = true; });
  await panel(page).locator('summary.query-btn').click();
  await panel(page).locator('input[name="sites-at-a-glance.filter.site"]').fill('Mal');
  // Apply must be reachable even though the window is short.
  await panel(page).locator('.query-pop').getByRole('button', { name: 'Apply' }).click();
  await expect.poll(() => titles(page)).toEqual(['Malmö']);
  expect(await page.evaluate(() => window.__kept === true)).toBe(true);
  await expect(panel(page).locator('.query-count')).toHaveText('1');
});

test('a sort option orders the cards and says which way', async ({ page }) => {
  await page.goto('/admin/site?sites-at-a-glance.sort=devices&sites-at-a-glance.desc=true');
  await panel(page).locator('summary.query-btn').click();
  await expect(panel(page).locator('.sort-opt.on')).toHaveAttribute('aria-current', 'true');
  const first = (await titles(page))[0];
  await panel(page).locator('.sort-opt.on').click();
  await expect.poll(async () => (await titles(page))[0]).not.toBe(first);
});

test('the summary opens with the keyboard', async ({ page }) => {
  await page.goto('/admin/site');
  await panel(page).locator('summary.query-btn').focus();
  await page.keyboard.press('Enter');
  await expect(panel(page).locator('.query-pop')).toBeVisible();
});

test('on a phone the popover stays inside the window', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 700 });
  await page.goto('/admin/site');
  await panel(page).locator('summary.query-btn').click();
  const box = await panel(page).locator('.query-pop').boundingBox();
  expect(box.x).toBeGreaterThanOrEqual(0);
  expect(box.x + box.width).toBeLessThanOrEqual(390);
  expect(box.y + box.height).toBeLessThanOrEqual(700);
});
