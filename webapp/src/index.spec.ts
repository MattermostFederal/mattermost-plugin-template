import {expect, test} from '@playwright/test';
import manifest from 'manifest';
import type React from 'react';

type Registered = {id: string; plugin: {initialize(registry: unknown, store?: unknown): Promise<void>}};

const registered: Registered[] = [];
const alerts: string[] = [];

(globalThis as unknown as {window: unknown}).window = {
    registerPlugin: (id: string, plugin: Registered['plugin']) => registered.push({id, plugin}),
    alert: (message: string) => alerts.push(message),
};

const realFetch = globalThis.fetch;

test.afterEach(() => {
    globalThis.fetch = realFetch;
    alerts.length = 0;
});

async function loadPlugin() {
    const module = await import('./index');
    return module;
}

test.describe('plugin entry point', () => {
    test('registers itself under the manifest id', async () => {
        await loadPlugin();
        expect(registered).toHaveLength(1);
        expect(registered[0].id).toBe(manifest.id);
    });

    test('initialize registers the channel header button, DocsBanner setting, and App Bar docs panel', async () => {
        const {sayHello} = await loadPlugin();
        const headerCalls: unknown[][] = [];
        const settingCalls: unknown[][] = [];
        const rhsCalls: unknown[][] = [];
        const appBarCalls: unknown[][] = [];
        const dispatched: unknown[] = [];
        const toggleAction = {type: 'TOGGLE_RHS'};
        await registered[0].plugin.initialize({
            registerAdminConsoleCustomSetting: (...args: unknown[]) => settingCalls.push(args),
            registerRightHandSidebarComponent: (...args: unknown[]) => {
                rhsCalls.push(args);
                return {toggleRHSPlugin: toggleAction};
            },
            registerAppBarComponent: (...args: unknown[]) => appBarCalls.push(args),
            registerChannelHeaderButtonAction: (...args: unknown[]) => headerCalls.push(args),
        }, {
            dispatch: (action: unknown) => dispatched.push(action),
        });

        expect(headerCalls).toHaveLength(1);
        const [icon, action, dropdownText, tooltip] = headerCalls[0] as [React.ReactElement, unknown, string, string];
        expect((icon.type as {name: string}).name).toBe('HeaderIcon');
        expect(action).toBe(sayHello);
        expect(dropdownText).toBe('Plugin Template');
        expect(tooltip).toBe('Plugin Template');

        expect(settingCalls).toHaveLength(1);
        const [settingKey, component, options] = settingCalls[0] as [string, {name?: string}, {showTitle?: boolean}];
        expect(settingKey).toBe('DocsBanner');
        expect(component.name).toBe('DocsBanner');
        expect(options).toEqual({showTitle: false});

        expect(rhsCalls).toHaveLength(1);
        const [rhsComponent, rhsTitle] = rhsCalls[0] as [{name?: string}, string];
        expect(rhsComponent.name).toBe('DocsPanel');
        expect(rhsTitle).toBe(`${manifest.name} Docs`);

        expect(appBarCalls).toHaveLength(1);
        const [iconUrl, appBarAction, appBarTooltip, productIds] = appBarCalls[0] as [
            string,
            () => void,
            string,
            unknown,
        ];
        expect(iconUrl).toBe(`/plugins/${manifest.id}/public/app-bar-icon.svg`);
        expect(appBarTooltip).toBe(`${manifest.name} Docs`);
        expect(productIds).toBeNull();
        appBarAction();
        expect(dispatched).toEqual([toggleAction]);
    });

    test('sayHello shows the greeting the server returns', async () => {
        const {sayHello} = await loadPlugin();
        globalThis.fetch = (async () => new Response(JSON.stringify({message: 'Hello, @alice, from Plugin Template!'}))) as typeof fetch;

        await sayHello();

        expect(alerts).toEqual(['Hello, @alice, from Plugin Template!']);
    });

    test('sayHello shows the refusal when the server says no', async () => {
        const {sayHello} = await loadPlugin();
        globalThis.fetch = (async () => new Response(JSON.stringify({error: 'Sign in to Mattermost first.'}), {status: 401})) as typeof fetch;

        await sayHello();

        expect(alerts).toEqual(['Sign in to Mattermost first.']);
    });

    test('sayHello shows a non-Error rejection as text', async () => {
        const {sayHello} = await loadPlugin();
        globalThis.fetch = (async () => {
            // eslint-disable-next-line no-throw-literal
            throw 'offline';
        }) as typeof fetch;

        await sayHello();

        expect(alerts).toEqual(['offline']);
    });
});
