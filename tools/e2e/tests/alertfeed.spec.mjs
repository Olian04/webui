import { test, expect, mark, isKept } from './fixtures.mjs';

// The alert feed is a Feed as a social feed is: the newest alert on top, a picture and a text with markup on each, a rule where the day changes, and "Load earlier" at the foot of a box that
// scrolls. The Go tests say what is drawn; here it is what a browser does with the box when the panel is replaced: a click that loads older alerts, and a poll.

const panel = (page) => page.getByRole('heading', { name: 'Alert feed', level: 2 }).locator('xpath=ancestor::*[@data-view][1]');
const items = (page) => page.locator('ol.feed > li.item');

test('the newest alert is on top, each has a picture and a text with markup, and a rule heads each day', async ({ page }) => {
  await page.goto('/admin/alert-feed');
  await expect(items(page)).toHaveCount(10);
  await expect(page.locator('ol.feed')).toHaveAttribute('data-feed', 'top');
  await expect(page.locator('ol.feed')).toHaveAttribute('role', 'feed');
  expect(await items(page).first().locator('img.feed-avatar').count()).toBe(1);
  expect(await items(page).first().locator('.feed-text strong, .feed-text em, .feed-text code, .feed-text a').count()).toBeGreaterThan(0);

  // A rule for a day is drawn once for the day, and the first of them is above the first alert.
  const days = await page.locator('ol.feed > li.feed-day').evaluateAll((els) => els.map((e) => e.getAttribute('data-day')));
  expect(days.length).toBeGreaterThan(0);
  expect(new Set(days).size).toBe(days.length);
  expect(await page.locator('ol.feed > li').first().getAttribute('role')).toBe('separator');
});

test('"Load earlier" adds a page in place, keeps the alert that the reader was at, and is a step of the address', async ({ page }) => {
  await page.setViewportSize({ width: 1000, height: 700 });
  await page.goto('/admin/alert-feed');
  await mark(page);
  const box = page.locator('ol.feed');
  await box.evaluate((el) => { el.scrollTop = el.scrollHeight; }); // the end, where the link is
  const anchor = await page.evaluate(() => {
    const at = document.querySelector('ol.feed').getBoundingClientRect();
    const seen = [...document.querySelectorAll('ol.feed > li.item')].find((i) => i.getBoundingClientRect().bottom > at.top);
    return { key: seen.getAttribute('data-key'), top: seen.getBoundingClientRect().top - at.top };
  });

  await page.getByRole('link', { name: 'Load earlier' }).click();
  await expect(items(page)).toHaveCount(20);
  expect(page.url()).toContain('alert-feed.pages=2');
  expect(await isKept(page)).toBe(true); // replaced in place
  const now = await page.evaluate((key) => {
    const item = [...document.querySelectorAll('ol.feed > li.item')].find((i) => i.getAttribute('data-key') === key);
    return item.getBoundingClientRect().top - document.querySelector('ol.feed').getBoundingClientRect().top;
  }, anchor.key);
  expect(Math.abs(now - anchor.top)).toBeLessThanOrEqual(2);

  // Back is the feed as it was, and a copied address is the feed as it is.
  await page.goBack();
  await expect(items(page)).toHaveCount(10);
  await page.goForward();
  await expect(items(page)).toHaveCount(20);
  await page.reload();
  await expect(items(page)).toHaveCount(20);
});

test('a poll asks for the pages that are shown, and a day is not ruled twice where two pages meet', async ({ page }) => {
  await page.goto('/admin/alert-feed?alert-feed.pages=3');
  await expect(items(page)).toHaveCount(30);
  const asked = [];
  page.on('request', (r) => { if (r.headers()['x-webui-view']) asked.push(r.url()); });
  await expect.poll(() => asked.length, { timeout: 15000 }).toBeGreaterThan(0);
  expect(asked[0]).toContain('alert-feed.pages=3');
  await expect(items(page)).toHaveCount(30); // not one page, and not more
  const days = await page.locator('ol.feed > li.feed-day').evaluateAll((els) => els.map((e) => e.getAttribute('data-day')));
  expect(new Set(days).size).toBe(days.length);
});

test('without script, "Load earlier" is a link to the same panel with a page more', async ({ browser, baseURL }) => {
  const context = await browser.newContext({ javaScriptEnabled: false, baseURL });
  const login = await context.request.post('/login', { form: { role: 'editor' } });
  expect(login.ok()).toBeTruthy();
  const page = await context.newPage();
  await page.goto('/admin/alert-feed');
  await expect(items(page)).toHaveCount(10);
  await page.getByRole('link', { name: 'Load earlier' }).click();
  await expect(items(page)).toHaveCount(20);
  expect(page.url()).toContain('alert-feed.pages=2');
  await context.close();
});

test('an alert is acknowledged from the feed, and the feed says so', async ({ page }) => {
  await page.goto('/admin/alert-feed');
  const first = items(page).first();
  await first.getByRole('button', { name: /Acknowledge/ }).click();
  await expect(items(page).first()).toContainText('Acknowledged');
  // The Guard is asked for each item: one that has been dealt with has no buttons, and the others still do.
  await expect(items(page).first().getByRole('button')).toHaveCount(0);
  await expect(items(page).nth(1).getByRole('button', { name: /Acknowledge/ })).toHaveCount(1);
});

test('the feed does not scroll a phone sideways', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 });
  await page.goto('/admin/alert-feed');
  await expect(items(page).first()).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth)).toBe(false);
});

test('the steps of a release are behind a disclosure that says how many there are, and a reader opens one', async ({ page }) => {
  await page.goto('/admin/feed-examples?tabs.tab=releases');
  const first = page.locator('ol.feed > li.item').first();
  await expect(first.locator('summary.steps-sum')).toContainText('3 steps');
  await expect(first.locator('li.step').first()).toBeHidden();
  await first.locator('summary.steps-sum').click();
  await expect(first.locator('li.step').first()).toBeVisible();
  expect(await first.locator('summary.steps-sum .step-dot').count()).toBe(3); // a dot for each, in the tone of its result
  await first.locator('details.step-detail summary').first().click();
  await expect(first.locator('.step-detail-body').first()).toBeVisible();
});
