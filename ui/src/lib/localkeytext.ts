// occulited B-224: the local key card's and the adapter exchange's English API texts, by their codes.
// A refusal (409 local-key) names its reason in detail.reason, with the values its sentence names
// (sgtin, in_use); a switch's failure names the step that failed in error_code. The API's English
// sentence stays for the log, and here only for a code this page does not know yet. Pure, without the
// i18n state (a unit test loads it): the page passes its t().
import {ApiError} from './api';

type T = (key: string, params?: Record<string, string>) => string;

/** detail.reason of a 409 local-key -> the catalogue key of its sentence */
export const REFUSALS: Record<string, string> = {
    busy: 'a switch or the adapter exchange is running',
    'radio-busy': 'a radio connection change or a firmware flash is running',
    'device-keys-busy': "the device keys' apply is running",
    'no-module': 'no HmIP radio module is in use',
    'on-already': 'local key mode is on already',
    'exchange-id': 'hmip_address.conf carries accesspoint.exchange.id: hmipserver would ignore a configured key',
    'network-key': 'the network key is not 32 hexadecimal digits (the example key and all zeros are refused)',
    'backbone-key': 'the backbone key is not 32 hexadecimal digits (the example key and all zeros are refused)',
    mode: 'the mode is neither an entered nor a generated key',
    off: 'local key mode is off',
    'not-sgtin': 'that is not the SGTIN of a radio module',
    'snapshot-missing': 'there is no kept identity of {sgtin}',
    'snapshot-of-switch': '{sgtin} was kept by the switch to local key mode: "Back to eQ-3\'s key server" puts it back',
    'local-key-on': 'local key mode is on: "Back to eQ-3\'s key server" is the way back to a kept identity',
    'module-not-in-use': 'the radio module {sgtin} is not in use ({in_use} is); put it back first',
    'snapshot-empty': 'the kept identity of {sgtin} holds no identity files',
    'snapshot-kept': 'an identity of {sgtin} from before the switch to local key mode is kept; discard it first',
    'no-identity': 'the system holds no identity files of {sgtin}',
    'no-move-back': 'no identity from before a module move is kept',
    'no-choices': 'the kept identity of {sgtin} carries no connection choices',
    'move-local-key': 'local key mode is on: the module is changed on the Interfaces page, no key server is involved',
    'change-unavailable': 'the connection change is not available',
    'not-rejected': 'HmIP-RF is not stopped on a rejected adapter exchange',
    'no-other-identity': "no other module's identity is on the system; there is nothing to move aside",
};

/** error_code of a switch's failure -> the catalogue key of its sentence */
export const FAILURES: Record<string, string> = {
    backup: 'The copy of the identity files failed; nothing was changed.',
    snapshot: 'The identity of the radio module could not be kept aside; nothing was changed.',
    conf: 'hmip_user.conf could not be written.',
    'snapshot-read': 'A file of the kept identity could not be read.',
    restore: "A file could not be put back into HmIP-RF's data directory.",
    'move-aside': "Another module's identity could not be moved aside.",
    'snapshot-remove': 'The restored identity could not be removed from the kept ones.',
    marker: 'The marker of the rejected adapter exchange could not be cleared.',
    restart: 'HmIP-RF did not restart.',
    internal: 'The switch failed.',
};

function params(d: Record<string, unknown> | undefined): Record<string, string> {
    const out: Record<string, string> = {};
    for (const [k, v] of Object.entries(d ?? {})) if (typeof v === 'string') out[k] = v;
    return out;
}

/** A refusal's sentence: by detail.reason where this page knows it, else the API's message. */
export function refusalText(t: T, e: unknown): string {
    if (e instanceof ApiError && e.code === 'local-key' && typeof e.detail?.reason === 'string') {
        const key = REFUSALS[e.detail.reason];
        if (key) return t(key, params(e.detail));
    }
    return (e as Error)?.message ?? String(e);
}

/** A switch's failure: the step's sentence, the English text (with its paths) as the fallback. */
export function failureText(t: T, code: string | undefined, fallback: string): string {
    const key = code ? FAILURES[code] : undefined;
    return key ? t(key) : fallback;
}
