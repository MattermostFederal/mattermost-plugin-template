import {expect, test} from '@playwright/test';
import manifest from 'manifest';

import {apiFetch, csrfToken, fetchHello} from './client';

type Call = {url: string; init?: RequestInit};

function stubFetch(status: number, body: string | (() => never)): Call[] {
    const calls: Call[] = [];
    globalThis.fetch = (async (url: string, init?: RequestInit) => {
        calls.push({url, init});
        if (typeof body === 'function') {
            body();
        }
        return new Response(body as string, {status});
    }) as typeof fetch;
    return calls;
}

const realFetch = globalThis.fetch;

function setCookie(cookie: string | undefined) {
    if (cookie === undefined) {
        delete (globalThis as {document?: unknown}).document;
        return;
    }
    (globalThis as {document?: unknown}).document = {cookie};
}

test.afterEach(() => {
    globalThis.fetch = realFetch;
    setCookie(undefined);
});

test.describe('csrfToken', () => {
    test('reads and decodes the MMCSRF cookie', () => {
        setCookie('MMUSERID=u1; MMCSRF=tok%2Ben; MMAUTHTOKEN=x');
        expect(csrfToken()).toBe('tok+en');
    });

    test('is empty without the cookie', () => {
        setCookie('MMUSERID=u1');
        expect(csrfToken()).toBe('');
    });

    test('is empty outside a browser', () => {
        expect(csrfToken()).toBe('');
    });
});

test.describe('apiFetch', () => {
    test('sends the CSRF token on every request so writes keep the caller under strict CSRF enforcement', async () => {
        setCookie('MMCSRF=tok');
        const calls = stubFetch(200, '{}');

        await apiFetch('POST', '/thing', {name: 'x'});

        expect(calls[0].url).toBe(`/plugins/${manifest.id}/api/v1/thing`);
        expect(calls[0].init?.method).toBe('POST');
        expect(calls[0].init?.headers).toEqual({
            'X-CSRF-Token': 'tok',
            'X-Requested-With': 'XMLHttpRequest',
            'Content-Type': 'application/json',
        });
        expect(calls[0].init?.body).toBe('{"name":"x"}');
    });
});

test.describe('fetchHello', () => {
    test('calls the hello route with the session cookie and returns the message', async () => {
        const calls = stubFetch(200, JSON.stringify({message: 'Hello, @alice, from Plugin Template!'}));

        await expect(fetchHello()).resolves.toBe('Hello, @alice, from Plugin Template!');
        expect(calls).toHaveLength(1);
        expect(calls[0].url).toBe(`/plugins/${manifest.id}/api/v1/hello`);
        expect(calls[0].init?.method).toBe('GET');
        expect(calls[0].init?.credentials).toBe('same-origin');
        expect(calls[0].init?.headers).toEqual({'X-CSRF-Token': '', 'X-Requested-With': 'XMLHttpRequest'});
        expect(calls[0].init?.body).toBeUndefined();
    });

    test('a refusal surfaces the server error text', async () => {
        stubFetch(403, JSON.stringify({error: 'Only active users can do this.'}));

        await expect(fetchHello()).rejects.toThrow('Only active users can do this.');
    });

    test('an error without a JSON body reports the status', async () => {
        stubFetch(502, '<html>Bad gateway</html>');

        await expect(fetchHello()).rejects.toThrow('The server answered with status 502.');
    });

    test('a success without a message is treated as an error', async () => {
        stubFetch(200, '{}');

        await expect(fetchHello()).rejects.toThrow('The server answered without a message.');
    });

    test('a network failure propagates', async () => {
        stubFetch(0, () => {
            throw new TypeError('Failed to fetch');
        });

        await expect(fetchHello()).rejects.toThrow('Failed to fetch');
    });
});
