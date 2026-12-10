// occulited tasks 230 and 191: an addon frame's inner address in the shell's own. What follows
// `/nav/<id>` - a sub-path, the query and the hash - is the frame's address below its entry's href:
// `/nav/logic#/variables` frames `/addons/logic/#/variables`, `/nav/notify/rules?x=1` frames
// `/addons/notify/rules?x=1`. A link to such an address opens that view (task 230), and the frame's
// own navigation is written back into the shell's address, so a reload or a bookmark opens the
// addon where it was (task 191). Pure, without the router: the unit tests load it.

/** the query parameters the shell adds to a frame's URL on its own: the look and the legacy session */
const SHELL_PARAMS = new Set(['theme', 'lang', 'sid']);

const ORIGIN = 'http://shell.invalid';

/** `/nav/<id>[/<rest>]`: the entry's id (decoded) and the rest of the path as it stands ('' or `/…`). */
export function navParts(path: string): {id: string; rest: string} | null {
    const m = /^\/nav\/([^/]+)(\/.*)?$/.exec(path);
    if (!m) return null;
    try {
        return {id: decodeURIComponent(m[1]!), rest: m[2] ?? ''};
    } catch {
        return null;
    }
}

function hrefParts(href: string): URL {
    return new URL(href, ORIGIN + '/');
}

/** the directory an entry's frame lives under: its href's path, ending in a slash */
function baseDir(href: string): string {
    const p = hrefParts(href).pathname;
    return p.endsWith('/') ? p : p + '/';
}

/**
 * The frame's address for the shell's `/nav/<id>` address: the entry's href with the sub-path below
 * it, the href's query with the shell's on top, and the shell's hash (else the href's). Without the
 * look - withLook adds that for a first load.
 */
export function frameAddress(href: string, rest: string, search: string, hash: string): string {
    const u = hrefParts(href);
    let path = u.pathname;
    if (rest && rest !== '/') path = baseDir(href) + rest.replace(/^\//, '');
    else if (rest === '/') path = baseDir(href);
    const q = new URLSearchParams(u.search);
    for (const [k, v] of new URLSearchParams(search)) q.set(k, v);
    const qs = q.toString();
    const h = hash && hash !== '#' ? hash : u.hash;
    const abs = /^[a-z][a-z0-9+.-]*:/i.test(href) && u.origin !== ORIGIN ? u.origin : '';
    return `${abs}${path}${qs ? `?${qs}` : ''}${h}`;
}

/** Whether the shell's address names a place in the frame at all (more than `/nav/<id>`). */
export function namesPlace(rest: string, search: string, hash: string): boolean {
    return (rest !== '' && rest !== '/') || search.replace(/^\?/, '') !== '' || (hash !== '' && hash !== '#');
}

/**
 * The shell's address for the frame's location, or null when the frame has left its entry's
 * directory (another addon, the shell's own page): `/nav/<id>`, the sub-path below the href, the
 * frame's query without what the shell added (theme, lang, sid) and without the href's own
 * parameters, and the hash.
 */
export function shellAddress(id: string, href: string, loc: {pathname: string; search: string; hash: string}): string | null {
    const u = hrefParts(href);
    const dir = baseDir(href);
    let rest: string;
    if (loc.pathname === u.pathname || loc.pathname === dir || loc.pathname + '/' === dir) rest = '';
    else if (loc.pathname.startsWith(dir)) rest = '/' + loc.pathname.slice(dir.length);
    else return null;
    const own = new URLSearchParams(u.search);
    const q = new URLSearchParams();
    for (const [k, v] of new URLSearchParams(loc.search)) {
        if (SHELL_PARAMS.has(k) || own.get(k) === v) continue;
        q.append(k, v);
    }
    const qs = q.toString();
    const hash = loc.hash === '#' ? '' : loc.hash;
    return `/nav/${encodeURIComponent(id)}${rest}${qs ? `?${qs}` : ''}${hash}`;
}

/** Two frame addresses name the same place: path, query (the shell's own parameters left out, in any order) and hash. */
export function sameAddress(a: string, b: string): boolean {
    const norm = (s: string) => {
        const u = new URL(s, ORIGIN + '/');
        const q = [...new URLSearchParams(u.search)].filter(([k]) => !SHELL_PARAMS.has(k)).map(([k, v]) => `${k}=${v}`).sort();
        return `${u.pathname}?${q.join('&')}${u.hash === '#' ? '' : u.hash}`;
    };
    return norm(a) === norm(b);
}
