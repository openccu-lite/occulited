import {describe, expect, it} from 'vitest';
import {frameAddress, namesPlace, navParts, sameAddress, shellAddress} from './navaddress';

// occulited tasks 230 and 191
describe('navaddress', () => {
    it('takes /nav/<id> apart', () => {
        expect(navParts('/nav/logic')).toEqual({id: 'logic', rest: ''});
        expect(navParts('/nav/notify/rules/new')).toEqual({id: 'notify', rest: '/rules/new'});
        expect(navParts('/nav/a%20b/')).toEqual({id: 'a b', rest: '/'});
        expect(navParts('/nav/')).toBeNull();
        expect(navParts('/system/log')).toBeNull();
    });
    it('frames the sub-path, the query and the hash below the href', () => {
        expect(frameAddress('/addons/logic/', '', '', '')).toBe('/addons/logic/');
        expect(frameAddress('/addons/logic/', '', '', '#/variables')).toBe('/addons/logic/#/variables');
        expect(frameAddress('/addons/notify/', '/rules', '?x=1', '#rule-new?id=3')).toBe('/addons/notify/rules?x=1#rule-new?id=3');
        expect(frameAddress('/addons/red', '/ui', '', '')).toBe('/addons/red/ui');
        expect(frameAddress('/addons/x/index.cgi?a=1#top', '', '?b=2', '')).toBe('/addons/x/index.cgi?a=1&b=2#top');
        expect(frameAddress('/addons/x/index.cgi?a=1', '', '?a=9', '#h')).toBe('/addons/x/index.cgi?a=9#h');
    });
    it('says whether the shell names a place', () => {
        expect(namesPlace('', '', '')).toBe(false);
        expect(namesPlace('/', '?', '#')).toBe(false);
        expect(namesPlace('', '', '#/variables')).toBe(true);
        expect(namesPlace('/rules', '', '')).toBe(true);
        expect(namesPlace('', '?x=1', '')).toBe(true);
    });
    it('writes the frame back as the shell address, without what the shell added', () => {
        expect(shellAddress('logic', '/addons/logic/', {pathname: '/addons/logic/', search: '?theme=dark&lang=de', hash: '#/variables'})).toBe('/nav/logic#/variables');
        expect(shellAddress('logic', '/addons/logic/', {pathname: '/addons/logic/', search: '?theme=dark&lang=de', hash: ''})).toBe('/nav/logic');
        expect(shellAddress('notify', '/addons/notify/', {pathname: '/addons/notify/rules', search: '?x=1&sid=@abc@', hash: '#n'})).toBe('/nav/notify/rules?x=1#n');
        expect(shellAddress('red', '/addons/red', {pathname: '/addons/red/', search: '', hash: ''})).toBe('/nav/red');
        expect(shellAddress('x', '/addons/x/index.cgi?a=1', {pathname: '/addons/x/index.cgi', search: '?a=1&b=2', hash: ''})).toBe('/nav/x?b=2');
        expect(shellAddress('logic', '/addons/logic/', {pathname: '/addons/notify/', search: '', hash: ''})).toBeNull();
        expect(shellAddress('logic', '/addons/logic/', {pathname: '/', search: '', hash: ''})).toBeNull();
    });
    it('round-trips', () => {
        for (const [rest, search, hash] of [['', '', '#/a'], ['/b/c', '?q=1', ''], ['', '', '']] as const) {
            const f = frameAddress('/addons/logic/', rest, search, hash);
            const u = new URL(f, 'http://h');
            expect(shellAddress('logic', '/addons/logic/', u)).toBe(`/nav/logic${rest}${search}${hash}`);
        }
    });
    it('compares places, the look and the session left out', () => {
        expect(sameAddress('/addons/logic/?theme=dark&lang=de#/a', '/addons/logic/#/a')).toBe(true);
        expect(sameAddress('/addons/logic/?b=1&a=2', '/addons/logic/?a=2&b=1')).toBe(true);
        expect(sameAddress('/addons/logic/#/a', '/addons/logic/#/b')).toBe(false);
        expect(sameAddress('/addons/logic/#', '/addons/logic/')).toBe(true);
        expect(sameAddress('http://box/addons/logic/x', '/addons/logic/x')).toBe(true);
    });
});
