import manifest from 'manifest';
import React from 'react';

import type {PluginRegistry} from 'types/mattermost-webapp';

import {fetchHello} from './client';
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
    public async initialize(registry: PluginRegistry) {
        registry.registerAdminConsoleCustomSetting('DocsBanner', DocsBanner, {showTitle: false});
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
