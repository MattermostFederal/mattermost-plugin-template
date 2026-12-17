import manifest from 'manifest';
import React from 'react';

import './DocsPanel.css';

// window.basename holds the SiteURL subpath (for example /mattermost); empty when root-hosted.
const DOCS_BASE = `${window.basename || ''}/plugins/${manifest.id}/public/help`;

const COMMANDS = [
    {command: '/template hello', description: 'Verify the plugin is installed and responding.'},
    {command: '/template docs', description: 'Post a link that opens the documentation in a new tab.'},
];

const GUIDES = [
    {label: 'Overview', href: `${DOCS_BASE}/docs.html`},
    {label: 'Slash commands', href: `${DOCS_BASE}/commands.html`},
    {label: 'Troubleshooting', href: `${DOCS_BASE}/troubleshooting.html`},
    {label: 'Admin Guide', href: `${DOCS_BASE}/admin.html`},
];

export const DocsPanel: React.FC = () => {
    return (
        <div className='template-docs-panel'>
            <h2 className='template-docs-title'>{'Plugin Template Docs'}</h2>
            <p className='template-docs-intro'>
                {'Self-hosted guides bundled with this plugin. They work offline and open in a new tab.'}
            </p>

            <a
                className='template-docs-button'
                href={`${DOCS_BASE}/docs.html`}
                target='_blank'
                rel='noopener noreferrer'
            >
                {'Open Documentation'}
            </a>

            <h3 className='template-docs-section'>{'Guides'}</h3>
            <ul className='template-docs-list'>
                {GUIDES.map((guide) => (
                    <li key={guide.href}>
                        <a
                            href={guide.href}
                            target='_blank'
                            rel='noopener noreferrer'
                        >
                            {guide.label}
                        </a>
                    </li>
                ))}
            </ul>

            <h3 className='template-docs-section'>{'Slash commands'}</h3>
            <ul className='template-docs-list'>
                {COMMANDS.map((item) => (
                    <li key={item.command}>
                        <code>{item.command}</code>
                        <span className='template-docs-description'>{item.description}</span>
                    </li>
                ))}
            </ul>
        </div>
    );
};
