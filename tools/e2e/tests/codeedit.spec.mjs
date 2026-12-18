import { test, expect, watchConsole } from './fixtures.mjs';

// A Code with a Store is edited in a form field: the code editor of an Editor, at the height of Rows lines, and a text box that works as it is without script. What is only read is at most
// Rows lines high and scrolls past them. The demo's ingest form has one, Sink options, which is JSON of six rows.

test.use({ viewport: { width: 1400, height: 1000 } });

const field = (page) => page.locator('.code-field');
const sinks = (page) => page.locator('.field', { has: page.locator('.code-field') });

// restore puts the text back as the demo seeds it, so that the scenarios do not depend on the order they run in.
// known is what Monaco raises when it is torn down while a lookup of the word under the cursor is running, which a save right after typing does (an Editor does too: bead webui-kzf). It is
// left out of what a scenario holds to be an error, and only this one, so that anything else still fails; remove it when the bead is fixed.
const known = (problems) => problems.filter((p) => !p.includes('Token length and text length do not match'));

async function restore(page) {
  await page.goto('/admin/settings');
  const box = page.locator('.code-field textarea.code-text');
  const seed = await box.evaluate((el) => el.defaultValue);
  if (!seed.includes('"retry"')) { // not the demo's own text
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
    await page.keyboard.type('{"a": 1}'); 
    await expect(field(page).locator('textarea.code-text')).toHaveValue(/"a": 1/);
    await page.keyboard.press('Control+S'); // as in an Editor, which presses the form's own Save
    await expect(page.locator('.toasts')).toContainText('Saved');
    await page.reload();
    await expect(field(page).locator('textarea.code-text')).toHaveValue(/"a": 1/);
    expect(known(problems)).toEqual([]);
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

test('code that is read follows the cell\'s rule: whole when it fits, the summary when it is taller than Rows, never a scrollbar', async ({ page }) => {
  await page.goto('/admin/alert/alt_001');
  const box = page.locator('.static .hl-box').first();
  await expect(box.locator('.hl-open')).toBeHidden(); // three lines fit in Rows
  await expect(box.locator('dialog.code-dialog')).toBeVisible();
  expect(await box.evaluate((el) => el.getBoundingClientRect().width)).toBeGreaterThan(100); // the container has the width of the field
  // the server counts the lines; make it count 30
  await box.locator('.hl-state').evaluate((el) => el.style.setProperty('--rows', '30'));
  await expect(box.locator('.hl-open')).toBeVisible();
  await expect(box.locator('dialog.code-dialog')).toBeHidden();
  await box.locator('.hl-state').evaluate((el) => el.style.setProperty('--rows', '2'));
  await expect(box.locator('.hl-open')).toBeHidden();
  expect(await box.locator('.hl').evaluate((el) => el.scrollWidth <= el.clientWidth + 1 && el.scrollHeight <= el.clientHeight + 1)).toBe(true);
});

// ------------------------------------------------------------------ full screen

const viewport = { width: 1400, height: 1000 };

for (const js of [false, true]) {
  test.describe(`the dialogs of code, with script ${js ? 'on' : 'off'}`, () => {
    test.use({ javaScriptEnabled: js });

    test('code that is only read opens in the dialog of a table cell, whole, and Close gives the focus back', async ({ page }) => {
      await page.goto('/admin/alert/alt_001');
      await page.locator('.static .hl-state').first().evaluate((el) => el.style.setProperty('--rows', '30')); // the server counts the lines
      const button = page.locator('.static .hl-open').first();
      const dialog = page.locator('.static dialog.code-dialog').first();
      await expect(dialog.locator('.preview-name')).toBeHidden(); // in its place the dialog has no name and no Close
      await button.click();
      await expect(dialog).toBeVisible();
      expect(await dialog.evaluate((el) => el.matches(':modal'))).toBe(true);
      expect(await dialog.evaluate((el) => el.classList.contains('preview-dialog'))).toBe(true);
      await expect(dialog.locator('.preview-name')).toBeVisible();
      const box = await dialog.boundingBox();
      expect(box.width).toBeLessThan(viewport.width - 32 + 1);
      expect(box.height).toBeLessThan(viewport.height - 32 + 1);
      await dialog.getByRole('button', { name: 'Close' }).click();
      await expect(dialog.locator('.preview-name')).toBeHidden();
      await expect(button).toBeFocused();
    });

    test('the editor opens in a large modal, and the form is saved from it', async ({ page }) => {
      await page.goto('/admin/settings');
      const dialog = page.locator('dialog.code-full').last();
      await page.locator('.code-expand').last().click();
      await expect(dialog).toBeVisible();
      // the dialog fades in from nothing, and a box that is read in its first frame can still be empty: wait for it to be the size of the modal
      await expect.poll(async () => (await dialog.locator('.code-editor').boundingBox()).height).toBeGreaterThan(viewport.height - 32 - 100); // the modal less the bar
      if (js) {
        await expect(dialog.locator('.code-editor')).toHaveClass(/mounted/);
        await dialog.locator('.view-lines').click();
        await page.keyboard.press('Control+A');
        await page.keyboard.type('{"b": 2}');
        await page.keyboard.press('Control+S'); // presses Save, which is behind the modal: the save closes it first
      } else {
        await dialog.locator('textarea.code-text').fill('{"b": 2}');
        await page.evaluate(() => document.querySelector('form[data-view-form] [type=submit]').click());
      }
      await expect(page.locator('dialog.code-full[open]')).toHaveCount(0);
      await page.reload();
      await expect(page.locator('textarea.code-text')).toHaveValue(/"b": 2/); // Monaco closes the brackets and quotes that are typed
      await restore(page);
    });
  });
}

test('an empty required editor that is saved from full screen closes it and says so in the field', async ({ page }) => {
  await page.route('**/admin/settings', async (route) => {
    const res = await route.fetch();
    await route.fulfill({ response: res, body: (await res.text()).replace('name="f11"', 'name="f11" required') });
  });
  const problems = watchConsole(page);
  await page.goto('/admin/settings');
  await page.locator('.code-expand').last().click();
  const dialog = page.locator('dialog.code-full').last();
  await expect(dialog.locator('.code-editor')).toHaveClass(/mounted/);
  await dialog.locator('.view-lines').click();
  await page.keyboard.press('Control+A');
  await page.keyboard.press('Delete');
  await page.keyboard.press('Control+S');
  await expect(page.locator('dialog.code-full[open]')).toHaveCount(0);
  await expect(sinks(page).getByRole('alert')).toContainText('required');
  expect(problems).toEqual([]);
});

test('Monaco draws its own scrollbar, in the colours of its own theme', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'dark' });
  await page.goto('/admin/settings');
  const slider = field(page).locator('.scrollbar.vertical .slider');
  await expect(slider).toBeVisible();
  expect(await slider.evaluate((el) => getComputedStyle(el).backgroundColor)).toBe('rgba(121, 121, 121, 0.4)'); // Monaco's dark slider
});

test("Monaco's scrollbar thumb has nothing of the switch's: no knob and no pill", async ({ page }) => {
  await page.goto('/admin/settings');
  const slider = field(page).locator('.scrollbar.vertical .slider');
  await expect(slider).toBeVisible();
  expect(await slider.evaluate((el) => getComputedStyle(el, '::before').content)).toBe('none');
  expect(await slider.evaluate((el) => getComputedStyle(el).cursor)).not.toBe('pointer');
});

// ------------------------------------------------------------------ Rows is the least, and a form that is taller than its fields gives the rest

for (const js of [false, true]) {
  test.describe(`a form taller than its fields, with script ${js ? 'on' : 'off'}`, () => {
    test.use({ javaScriptEnabled: js });

    test('the editor is Rows lines at least, takes the height that is left, and the foot stays at the bottom', async ({ page }) => {
      await page.goto('/admin/settings');
      const panel = sinks(page).locator('xpath=ancestor::div[contains(concat(" ",normalize-space(@class)," ")," panel ")][1]');
      const editor = field(page).locator('.code-editor');
      const alone = await editor.evaluate((el) => el.getBoundingClientRect().height);
      expect(alone).toBe(6 * 20 + 22);
      const height = await panel.evaluate((el) => el.getBoundingClientRect().height);
      // the page has one panel and nothing beside it: put it in a row of columns with a taller one beside it, as an app would
      await panel.evaluate((el, h) => {
        const row = document.createElement('div');
        row.className = 'columns';
        const a = document.createElement('div');
        a.className = 'col';
        const b = document.createElement('div');
        b.className = 'col';
        b.innerHTML = `<div style="height:${h + 400}px"></div>`; // a column with nothing in it is not one
        el.replaceWith(row);
        a.append(el);
        row.append(a, b);
      }, height);
      await expect.poll(() => editor.evaluate((el) => el.getBoundingClientRect().height)).toBeGreaterThan(alone + 350);
      const foot = await panel.locator('.panel-foot').boundingBox();
      const box = await panel.boundingBox();
      expect(Math.round(foot.y + foot.height)).toBeGreaterThanOrEqual(Math.round(box.y + box.height) - 2);
      if (js) await expect.poll(() => editor.locator('.monaco-editor').evaluate((el) => el.getBoundingClientRect().height)).toBeGreaterThan(alone + 340);
      else expect(await editor.locator('textarea.code-text').evaluate((el) => el.getBoundingClientRect().height)).toBeGreaterThan(alone + 340);
    });
  });
}

// Code in a card, an item or a field is drawn by the table cell's rule: whole when it fits, else the summary and a button, and never a scrollbar.
for (const [what, url] of [['a list item', '/admin/activity'], ['a read-only field', '/admin/alert/alt_001']]) {
  test(`code in ${what} has no scrollbar and the width of its place`, async ({ page }) => {
    await page.goto(url);
    const box = page.locator('.hl-box').first();
    await expect(box).toBeVisible();
    expect(await box.evaluate((el) => el.getBoundingClientRect().width)).toBeGreaterThan(100);
    for (const code of await page.locator('.hl').all()) {
      if (!await code.isVisible()) continue;
      expect(await code.evaluate((el) => el.scrollWidth <= el.clientWidth + 1 && el.scrollHeight <= el.clientHeight + 1)).toBe(true);
    }
  });
}

test('in a card a query that is wider than the card is the summary with no scrollbar, and its button opens the cell\'s dialog', async ({ page }) => {
  await page.goto('/admin/activity');
  const cards = page.locator('.panel', { hasText: 'Dashboards' }).locator('.item-card');
  await expect(cards.first()).toBeVisible();
  const first = cards.first();
  const open = first.locator('.hl-open');
  await expect(open).toBeVisible(); // the long query
  const card = await first.boundingBox();
  const b = await open.boundingBox();
  expect(b.x + b.width).toBeLessThanOrEqual(card.x + card.width + 0.5);
  await open.click();
  const dialog = first.locator('dialog.code-dialog');
  await expect(dialog).toBeVisible();
  expect(await dialog.evaluate((el) => el.matches(':modal'))).toBe(true);
  await dialog.getByRole('button', { name: 'Close' }).click();
  await expect(open).toBeFocused();
  // a short query is drawn whole, with no button (the second card's)
  const last = cards.nth(1);
  await expect(last.locator('.hl-open')).toBeHidden();
  // the fact after the code has no dot of its own: it starts a line
  await expect(first.locator('.item-fact:has(.hl) + .item-fact > .item-sep')).toBeHidden();
});
