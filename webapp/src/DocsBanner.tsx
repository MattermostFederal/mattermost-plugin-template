import manifest from 'manifest';
import React from 'react';

// window.basename holds the SiteURL subpath (for example /mattermost); empty when root-hosted.
const DOCS_BASE = `${window.basename || ''}/plugins/${manifest.id}/public/help`;

const GUIDE_LINKS = [
    {label: 'Overview', href: `${DOCS_BASE}/docs.html`},
    {label: 'Slash commands', href: `${DOCS_BASE}/commands.html`},
    {label: 'Troubleshooting', href: `${DOCS_BASE}/troubleshooting.html`},
    {label: 'Admin Guide', href: `${DOCS_BASE}/admin.html`},
];

export const DocsBanner: React.FC = () => {
    return (
        <div
            style={{
                background: 'linear-gradient(135deg, #f7f9fc 0%, #eef4ff 100%)',
                border: '1px solid #d5e3f7',
                borderLeft: '4px solid #166de0',
                borderRadius: '8px',
                padding: '18px 20px',
                marginBottom: '8px',
                boxShadow: '0 1px 3px rgba(15, 23, 42, 0.06)',
            }}
        >
            <div
                style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    flexWrap: 'wrap',
                    gap: '12px',
                    marginBottom: '10px',
                }}
            >
                <div>
                    <div
                        style={{
                            fontSize: '15px',
                            fontWeight: 700,
                            color: '#1e293b',
                            lineHeight: '20px',
                        }}
                    >
                        {'Self-Hosted Plugin Documentation'}
                    </div>
                    <div
                        style={{
                            fontSize: '13px',
                            color: '#475569',
                            marginTop: '3px',
                        }}
                    >
                        {'Built-in guides served directly from this Mattermost server. Users can also run '}
                        <code>{'/template docs'}</code>
                        {' in any channel.'}
                    </div>
                </div>
                <a
                    href={`${DOCS_BASE}/docs.html`}
                    target='_blank'
                    rel='noopener noreferrer'
                    style={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        padding: '8px 16px',
                        backgroundColor: '#166de0',
                        color: '#ffffff',
                        borderRadius: '6px',
                        fontSize: '13px',
                        fontWeight: 600,
                        textDecoration: 'none',
                        whiteSpace: 'nowrap',
                    }}
                >
                    {'Open Documentation'}
                </a>
            </div>
            <div
                style={{
                    display: 'flex',
                    flexWrap: 'wrap',
                    gap: '8px',
                    paddingTop: '8px',
                    borderTop: '1px solid rgba(148, 163, 184, 0.25)',
                }}
            >
                {GUIDE_LINKS.map((link) => (
                    <a
                        key={link.href}
                        href={link.href}
                        target='_blank'
                        rel='noopener noreferrer'
                        style={{
                            display: 'inline-flex',
                            alignItems: 'center',
                            padding: '4px 10px',
                            backgroundColor: '#ffffff',
                            border: '1px solid #cbd5e1',
                            borderRadius: '999px',
                            fontSize: '12px',
                            fontWeight: 600,
                            color: '#1e3a8a',
                            textDecoration: 'none',
                        }}
                    >
                        {link.label}
                    </a>
                ))}
            </div>
        </div>
    );
};
