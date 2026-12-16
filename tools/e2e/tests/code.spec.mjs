import { test, expect } from './fixtures.mjs';

// A Code column is coloured by the server: its colours are in the first paint, need no script, and stay readable on the row the pointer is over.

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
