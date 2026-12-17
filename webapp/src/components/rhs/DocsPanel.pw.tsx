import React from 'react';

import {DocsPanel} from './DocsPanel';

import {expect, test} from '../../../playwright/ct-coverage';

test('DocsPanel links to every guide and lists the slash commands', async ({mount, page}) => {
    await mount(<DocsPanel/>);

    await expect(page.getByRole('heading', {name: 'Plugin Template Docs'})).toBeVisible();
    await expect(page.getByRole('link', {name: 'Open Documentation'})).toHaveAttribute('href', /public\/help\/docs\.html$/);
    await Promise.all(
        ['Overview', 'Slash commands', 'Troubleshooting', 'Admin Guide'].map((label) =>
            expect(page.getByRole('link', {name: label, exact: true})).toBeVisible(),
        ),
    );
    await Promise.all(
        ['/template hello', '/template docs'].map((command) =>
            expect(page.locator('code', {hasText: command})).toBeVisible(),
        ),
    );
});
