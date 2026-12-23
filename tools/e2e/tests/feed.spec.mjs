import { test, expect, mark, isKept } from './fixtures.mjs';

// A Feed is the job log: the items in order, their steps under them, the buttons that act on one, and, while a job goes on, a panel that asks for itself again and can be paused. The Go
// tests say what is drawn and who has a button; here it is what a browser does: the poll replaces the panel in place, Pause stops it, and the end of the log stays in view when it was.

const panel = (page) => page.getByRole('heading', { name: 'Job log', level: 2 }).locator('xpath=ancestor::*[@data-view][1]');

// A job is started the way the button does it, without the page that would follow it, so that a page that is already open is what finds it.
async function startJob(page) {
  const res = await page.context().request.post('/admin/jobs', { form: { _view: 'p', _act: 'head:0' }, maxRedirects: 0 });
  expect([200, 303]).toContain(res.status());
}

test('the jobs are in order, each with its steps under it, and the one that waits can be approved', async ({ page }) => {
  await page.goto('/admin/jobs');
  const items = panel(page).locator('ol.feed > li.item');
  await expect(items.first()).toContainText('Nightly backup');
  await expect(items.first().locator('ol.steps li.step')).toHaveCount(3);
  await expect(items.first().locator('ol.steps li.step').first()).toContainText('Snapshot');
  await expect(items.nth(1)).toContainText('Failed');
  await expect(items.nth(2)).toContainText('Waiting for approval');
  await expect(items.nth(2).locator('ol.steps')).toHaveCount(0);

  await items.nth(2).getByRole('button', { name: /^Approve/ }).click();
  await expect(page.getByText('Approved Prune events older than 90 days').first()).toBeVisible();
  await expect(panel(page).locator('ol.feed > li.item').nth(2)).toContainText('Delete events');
  await expect(panel(page).getByRole('button', { name: /^Approve/ })).toHaveCount(0);
});

test('a job that goes on is followed in place, and Pause and Resume stop and start it', async ({ page }) => {
  await startJob(page);
  await page.goto('/admin/jobs');
  await mark(page);
  const running = panel(page).locator('li.item', { hasText: 'Firmware check' }).first();
  await expect(running).toContainText('Running');
  await expect(panel(page).getByRole('button', { name: 'Pause' })).toBeVisible();

  // Paused, it is not asked for: nothing is requested for the panel until it is resumed.
  await panel(page).getByRole('button', { name: 'Pause' }).click();
  await expect(panel(page).getByRole('button', { name: 'Resume' })).toHaveAttribute('aria-pressed', 'true');
  const asked = [];
  page.on('request', (r) => { if (r.headers()['x-webui-view']) asked.push(r.url()); });
  await page.waitForTimeout(3000);
  expect(asked).toEqual([]);

  await panel(page).getByRole('button', { name: 'Resume' }).click();
  await expect(panel(page).locator('li.item', { hasText: 'Firmware check' }).first()).toContainText('Done', { timeout: 15000 });
  expect(await isKept(page)).toBe(true); // replaced in place: the page was never navigated
});

test('the end of the log stays in view when it was, and a reader who scrolled away is left where they were', async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 360 });
  await startJob(page); // a job that goes on, so that the panel is asked for again
  await page.goto('/admin/jobs');
  const box = page.locator('ol.feed');
  const count = () => page.locator('ol.feed > li.item').count();
  const fromEnd = () => box.evaluate((el) => el.scrollHeight - el.scrollTop - el.clientHeight);
  // The feed is a box that scrolls, and a log opens at its end, where the newest job is.
  expect(await box.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
  expect(await fromEnd()).toBeLessThanOrEqual(2);

  // At the end: the next job is added at the end, and the end is still in view after the panel is replaced.
  const before = await count();
  await startJob(page);
  await expect.poll(count, { timeout: 15000 }).toBe(before + 1);
  expect(await fromEnd()).toBeLessThanOrEqual(2);

  // Away from the end: what the reader was looking at stays where it was, and the box does not jump to the new item.
  await box.evaluate((el) => { el.scrollTop = 0; });
  const anchor = await page.evaluate(() => {
    const first = document.querySelector('ol.feed > li.item');
    return { key: first.getAttribute('data-key'), top: first.getBoundingClientRect().top - document.querySelector('ol.feed').getBoundingClientRect().top };
  });
  const again = await count();
  await startJob(page);
  await expect.poll(count, { timeout: 15000 }).toBe(again + 1);
  const now = await page.evaluate((key) => {
    const item = [...document.querySelectorAll('ol.feed > li.item')].find((i) => i.getAttribute('data-key') === key);
    return item.getBoundingClientRect().top - document.querySelector('ol.feed').getBoundingClientRect().top;
  }, anchor.key);
  expect(Math.abs(now - anchor.top)).toBeLessThanOrEqual(2);
  expect(await fromEnd()).toBeGreaterThan(20);
});

test('a feed does not scroll a phone sideways', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 });
  await page.goto('/admin/jobs');
  await expect(panel(page).locator('li.item').first()).toBeVisible();
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
  expect(overflow).toBe(false);
});

test('an item and a step say when, and a step\'s output is behind a disclosure that stays open when the panel is replaced', async ({ page }) => {
  await startJob(page); // a job that goes on, so that the panel is asked for again
  await page.goto('/admin/jobs');
  const first = panel(page).locator('ol.feed > li.item').first();
  await expect(first.locator('.item-head > .item-time time').first()).toBeVisible(); // the job's start, in the head
  await expect(first.locator('li.step').first().locator('.item-time time')).toBeVisible(); // the step's end
  const detail = first.locator('li.step', { hasText: 'Upload' }).locator('details.step-detail');
  await expect(detail).not.toHaveAttribute('open', '');
  await expect(detail.locator('.step-detail-body')).toBeHidden();
  await detail.locator('summary').click();
  await expect(detail.locator('.step-detail-body')).toBeVisible();

  // A reader who has opened it and moved on: the panel is replaced by a poll (the element we marked is gone), and it is open still.
  await page.getByRole('heading', { name: 'Job log', level: 2 }).click(); // out of the disclosure, so that a poll is not held by it
  await panel(page).evaluate((el) => { el.dataset.probe = '1'; });
  await expect(panel(page)).not.toHaveAttribute('data-probe', '1', { timeout: 15000 });
  await expect(panel(page).locator('li.step', { hasText: 'Upload' }).locator('details.step-detail')).toHaveAttribute('open', '');
});

test('a long output does not scroll a phone sideways', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 });
  await page.goto('/admin/jobs');
  await panel(page).locator('li.step', { hasText: 'Upload' }).locator('details.step-detail summary').click();
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
  expect(overflow).toBe(false);
});
