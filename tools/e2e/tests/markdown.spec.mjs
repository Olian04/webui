import { test, expect } from './fixtures.mjs';

// A code block that names a language is coloured by the server, as the page is built: it is in the first paint, and needs no script and no editor.

test.use({ viewport: { width: 1400, height: 900 }, javaScriptEnabled: false });

for (const scheme of ['dark', 'light']) {
  test(`a fenced block is coloured without script, in the ${scheme} scheme`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: scheme });
    await page.goto('/admin/handbook');
    const code = page.locator('.md-code code[class*="language-"]').first();
    await expect(code).toBeVisible();
    const text = await code.evaluate((el) => getComputedStyle(el).color);
    const tokens = await code.locator('span').evaluateAll((els) => els.map((el) => getComputedStyle(el).color));
    expect(tokens.length).toBeGreaterThan(0);
    expect(tokens.some((c) => c !== text)).toBe(true); // a token has a colour of its own
    expect(await page.locator('script[src*="monaco"], #webui-code').count()).toBe(0); // and no editor is linked for it
  });
}

// A visitor who asks for more contrast is given the code colours that are 7:1: a keyword of the same block is not the colour it is otherwise.
test('the code colours change for a visitor who asks for more contrast', async ({ page }) => {
  const keyword = async () => {
    await page.goto('/admin/handbook');
    return page.locator('.md-code code span').evaluateAll((els) => els.map((el) => getComputedStyle(el).color));
  };
  await page.emulateMedia({ colorScheme: 'dark', contrast: 'no-preference' });
  const normal = await keyword();
  await page.emulateMedia({ colorScheme: 'dark', contrast: 'more' });
  const more = await keyword();
  expect(more).not.toEqual(normal);
});
