import manifest from 'manifest';

// window.basename holds the SiteURL subpath (for example /mattermost); empty when root-hosted.
export const PLUGIN_BASE = `${window.basename || ''}/plugins/${manifest.id}`;
export const DOCS_BASE = `${PLUGIN_BASE}/public/help`;
export const DOCS_TITLE = `${manifest.name} Docs`;

export const GUIDE_LINKS = [
    {label: 'Overview', href: `${DOCS_BASE}/docs.html`},
    {label: 'Slash commands', href: `${DOCS_BASE}/commands.html`},
    {label: 'AI agents', href: `${DOCS_BASE}/agents.html`},
    {label: 'Troubleshooting', href: `${DOCS_BASE}/troubleshooting.html`},
    {label: 'Admin Guide', href: `${DOCS_BASE}/admin.html`},
];
