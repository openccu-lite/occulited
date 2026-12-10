// occulited task 230: a link in an addon's page to another addon's view - `/nav/notify#rule-new` - opens
// it inside the shell, without loading the shell again and never as a second shell inside the frame.
// The shell watches the clicks of every same-origin frame it shows; a link the page handled itself
// (defaultPrevented), one with a modifier key, or one for a new tab is left alone.

const WATCHED = '__olNavLinks';

/** Watches the frame's document for clicks on `/nav/…` links and hands them to go. */
export function watchNavLinks(win: Window | null | undefined, go: (path: string) => void): void {
    let doc: Document;
    try {
        if (!win) return;
        doc = win.document;
    } catch {
        return; // another origin: its links are its own
    }
    const d = doc as Document & {[WATCHED]?: boolean};
    if (d[WATCHED]) return;
    d[WATCHED] = true;
    doc.addEventListener('click', (e) => {
        if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
        const a = (e.target as Element | null)?.closest?.('a[href]') as HTMLAnchorElement | null;
        if (!a || (a.target && !['_self', '_top', '_parent'].includes(a.target))) return;
        const url = new URL(a.href, win!.location.href);
        if (url.origin !== location.origin || !url.pathname.startsWith('/nav/')) return;
        e.preventDefault();
        go(url.pathname + url.search + url.hash);
    });
}
