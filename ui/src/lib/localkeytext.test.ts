import {describe, expect, it} from 'vitest';
import {ApiError} from './api';
import {FAILURES, REFUSALS, failureText, refusalText} from './localkeytext';
// the catalogue as text, as ids.test.ts reads it: the i18n module itself needs the Svelte runtime
import catalogue from './i18n.svelte.ts?raw';

/** a t() that fills the values into the key, so the test sees which sentence was chosen */
const t = (key: string, params?: Record<string, string>) => key.replace(/\{(\w+)\}/g, (_, k: string) => params?.[k] ?? `{${k}}`);

describe('localkeytext (B-224)', () => {
    it('has a German sentence for every code', () => {
        for (const key of [...Object.values(REFUSALS), ...Object.values(FAILURES)]) {
            const quoted = key.includes("'") ? (catalogue.includes(`"${key}": {de: '`) || catalogue.includes(`'${key.replaceAll("'", "\\'")}': {de: '`)) : catalogue.includes(`'${key}': {de: '`);
            expect(quoted, key).toBe(true);
        }
    });
    it('translates a refusal with its values, the API text for an unknown code', () => {
        const e = new ApiError(409, 'local-key', 'the module A is not in use (B is); put it back first', {reason: 'module-not-in-use', sgtin: 'A', in_use: 'B'});
        expect(refusalText(t, e)).toBe('the radio module A is not in use (B is); put it back first');
        expect(refusalText(t, new ApiError(409, 'local-key', 'something new', {reason: 'later'}))).toBe('something new');
        expect(refusalText(t, new ApiError(400, 'hostname', 'typed wrong'))).toBe('typed wrong');
        expect(refusalText(t, new Error('network'))).toBe('network');
    });
    it('names the failed step, the English text without a known code', () => {
        expect(failureText(t, 'restart', 'restarting hmipserver: exit 1')).toBe('HmIP-RF did not restart.');
        expect(failureText(t, undefined, 'restarting hmipserver: exit 1')).toBe('restarting hmipserver: exit 1');
        expect(failureText(t, 'later', 'x')).toBe('x');
    });
});
