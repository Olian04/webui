import { test, expect, watchConsole } from './fixtures.mjs';

// An icon that the app named is an svg that refers to its symbol in the file of icons the app serves. The Go tests say what is in the markup; here it is what a browser makes of it: the file
// is fetched and served as an image, each icon is drawn at the size of its place and in the colour of the text, and nothing is called wrong by the console (a policy that blocks the file
// would say so there).

test('the icons of the sidebar are drawn from the app\'s file of icons, at the size of their place and in the colour of the text', async ({ page }) => {
  const problems = watchConsole(page);
  const sprites = [];
  page.on('response', (r) => {
    if (/\/_webui\/icons\.[0-9a-f]{8}\.svg$/.test(new URL(r.url()).pathname)) sprites.push(r);
  });
  await page.goto('/admin/device');
  const overview = page.getByRole('link', { name: 'Overview' });
  const icon = overview.locator('svg').first();
  await expect(icon).toBeVisible();

  // The place of an icon: 16px wide and 14px high, as the icon font's glyphs were.
  const box = await icon.boundingBox();
  expect(Math.round(box.width)).toBe(16);
  expect(Math.round(box.height)).toBe(14);

  // Its fill is the text's colour, so that it follows the theme as the font's did.
  const colours = await icon.evaluate((el) => ({ fill: getComputedStyle(el).fill, text: getComputedStyle(el).color }));
  expect(colours.fill).toBe(colours.text);

  // The file is asked for by the head (a preload) and found again by the icons, in the browser's cache: served as an image, and every entry with an icon draws from it.
  expect(sprites.length).toBeGreaterThan(0);
  expect(sprites.length).toBeLessThanOrEqual(2);
  for (const sprite of sprites) {
    expect(sprite.status()).toBe(200);
    expect(sprite.headers()['content-type']).toBe('image/svg+xml');
  }
  expect(await page.locator('#sidebar svg use').count()).toBeGreaterThan(5);
  expect(problems).toEqual([]);
});

test.describe('with a dark system', () => {
  test.use({ colorScheme: 'dark' });
  test('the same icon is drawn in the dark theme in the text colour of that theme', async ({ page }) => {
    await page.goto('/admin/device');
    const icon = page.getByRole('link', { name: 'Overview' }).locator('svg').first();
    await expect(icon).toBeVisible();
    const colours = await icon.evaluate((el) => ({ fill: getComputedStyle(el).fill, text: getComputedStyle(el).color }));
    expect(colours.fill).toBe(colours.text);
    expect(colours.text).not.toBe('rgb(36, 41, 46)'); // not the light theme's text
  });
});

test('the page is usable while the file of icons is still coming, and has its icons when it has come', async ({ page }) => {
  await page.route(/\/_webui\/icons\.[0-9a-f]{8}\.svg$/, async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 800));
    await route.continue();
  });
  await page.goto('/admin/device');
  await expect(page.getByRole('link', { name: 'Overview' })).toBeVisible(); // the entry is there, with its label, before its icon
  await expect(page.getByRole('link', { name: 'Overview' }).locator('svg').first()).toBeVisible();
});

// The head asks for the file of icons, and the icons that the page meets while it is read ask for it too. On a slow link the first request has not finished when the icons ask, so this is what
// says whether the file is downloaded once or twice. (The network is slowed in the browser: a route that holds the answer would turn the cache off, and with it what is being asked.)
test('on a slow link the file of icons is downloaded once, though the head and every icon ask for it', async ({ page, browserName }) => {
  test.skip(browserName !== 'chromium', 'the conditions are set through the Chrome protocol');
  const client = await page.context().newCDPSession(page);
  await client.send('Network.enable');
  await client.send('Network.emulateNetworkConditions', { offline: false, latency: 700, downloadThroughput: -1, uploadThroughput: -1 });
  await page.goto('/admin/device', { waitUntil: 'load' });
  await expect(page.getByRole('link', { name: 'Overview' }).locator('svg').first()).toBeVisible();
  const transfers = await page.evaluate(() =>
    performance
      .getEntriesByType('resource')
      .filter((e) => /\/_webui\/icons\.[0-9a-f]{8}\.svg$/.test(new URL(e.name).pathname))
      .map((e) => ({ transfer: e.transferSize, started: Math.round(e.startTime), duration: Math.round(e.duration) }))
  );
  console.log(JSON.stringify(transfers));
  expect(transfers.filter((t) => t.transfer > 0).length).toBe(1);
});
