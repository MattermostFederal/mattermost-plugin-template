import React from 'react';

import {DocsPanel} from './DocsPanel';

import {expect, test} from '../../../playwright/ct-coverage';

test('DocsPanel links to every guide', async ({mount, page}) => {
    await mount(<DocsPanel/>);

    await expect(page.getByRole('heading', {name: 'Plugin Template Docs'})).toBeVisible();
    await expect(page.getByRole('link', {name: 'Open Documentation'})).toHaveAttribute('href', /public\/help\/docs\.html$/);
    const guides: Array<[string, RegExp]> = [
        ['Overview', /public\/help\/docs\.html$/],
        ['Slash commands', /public\/help\/commands\.html$/],
        ['AI agents', /public\/help\/agents\.html$/],
        ['Troubleshooting', /public\/help\/troubleshooting\.html$/],
        ['Admin Guide', /public\/help\/admin\.html$/],
    ];
    await Promise.all(
        guides.map(async ([label, href]) => {
            const link = page.getByRole('link', {name: label, exact: true});
            await expect(link).toBeVisible();
            await expect(link).toHaveAttribute('href', href);
        }),
    );
});
