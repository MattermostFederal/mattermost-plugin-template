import {expect, test} from '@playwright/test';
import manifest from 'manifest';

import {fetchHello} from './client';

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

test.afterEach(() => {
    globalThis.fetch = realFetch;
});

test.describe('fetchHello', () => {
    test('calls the hello route with the session cookie and returns the message', async () => {
        const calls = stubFetch(200, JSON.stringify({message: 'Hello, @alice, from Plugin Template!'}));

        await expect(fetchHello()).resolves.toBe('Hello, @alice, from Plugin Template!');
        expect(calls).toHaveLength(1);
        expect(calls[0].url).toBe(`/plugins/${manifest.id}/api/v1/hello`);
        expect(calls[0].init?.method).toBe('GET');
        expect(calls[0].init?.credentials).toBe('same-origin');
        expect(calls[0].init?.headers).toEqual({'X-Requested-With': 'XMLHttpRequest'});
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

        await expect(fetchHello()).rejects.toThrow('The server answered with status 200.');
    });

    test('a network failure propagates', async () => {
        stubFetch(0, () => {
            throw new TypeError('Failed to fetch');
        });

        await expect(fetchHello()).rejects.toThrow('Failed to fetch');
    });
});
