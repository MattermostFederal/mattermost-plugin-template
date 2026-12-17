import React from 'react';

import {DocsBanner} from './DocsBanner';

import {expect, test} from '../playwright/ct-coverage';

test('DocsBanner links to the overview and every guide', async ({mount, page}) => {
    await mount(<DocsBanner/>);

    await expect(page.getByText('Self-Hosted Plugin Documentation')).toBeVisible();
    await expect(page.getByRole('link', {name: 'Open Documentation'})).toHaveAttribute('href', /public\/help\/docs\.html$/);
    for (const label of ['Overview', 'Slash commands', 'Troubleshooting', 'Admin Guide']) {
        await expect(page.getByRole('link', {name: label, exact: true})).toBeVisible();
    }
});
