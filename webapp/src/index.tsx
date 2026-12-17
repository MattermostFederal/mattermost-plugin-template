import manifest from 'manifest';
import React from 'react';
import type {AnyAction, Store} from 'redux';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {fetchHello} from './client';
import {DocsPanel} from './components/rhs/DocsPanel';
import {DOCS_TITLE, PLUGIN_BASE} from './docs';
import {DocsBanner} from './DocsBanner';
import {HeaderIcon} from './HeaderIcon';

export async function sayHello() {
    let message: string;
    try {
        message = await fetchHello();
    } catch (err) {
        message = err instanceof Error ? err.message : String(err);
    }

    // eslint-disable-next-line no-alert
    window.alert(message);
}

export default class Plugin {
    public async initialize(registry: PluginRegistry, store: Store<unknown, AnyAction>) {
        registry.registerAdminConsoleCustomSetting('DocsBanner', DocsBanner, {showTitle: false});

        const {toggleRHSPlugin} = registry.registerRightHandSidebarComponent(DocsPanel, DOCS_TITLE);
        registry.registerAppBarComponent(
            `${PLUGIN_BASE}/public/app-bar-icon.svg`,
            () => store.dispatch(toggleRHSPlugin as AnyAction),
            DOCS_TITLE,
            null,
        );

        registry.registerChannelHeaderButtonAction(
            <HeaderIcon/>,
            sayHello,
            'Plugin Template',
            'Plugin Template',
        );
    }
}

declare global {
    interface Window {
        registerPlugin(pluginId: string, plugin: Plugin): void;
        basename?: string;
    }
}

window.registerPlugin(manifest.id, new Plugin());
