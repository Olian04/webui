import { test, expect, watchConsole } from './fixtures.mjs';

// A grammar that is registered and does not tokenise draws plain text and fails nothing else, so each editor of the page is asked
// for what it drew: more than one token colour, and a keyword that is not the colour of the text.

test.use({ viewport: { width: 1400, height: 2600 } });

const titles = ['TOML', 'Diff', 'Makefile', 'Nginx', 'HTTP', 'TeX', 'Haskell', 'Terraform, highlighted as HCL'];

for (const scheme of ['dark', 'light']) {
  test(`every language with a grammar of its own is highlighted, in the ${scheme} scheme`, async ({ page }) => {
    const problems = watchConsole(page);
    await page.emulateMedia({ colorScheme: scheme });
    await page.goto('/admin/languages');
    const editors = page.locator('[data-code-editor]');
    await expect(editors).toHaveCount(titles.length);
    for (let i = 0; i < titles.length; i++) {
      const editor = editors.nth(i);
      await editor.scrollIntoViewIfNeeded();
      // The grammar is a chunk of its own, loaded when the editor is made, so the colours arrive after the text.
      await expect
        .poll(async () => editor.locator('.view-line span[class*="mtk"]').evaluateAll((els) => new Set(els.map((el) => getComputedStyle(el).color)).size), {
          message: titles[i],
          timeout: 10_000,
        })
        .toBeGreaterThan(2);
    }

    expect(problems).toEqual([]);
  });
}
