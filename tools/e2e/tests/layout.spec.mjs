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

// Show more loads more cards into a grid that stays as high as it was: what is below it does not move, the grid scrolls, and it is at the first card that was loaded.
test('Show more keeps the grid as high as it was, scrolls it, and shows the first new card at its top', async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 900 }); // two cards to a row: four are two rows, and the grid is one
  await page.goto('/admin/activity');
  const people = panel(page, 'People');
  const list = people.locator('[data-items]');
  const before = await list.evaluate((el) => ({ height: el.getBoundingClientRect().height, count: el.children.length }));
  const top = (title) => panel(page, title).evaluate((el) => el.getBoundingClientRect().top + window.scrollY); // from the top of the page, which a click may have scrolled
  const below = await top('Release calendar');
  for (let round = 0; round < 2 && (await people.getByRole('link', { name: /Show more/ }).count()); round++) { // the demo has four people: one press may load them all
    const count = await list.evaluate((el) => el.children.length);
    await people.getByRole('link', { name: /Show more/ }).click();
    await expect.poll(() => list.evaluate((el) => el.children.length)).toBeGreaterThan(count);
    const now = await list.evaluate((el) => ({ height: el.getBoundingClientRect().height, scrolls: el.scrollHeight > el.clientHeight, top: el.children[0] && el.scrollTop }));
    expect(Math.abs(now.height - before.height)).toBeLessThan(1.5);
    expect(now.scrolls).toBe(true);
    const gap = await list.evaluate((el, n) => el.children[n].getBoundingClientRect().top - el.getBoundingClientRect().top, count);
    const atEnd = await list.evaluate((el) => el.scrollTop + el.clientHeight >= el.scrollHeight - 1);
    expect(gap).toBeGreaterThan(-2);
    if (!atEnd) expect(gap).toBeLessThan(2); // the first card that was loaded is at the top, or as near to it as the end of the grid lets it be
    expect(Math.abs(await top('Release calendar') - below)).toBeLessThan(1.5); // also when the last items are loaded: the foot keeps its count
  }
  expect(before.count).toBeGreaterThan(0);
});

test.describe('with script off', () => {
  test.use({ javaScriptEnabled: false });

  test('Show more is a page load that shows more cards', async ({ page }) => {
    await page.goto('/admin/activity');
    const list = panel(page, 'People').locator('[data-items]');
    const count = await list.evaluate((el) => el.children.length);
    await panel(page, 'People').getByRole('link', { name: /Show more/ }).click();
    await expect(page).toHaveURL(/limit=/);
    expect(await panel(page, 'People').locator('[data-items]').evaluate((el) => el.children.length)).toBeGreaterThan(count);
  });
});
