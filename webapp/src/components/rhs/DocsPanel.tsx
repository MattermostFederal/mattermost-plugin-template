import React from 'react';

import {DOCS_BASE, DOCS_TITLE, GUIDE_LINKS} from '../../docs';

import './DocsPanel.css';

export const DocsPanel: React.FC = () => {
    return (
        <div className='template-docs-panel'>
            <h2 className='template-docs-title'>{DOCS_TITLE}</h2>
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
                {GUIDE_LINKS.map((guide) => (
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
        </div>
    );
};
