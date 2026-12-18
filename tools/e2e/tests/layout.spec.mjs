import { test, expect } from './fixtures.mjs';

// How wide and where things are is the stylesheet's, and a Go test reads a page's text and not its pixels. The Activity page has the layouts a page of lists uses (a Split with Tabs
// in it, a Split of unequal weight); these are the ones that can be measured.

test.use({ viewport: { width: 1400, height: 900 } });

// panel is the first panel that a title heads.
const panel = (page, title) => page.getByRole('heading', { name: title, exact: true }).first().locator('xpath=ancestor::*[@data-view][1]');
const width = async (page, title) => (await panel(page, title).boundingBox()).width;

test('a weight is a share of the row: 1 and 2 is a third and two thirds', async ({ page }) => {
  await page.goto('/admin/activity');
  const [calendar, dashboards] = [await width(page, 'Release calendar'), await width(page, 'Dashboards')];
  expect(dashboards / calendar).toBeGreaterThan(1.8);
  expect(dashboards / calendar).toBeLessThan(2.2);
});

test('the panels of a Split are as wide as each other', async ({ page }) => {
  await page.goto('/admin/activity');
  const [alerts, people] = [await width(page, 'Open alerts'), await width(page, 'People')];
  expect(Math.abs(alerts - people)).toBeLessThan(40); // the Tabs the first is in adds nothing to its width
});

test('Tabs in a Split are one column: the strip is over its panel, and the next column is beside them', async ({ page }) => {
  await page.goto('/admin/activity');
  const strip = await page.getByRole('navigation', { name: 'Views: Alerts, Releases' }).boundingBox();
  const shown = await panel(page, 'Open alerts').boundingBox();
  const beside = await panel(page, 'People').boundingBox();
  expect(Math.abs(strip.x - shown.x)).toBeLessThan(2); // the panel is in the strip's column
  expect(shown.y).toBeGreaterThan(strip.y);
  expect(beside.x).toBeGreaterThan(strip.x + strip.width - 1); // and the other column is not under it
});

// The pager of cards pages in place: the panel keeps its place, and what is around it does not move, since a page of cards is as high as the one before it.
test('the pager of the cards shows the next page in place and leaves what is around it where it was', async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 900 });
  await page.goto('/admin/activity');
  const people = panel(page, 'People');
  const names = () => people.locator('.item-title').allInnerTexts();
  const first = await names();
  expect(first.length).toBe(2);
  const top = (title) => panel(page, title).evaluate((el) => el.getBoundingClientRect().top + window.scrollY);
  const below = await top('Release calendar');
  const height = (await people.boundingBox()).height;

  await people.getByRole('link', { name: 'Next' }).click();
  await expect.poll(async () => (await names())[0]).not.toBe(first[0]);
  await expect(page).toHaveURL(/people\.offset=2/);
  expect((await names()).length).toBe(2);
  expect(Math.abs((await people.boundingBox()).height - height)).toBeLessThan(1.5);
  expect(Math.abs((await top('Release calendar')) - below)).toBeLessThan(1.5);

  await page.goBack(); // the page that was left is in the history
  await expect(people.locator('.item-title')).toHaveText(first);
});

test.describe('with script off', () => {
  test.use({ javaScriptEnabled: false });

  test('the pager of the cards is a page load that shows the next cards', async ({ page }) => {
    await page.goto('/admin/activity');
    const names = () => panel(page, 'People').locator('.item-title').allInnerTexts();
    const first = await names();
    await panel(page, 'People').getByRole('link', { name: 'Next' }).click();
    await expect(page).toHaveURL(/people\.offset=2/);
    expect(await names()).not.toEqual(first);
  });
});
