<script lang="ts">
    import {untrack} from 'svelte';
    import {postLook, theme} from '../lib/theme.svelte';
    import {withLook} from '../lib/addonurl';
    import type {NavEntry} from '../lib/api';
    import {i18n} from '../lib/i18n.svelte';
    import {addonHref, auth, ensureLegacySid} from '../lib/auth.svelte';
    import {frames, keepFrame, useFrame} from '../lib/frames.svelte';
    import {frontendKey, keepable} from '../lib/framekeep';
    import {navigate, reflect, router} from '../lib/router.svelte';
    import {frameAddress, namesPlace, navParts, sameAddress, shellAddress} from '../lib/navaddress';
    import {watchNavLinks} from '../lib/framelinks';

    // keep_alive: a nav.d drop-in that asks the shell to keep its page loaded (internal/system/nav.go)
    let {entry}: {entry: NavEntry & {keep_alive?: boolean}} = $props();
    // Task 125: an entry the box marks legacy_session gets the session's alias as ?sid=@..@ - an addon
    // that lives by the CCU convention, or a nav.d page under /addons/ while the switch is on; the
    // alias is asked for once and the page waits for it, so the frame loads once, with the URL it keeps.
    const needsAlias = $derived(!!entry.legacy_session && !auth.legacySid);
    $effect(() => {
        if (entry.legacy_session) void ensureLegacySid();
    });
    const href = $derived(addonHref(entry.href, entry.legacy_session));
    // occulited task 230: what follows /nav/<id> - a sub-path, the query, the hash - is the frame's
    // address below the entry's href (lib/navaddress.ts); `explicit` when the shell names a place
    const rest = $derived(navParts(router.path)?.rest ?? '');
    const target = $derived(frameAddress(href, rest, router.search, router.hash));
    const explicit = $derived(namesPlace(rest, router.search, router.hash));
    // B-200: theme= and lang= on the URL as on the settings frame (the embedding contract), read
    // once - a theme or language change reaches the page by message, it does not reload it. The
    // place is read once as well: a later one reaches the loaded frame below, without a reload.
    const url = $derived(withLook(frameAddress(href, untrack(() => rest), untrack(() => router.search), untrack(() => router.hash)), untrack(() => theme.value), untrack(() => i18n.language)));
    const label = $derived(entry.label[i18n.language] ?? entry.label.en ?? entry.id);

    // Task 39: an addon's frontend is kept loaded (lib/frames.svelte.ts) and shown by
    // lib/FrameHost.svelte; this page only hands it over. A nav.d page stays this page's own iframe
    // unless its drop-in asks.
    const keep = $derived(keepable(entry));
    const key = $derived(frontendKey(entry.id));
    const isKept = $derived(frames.list.some((f) => f.key === key));
    // runs again when the kept page is dropped while it shows (its addon changed): a fresh one
    $effect(() => {
        if (!keep || needsAlias) return;
        const k = key;
        if (isKept) {
            untrack(() => useFrame(k));
            return;
        }
        // the page follows its addon (task 88: the addon id, which the route id need not be)
        untrack(() => keepFrame({key: k, src: url, title: label, addon: entry.source === 'addon' ? (entry.addon ?? entry.id) : '', detectBlocked: false}));
    });

    let own = $state<HTMLIFrameElement | null>(null);
    function frameEl(): HTMLIFrameElement | null {
        if (!keep) return own;
        return document.querySelector<HTMLIFrameElement>(`iframe[data-key="${CSS.escape(key)}"]`);
    }
    /** the frame's location, or null before its first page, or for a page of another origin */
    function frameLocation(el: HTMLIFrameElement | null): Location | null {
        try {
            const loc = el?.contentWindow?.location;
            return loc && loc.href !== 'about:blank' ? loc : null;
        } catch {
            return null;
        }
    }

    // occulited task 230: a place named after the frame has loaded - a link to /nav/notify#rule-new
    // while Notify is kept, Back to such an address - goes to the frame without reloading the shell:
    // a new hash is a fragment navigation (no reload), another path or query loads that page. Plain
    // /nav/<id> leaves a kept frame where it is (task 39) - its place is written back below.
    let pending: {target: string; until: number} | null = null;
    $effect(() => {
        const t = target;
        if (!explicit || needsAlias) return;
        untrack(() => {
            const el = frameEl();
            const loc = frameLocation(el);
            if (!el || !loc) return; // not loaded yet: its first load has the place already
            if (sameAddress(loc.href, t)) return;
            const want = new URL(t, location.href);
            pending = {target: t, until: Date.now() + 10_000};
            const here = new URL(loc.href);
            if (sameAddress(here.pathname + here.search, want.pathname + want.search)) loc.replace(here.href.split('#')[0] + want.hash);
            else loc.replace(new URL(withLook(t, theme.value, i18n.language), location.href).href);
        });
    });

    // occulited task 191: the frame's own navigation (its tabs, its hash routes, a pushState) is
    // written into the shell's address without a history entry of its own, so a reload or a
    // bookmark opens the addon where it was and Back walks the frame's history as before. Read
    // twice a second: neither a hash change nor a pushState inside the frame tells the shell.
    $effect(() => {
        if (needsAlias) return;
        const id = entry.id;
        const base = href;
        const tick = () => {
            const loc = frameLocation(frameEl());
            if (!loc || navParts(router.path)?.id !== id) return;
            if (pending) {
                if (Date.now() < pending.until && !sameAddress(loc.href, pending.target)) return; // still on its way
                pending = null;
            }
            const a = shellAddress(id, base, loc);
            if (a) reflect(a);
        };
        const timer = setInterval(tick, 500);
        return () => clearInterval(timer);
    });

    function loaded(e: Event) {
        const win = (e.currentTarget as HTMLIFrameElement).contentWindow;
        postLook(win);
        watchNavLinks(win, navigate);
    }
</script>

<!-- 28.4: no bar above the page; the new-tab link is in the Addons dropdown -->
{#if !keep && !needsAlias}
    <iframe class="ol-frame" data-addon={entry.addon ?? entry.id} src={url} allow="geolocation" title={label} bind:this={own} onload={loaded}></iframe>
{/if}
