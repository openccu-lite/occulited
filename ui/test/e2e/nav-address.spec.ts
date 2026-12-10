import {type Page} from '@playwright/test';
import {expect, test} from './fixtures';

// occulited tasks 230 and 191: what follows /nav/<id> - a sub-path, the query, the hash - is the
// addon frame's address below its href. A link or a reload opens the addon there (230), and the
// frame's own navigation is written back into the shell's address (191), Back and Forward intact.
// The stub's routes probe (/addons/routes-probe*/) has hash links, a pushState and links to other
// addons' views, and counts its loads in sessionStorage. The two frontends belong to installed addons of
// the stub (a kept page of an addon the list does not know is dropped).
async function frontends(page: Page) {
    await page.route('**/api/system/v1/nav', async (r) => {
        const res = await r.fetch();
        const body = (await res.json()) as {entries: object[]};
        body.entries = [...body.entries,
            {id: 'routes', addon: 'mosquitto', label: {de: 'Routes', en: 'Routes'}, href: '/addons/routes-probe/', target: 'iframe', order: 500, source: 'addon'},
            {id: 'routes2', addon: 'hm2mqtt', label: {de: 'Routes 2', en: 'Routes 2'}, href: '/addons/routes-probe2/', target: 'iframe', order: 501, source: 'addon'}];
        return r.fulfill({response: res, json: body});
    });
}
const frame = (page: Page, dir: string) => page.locator(`iframe.ol-kept-frame[data-key$="${dir}"]`);
const frameURL = (page: Page, dir: string) => frame(page, dir).evaluate((f) => {
    const l = (f as HTMLIFrameElement).contentWindow!.location;
    return l.pathname + l.search + l.hash;
});
const loads = (page: Page, dir: string) => page.evaluate((d) => Number(sessionStorage.getItem(`stub.rloads:${d}`) ?? 0), dir);
const shell = (page: Page) => page.evaluate(() => location.pathname + location.search + location.hash);

test('a deep link opens the addon at its sub-path, query and hash', async ({page}) => {
    await frontends(page);
    await page.goto('/nav/routes/rules/new?x=1#/edit?id=3');
    await expect(frame(page, 'routes')).toBeVisible();
    await expect.poll(() => frameURL(page, 'routes')).toMatch(/^\/addons\/routes-probe\/rules\/new\?x=1&theme=\w+&lang=en#\/edit\?id=3$/);
    // the look stays out of the shell's address
    await page.waitForTimeout(700);
    expect(await shell(page)).toBe('/nav/routes/rules/new?x=1#/edit?id=3');
});

test("the frame's navigation is the shell's address: reload and Back keep the view", async ({page}) => {
    await frontends(page);
    await page.goto('/nav/routes');
    const f = frame(page, 'routes').contentFrame();
    await f.locator('#to-b').click();
    await expect.poll(() => shell(page)).toBe('/nav/routes#/b');
    await f.locator('#to-c').click();
    await expect.poll(() => shell(page)).toBe('/nav/routes#/c');
    // Back walks the frame's history, and the shell's address follows
    await page.goBack();
    await expect.poll(() => frameURL(page, 'routes')).toMatch(/#\/b$/);
    await expect.poll(() => shell(page)).toBe('/nav/routes#/b');
    await page.goForward();
    await expect.poll(() => shell(page)).toBe('/nav/routes#/c');
    // a pushState inside the frame: its path below the href
    await f.locator('#push').click();
    await expect.poll(() => shell(page)).toBe('/nav/routes/pushed/page?p=1');
    // a reload opens the addon where it was
    await page.reload();
    await expect.poll(() => frameURL(page, 'routes')).toMatch(/^\/addons\/routes-probe\/pushed\/page\?p=1&theme=\w+&lang=en$/);
    expect(await shell(page)).toBe('/nav/routes/pushed/page?p=1');
});

test("a link in one addon's page opens another addon's view inside the shell, a kept one without a reload", async ({page}) => {
    await frontends(page);
    await page.goto('/nav/routes');
    await expect.poll(() => loads(page, 'routes-probe')).toBe(1);
    await page.evaluate(() => ((window as unknown as {marker: number}).marker = 42));
    await frame(page, 'routes').contentFrame().locator('#to-other').click();
    await expect.poll(() => shell(page)).toBe('/nav/routes2#/from-link');
    await expect.poll(() => frameURL(page, 'routes2')).toMatch(/^\/addons\/routes-probe2\/\?theme=\w+&lang=en#\/from-link$/);
    // the shell did not load again
    expect(await page.evaluate(() => (window as unknown as {marker?: number}).marker)).toBe(42);
    // back to the first addon's view by a link: the kept frame takes the new hash, no reload
    await frame(page, 'routes2').contentFrame().locator('#to-routes').click();
    await expect.poll(() => shell(page)).toBe('/nav/routes#/c');
    await expect.poll(() => frameURL(page, 'routes')).toMatch(/#\/c$/);
    expect(await loads(page, 'routes-probe')).toBe(1);
    expect(await page.evaluate(() => (window as unknown as {marker?: number}).marker)).toBe(42);
    // Back is the other addon again, at its view
    await page.goBack();
    await expect.poll(() => shell(page)).toBe('/nav/routes2#/from-link');
});

test('the menu entry of a kept addon leaves it where it was', async ({page}) => {
    await frontends(page);
    await page.goto('/nav/routes#/b');
    await expect.poll(() => frameURL(page, 'routes')).toMatch(/#\/b$/);
    await page.locator('.ol-nav > a[href="/"]').click();
    await expect(page.getByRole('heading', {level: 1, name: 'Status'})).toBeVisible();
    await page.evaluate(() => {
        history.pushState(null, '', '/nav/routes');
        dispatchEvent(new PopStateEvent('popstate'));
    });
    await expect.poll(() => shell(page)).toBe('/nav/routes#/b');
    expect(await loads(page, 'routes-probe')).toBe(1);
});
