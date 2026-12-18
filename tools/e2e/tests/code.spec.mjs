import { test, expect } from './fixtures.mjs';

// A Code cell is the code when it fits the column and a summary with a button when it does not, and the code is the content of a dialog that the button opens. The choice is the stylesheet's,
// from the width of the column, so it needs no script and follows a column that is resized.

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


const widen = async (page, presses) => {
  await page.getByRole('separator', { name: 'Resize Condition column' }).focus();
  for (let i = 0; i < presses; i++) await page.keyboard.press('Shift+ArrowRight');
};

for (const js of [false, true]) {
  test.describe(`with script ${js ? 'on' : 'off'}`, () => {
    test.use({ javaScriptEnabled: js });

    test('the code that does not fit the column is a summary, and a button opens all of it', async ({ page }) => {
      await page.goto('/admin/alert');
      const row = page.locator('tbody tr').nth(1); // alt_001: three lines
      const button = row.locator('.hl-open');
      await expect(button).toBeVisible();
      await expect(button).toContainText('3 lines');
      await button.click();
      const dialog = row.locator('dialog.code-dialog');
      await expect(dialog).toBeVisible();
      expect(await dialog.evaluate((el) => el.matches(':modal'))).toBe(true);
      expect((await dialog.locator('.hl').innerText()).split('\n').length).toBe(3); // the lines are as they were written
      expect(await dialog.locator('.hl span').count()).toBeGreaterThan(1); // and coloured
      await page.keyboard.press('Escape');
      await expect(dialog).toBeHidden();
      await expect(button).toBeFocused();
    });

    for (const scheme of js ? ['dark', 'light'] : []) { // a column is resized with script
      test(`in a column that is wide enough it is the code itself, coloured, in the ${scheme} scheme`, async ({ page }) => {
        await page.emulateMedia({ colorScheme: scheme });
        await page.goto('/admin/alert');
        await widen(page, 14);
        const row = page.locator('tbody tr').first(); // alt_000: one line
        await expect(row.locator('.hl-open')).toBeHidden();
        const code = row.locator('dialog.code-dialog .hl');
        await expect(code).toBeVisible();
        const text = await code.evaluate((el) => getComputedStyle(el).color);
        const tokens = await code.locator('span').evaluateAll((els) => els.map((el) => getComputedStyle(el).color));
        expect(new Set(tokens).size).toBeGreaterThan(1);
        expect(tokens.some((c) => c !== text)).toBe(true);
      });
    }
  });
}

test('a column that is made wide and narrow again switches between the code and its summary', async ({ page }) => {
  await page.goto('/admin/alert');
  const row = page.locator('tbody tr').first();
  await expect(row.locator('.hl-open')).toBeVisible();
  await widen(page, 14);
  await expect(row.locator('.hl-open')).toBeHidden();
  await expect(row.locator('dialog.code-dialog .hl')).toBeVisible();
  await page.getByRole('separator', { name: 'Resize Condition column' }).focus();
  for (let i = 0; i < 14; i++) await page.keyboard.press('Shift+ArrowLeft');
  await expect(row.locator('.hl-open')).toBeVisible();
});

test('a value of more than three lines is always a summary', async ({ page }) => {
  await page.goto('/admin/alert');
  await widen(page, 20);
  const row = page.locator('tbody tr').nth(1); // three lines: the most that is shown in a cell
  await expect(row.locator('.hl-open')).toBeHidden();
});

for (const scheme of ['dark', 'light']) {
  for (const contrast of ['no-preference', 'more']) {
    test(`the tokens stay readable on a hovered row: ${scheme}, contrast ${contrast}`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: scheme, contrast });
      await page.goto('/admin/alert');
      await widen(page, 14);
      const row = page.locator('tbody tr').first();
      await row.hover();
      await page.waitForTimeout(400); // the row's transition
      const worst = await row.locator('dialog.code-dialog .hl span').evaluateAll((els, src) => {
        const f = new Function('el', `return (${src})(el)`);
        return Math.min(...els.map((el) => f(el)));
      }, ratio.toString());
      expect(worst).toBeGreaterThanOrEqual(contrast === 'more' ? 7 : 4.5);
    });
  }
}

test('is not offered by a card that fits, which shows all of its code', async ({ page }) => {
  await page.goto('/admin/activity');
  const card = page.locator('.panel', { hasText: 'Dashboards' }).locator('.item-card').nth(1); // a short query
  await expect(card.locator('.hl-open')).toBeHidden();
  await expect(card.locator('.hl')).toBeVisible();
});

test('a read-only form keeps the lines of the code', async ({ page }) => {
  await page.goto('/admin/alert/alt_001');
  const code = page.locator('.static .hl');
  expect((await code.innerText()).split('\n').length).toBe(3);
  expect(await code.evaluate((el) => getComputedStyle(el).whiteSpace)).toBe('pre');
});
