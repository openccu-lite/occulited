import {expect, test} from '@playwright/test';

// occulited task 235: an addon's page in the shell's frame may use the camera (lite-addon-devices'
// QR scan). The shell sends Permissions-Policy camera=(self) and its frames carry allow="geolocation"
// only: camera's default allowlist is 'self', so a same-origin addon frame inherits it - tried in
// Chromium, Firefox and WebKit (the item's notes). This keeps it so in the shell itself: a frame of
// /nav/<id> gets a stream from the fake camera, and a change to the frames' allow attribute or the
// policy that took the camera away fails here.
test.use({launchOptions: {args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream']}});

test('an addon frame gets the camera', async ({page, baseURL}) => {
    await page.context().grantPermissions(['camera'], {origin: baseURL});
    await page.goto('/nav/red');
    const frame = page.locator('iframe.ol-kept-frame[src^="/addons/red/"]');
    await expect(frame).toBeVisible();
    await expect(frame).toHaveAttribute('allow', 'geolocation');
    const handle = await frame.elementHandle();
    const inner = await handle!.contentFrame();
    await inner!.waitForLoadState();
    const got = await inner!.evaluate(async () => {
        try {
            const s = await navigator.mediaDevices.getUserMedia({video: true});
            const n = s.getVideoTracks().length;
            s.getTracks().forEach((t) => t.stop());
            return `ok ${n}`;
        } catch (e) {
            return `refused ${(e as Error).name}`;
        }
    });
    expect(got).toBe('ok 1');
});
