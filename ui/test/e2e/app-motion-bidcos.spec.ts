import {type Page} from '@playwright/test';
import {expect, test} from './fixtures';

// occulited task 204: the BidCos motion detectors (HM-Sec-MDIR and its siblings) - their MOTION carries no CONTROL, so
// the tile is chosen by the datapoints: a motion tile with the last motion, the brightness in the sheet.
const REF = 'BidCos-RF.MEQ0000001:1';

async function open(page: Page, baseURL: string, lang: 'en' | 'de' = 'en') {
    await page.addInitScript((l) => localStorage.setItem('ol.language', l), lang);
    await page.context().addCookies([{name: 'stub-app', value: `md-${Math.random().toString(36).slice(2)}`, url: baseURL}, {name: 'stub-hb', value: '1', url: baseURL}]);
    await page.route('**/api/meta/v1/snapshot', async (r) => {
        const res = await r.fetch();
        const json = await res.json();
        json.enums.rooms.tree.push({id: 'hall', name: 'Flur'});
        json.objects[REF] = {name: 'Bewegung Flur', enums: ['rooms/hall'], meta: {}};
        await r.fulfill({response: res, json});
    });
    await page.goto('/app/e/rooms/hall');
    await expect(page.locator('[data-app-tile]')).toHaveCount(1);
    return page.locator(`[data-app-tile="${REF}"]`);
}
async function report(page: Page, key: string, value: unknown) {
    const r = await page.request.post('/api/rpc/v1/json/BidCos-RF', {headers: {'X-Occulite-Request': '1'}, data: [{jsonrpc: '2.0', id: 1, method: 'setValue', params: ['MEQ0000001:1', key, value]}]});
    expect(r.ok()).toBe(true);
}

test('an HM-Sec-MDIR is a motion tile: the last motion on the tile, a motion shown, the brightness in the sheet', async ({page, baseURL}) => {
    const md = await open(page, baseURL!);
    await expect(md).toHaveAttribute('data-app-widget', 'motion');
    await expect(md.locator('[data-app-state]')).toHaveText('No motion');
    await expect(md.locator('.app-tile-dur')).toHaveText('last 14 min ago');
    const before = await md.boundingBox();
    await report(page, 'MOTION', true);
    await expect(md.locator('[data-app-state]')).toHaveText('Motion');
    await expect(md.locator('.app-tile-dur')).toHaveText('for under 1 min');
    expect(await md.boundingBox()).toEqual(before);
    await md.locator('.app-tile-name').click();
    const list = page.locator('.app-sheet dl[data-sheet="readings"]');
    await expect(list.locator('dt')).toHaveText(['Brightness']);
    await expect(list.locator('dd')).toHaveText(['87']);
    await expect(page.locator('.app-sheet dl[data-sheet="all-readings"]')).toHaveCount(0);
});

test('in German', async ({page, baseURL}) => {
    const md = await open(page, baseURL!, 'de');
    await expect(md.locator('[data-app-state]')).toHaveText('Keine Bewegung');
    await expect(md.locator('.app-tile-dur')).toHaveText('zuletzt vor 14 Min');
    await md.locator('.app-tile-name').click();
    await expect(page.locator('.app-sheet dl[data-sheet="readings"] dt')).toHaveText(['Helligkeit']);
});
