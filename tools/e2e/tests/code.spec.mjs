import { test, expect } from './fixtures.mjs';

// A Code column is coloured by the server: its colours are in the first paint, need no script, and stay readable on the row the pointer is over, since it is on a backdrop of its own.

test.use({ viewport: { width: 1400, height: 900 } });

// ratio is the WCAG contrast of the text colour of el against what is behind it, blending the translucent backgrounds of its ancestors.
const ratio = (el) => {
  const parse = (c) => (c.match(/[\d.]+/g) || []).map(Number);
  const over = (top, under) => {
    const a = top[3] ?? 1;
    return [0, 1, 2].map((i) => top[i] * a + under[i] * (1 - a)).concat(1);
  };
  let bg = [255, 255, 255, 1];
  const chain = [];
  for (let n = el; n; n = n.parentElement) chain.unshift(getComputedStyle(n).backgroundColor);
  for (const c of chain) bg = over(parse(c), bg);
  const fg = over(parse(getComputedStyle(el).color), bg);
  const lum = ([r, g, b]) => [r, g, b].map((v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; }).reduce((s, v, i) => s + v * [0.2126, 0.7152, 0.0722][i], 0);
  const [hi, lo] = [lum(fg), lum(bg)].sort((a, b) => b - a);
  return (hi + 0.05) / (lo + 0.05);
};

test.describe('without script', () => {
  test.use({ javaScriptEnabled: false });
  for (const scheme of ['dark', 'light']) {
    test(`the Condition column is coloured in the ${scheme} scheme`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: scheme });
      await page.goto('/admin/alert');
      const cell = page.locator('td .hl-cell').first();
      await expect(page.locator('.hl-inspect').first()).toBeHidden(); // the button is for a page with script
      await expect(cell).toBeVisible();
      const text = await cell.evaluate((el) => getComputedStyle(el).color);
      const tokens = await cell.locator('span').evaluateAll((els) => els.map((el) => getComputedStyle(el).color));
      expect(new Set(tokens).size).toBeGreaterThan(1); // more than one token colour
      expect(tokens.some((c) => c !== text)).toBe(true);
    });
  }
});

for (const scheme of ['dark', 'light']) {
  for (const contrast of ['no-preference', 'more']) {
    test(`the tokens stay readable on a hovered row: ${scheme}, contrast ${contrast}`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: scheme, contrast });
      await page.goto('/admin/alert');
      const row = page.locator('tbody tr').first();
      await row.hover();
      await page.waitForTimeout(400); // the row's transition
      const worst = await row.locator('.hl-cell span').evaluateAll((els, src) => {
        const f = new Function('el', `return (${src})(el)`);
        return Math.min(...els.map((el) => f(el)));
      }, ratio.toString());
      expect(worst).toBeGreaterThanOrEqual(contrast === 'more' ? 7 : 4.5);
    });
  }
}

test.describe('a cell that shows part of its code', () => {
  test('scrolls and can be focused, and the table stays in its panel', async ({ page }) => {
    await page.goto('/admin/alert');
    const cell = page.locator('td .hl-cell').first();
    expect(await cell.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(true); // a long line is not wrapped
    expect(await cell.evaluate((el) => getComputedStyle(el).whiteSpace)).toBe('pre');
    await cell.focus();
    await expect(cell).toBeFocused();
    const wide = await page.locator('table').first().evaluate((t) => t.scrollWidth > t.parentElement.clientWidth);
    expect(wide).toBe(false);
    const backdrop = await cell.evaluate((el) => [getComputedStyle(el).backgroundColor, getComputedStyle(document.body).getPropertyValue('--field-color')]);
    expect(backdrop[0]).not.toBe('rgba(0, 0, 0, 0)'); // it has a backdrop
  });

  test('Inspect shows the whole code with its lines, and Escape gives the focus back', async ({ page }) => {
    await page.goto('/admin/alert');
    const row = page.locator('tbody tr').nth(1); // alt_001: a value over three lines
    await row.locator('.hl-wrap').hover();
    const button = row.locator('.hl-inspect');
    await expect(button).toBeVisible();
    await button.click();
    const dialog = page.locator('dialog.code-dialog');
    await expect(dialog).toBeVisible();
    const text = await dialog.locator('.hl').innerText();
    expect(text.split('\n').length).toBeGreaterThanOrEqual(3); // the lines are as they were written
    expect(text).toContain('ingest_lag_seconds');
    expect(await dialog.locator('.hl span').count()).toBeGreaterThan(1); // and still coloured
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    await expect(button).toBeFocused();
    expect(await page.locator('dialog.code-dialog').count()).toBe(1); // one dialog for the page
  });

  test('is offered after the table is sorted again', async ({ page }) => {
    await page.goto('/admin/alert');
    await page.locator('a[href*="alerts.sort=raised"]').first().click();
    await expect(page).toHaveURL(/alerts\.sort=raised/);
    await page.locator('tbody tr').first().locator('.hl-wrap').hover();
    await expect(page.locator('tbody tr').first().locator('.hl-inspect')).toBeVisible();
  });

  test('is always there on a screen that cannot hover', async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 390, height: 800 }, hasTouch: true, isMobile: true });
    await context.request.post('/login', { form: { role: 'editor' } });
    const page = await context.newPage();
    await page.goto('/admin/alert');
    expect(await page.locator('.hl-inspect').first().evaluate((el) => getComputedStyle(el).opacity)).toBe('1');
    await context.close();
  });

  test('is not offered by a list, which shows all of its code', async ({ page }) => {
    await page.goto('/admin/activity');
    await expect(page.locator('.hl-inspect').first()).toBeHidden();
  });
});

test('a read-only form keeps the lines of the code', async ({ page }) => {
  await page.goto('/admin/alert/alt_001');
  const code = page.locator('.static .hl');
  expect((await code.innerText()).split('\n').length).toBe(3);
  expect(await code.evaluate((el) => getComputedStyle(el).whiteSpace)).toBe('pre');
});
