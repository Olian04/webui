import { test, expect, watchConsole } from './fixtures.mjs';

// A Code with a Store is edited in a form field: the code editor of an Editor, at the height of Rows lines, and a text box that works as it is without script. What is only read is at most
// Rows lines high and scrolls past them. The demo's ingest form has one, Sink options, which is JSON of six rows.

test.use({ viewport: { width: 1400, height: 1000 } });

const field = (page) => page.locator('.code-field');
const sinks = (page) => page.locator('.field', { has: page.locator('.code-field') });

// restore puts the text back as the demo seeds it, so that the scenarios do not depend on the order they run in.
async function restore(page) {
  await page.goto('/admin/settings');
  const box = page.locator('.code-field textarea.code-text');
  const seed = await box.evaluate((el) => el.defaultValue);
  if (seed.includes('"a": 1')) {
    await box.evaluate((el) => { el.value = '{\n  "stdout": { "format": "json" }\n}\n'; });
    await page.getByRole('button', { name: 'Save' }).click();
  }
}

test.describe('with script off', () => {
  test.use({ javaScriptEnabled: false });

  test('the field is a text box of Rows lines that saves with the form', async ({ page }) => {
    await page.goto('/admin/settings');
    const box = field(page).locator('textarea.code-text');
    await expect(box).toBeVisible();
    expect(await field(page).locator('.code-editor').evaluate((el) => el.getBoundingClientRect().height)).toBe(6 * 20 + 22);
    await box.fill('{\n  "a": 1\n}\n');
    await page.getByRole('button', { name: 'Save' }).click();
    await expect(page.locator('.code-field textarea.code-text')).toHaveValue('{\n  "a": 1\n}\n');
    await restore(page);
  });
});

test.describe('with script on', () => {
  test('Monaco is mounted in the field at the height of Rows lines, and typing is what is saved', async ({ page }) => {
    const problems = watchConsole(page);
    await page.goto('/admin/settings');
    const editor = field(page).locator('.code-editor');
    await expect(editor).toHaveClass(/mounted/);
    expect(await editor.evaluate((el) => el.getBoundingClientRect().height)).toBe(6 * 20 + 22);
    expect(await editor.locator('.view-line').count()).toBeLessThanOrEqual(8); // it scrolls: the seed is longer than six lines

    await editor.locator('.view-lines').click();
    await page.keyboard.press('Control+A');
    await page.keyboard.type('{"a": 1}'); // numbers, and no word: a word that is saved at once raises an error inside Monaco when the saved panel replaces it, which an Editor does too
    await expect(field(page).locator('textarea.code-text')).toHaveValue(/"a": 1/);
    await page.keyboard.press('Control+S'); // as in an Editor, which presses the form's own Save
    await expect(page.locator('.toasts')).toContainText('Saved');
    await page.reload();
    await expect(field(page).locator('textarea.code-text')).toHaveValue(/"a": 1/);
    expect(problems).toEqual([]);
    await restore(page);
  });

  test('an empty required editor says so under the field, and does not throw', async ({ page }) => {
    // The demo's field is not required, since the demo's other forms are posted without it: the page is served as a required one would be.
    await page.route('**/admin/settings', async (route) => {
      const res = await route.fetch();
      await route.fulfill({ response: res, body: (await res.text()).replace('name="f11"', 'name="f11" required') });
    });
    const problems = watchConsole(page);
    await page.goto('/admin/settings');
    await expect(field(page).locator('.code-editor')).toHaveClass(/mounted/);
    await field(page).locator('.view-lines').click();
    await page.keyboard.press('Control+A');
    await page.keyboard.press('Delete');
    await page.getByRole('button', { name: 'Save' }).click();
    await expect(sinks(page).getByRole('alert')).toContainText('required');
    expect(problems).toEqual([]);
    await field(page).locator('.view-lines').click();
    await page.keyboard.type('1'); // typing clears it
    await expect(sinks(page).getByRole('alert')).toHaveCount(0);
  });

  test('an edit in the editor is a change that the form asks about before it is left', async ({ page }) => {
    const asked = [];
    page.on('dialog', async (dialog) => {
      asked.push(dialog.type());
      await dialog.dismiss();
    });
    await page.goto('/admin/settings');
    await expect(field(page).locator('.code-editor')).toHaveClass(/mounted/);
    await field(page).locator('.view-lines').click();
    await page.keyboard.type(' ');
    await page.getByRole('link', { name: 'Overview', exact: true }).click();
    await expect.poll(() => asked).toEqual(['beforeunload']);
  });

  test('Escape then Tab leaves the editor, which holds the Tab key', async ({ page }) => {
    await page.goto('/admin/settings');
    await expect(field(page).locator('.code-editor')).toHaveClass(/mounted/);
    await field(page).locator('.view-lines').click();
    await page.keyboard.press('Escape');
    await page.keyboard.press('Tab');
    expect(await page.evaluate(() => !!document.activeElement.closest('.code-editor'))).toBe(false);
  });
});

test('a long code that is only read is at most the default eight lines high and a short one is not padded', async ({ page }) => {
  await page.goto('/admin/alert/alt_001');
  const code = page.locator('.static .hl').first();
  await expect(code).toBeVisible();
  const lh = await code.evaluate((el) => parseFloat(getComputedStyle(el).lineHeight));
  const short = await code.evaluate((el) => el.getBoundingClientRect().height);
  expect(short).toBeLessThan(8 * lh); // three lines: its own height
  await code.evaluate((el) => { el.textContent = Array.from({ length: 30 }, (_, i) => `line ${i}`).join('\n'); });
  const height = await code.evaluate((el) => el.getBoundingClientRect().height);
  expect(Math.round(height)).toBe(Math.round(8 * lh + 10));
  expect(await code.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
  await code.click(); // the keyboard scrolls what was last pointed at or focused
  await page.keyboard.press('PageDown');
  await expect.poll(() => code.evaluate((el) => el.scrollTop)).toBeGreaterThan(0); // from the keyboard, which the browser scrolls smoothly
});
