// SPDX-License-Identifier: Apache-2.0
import { test, expect } from '@playwright/test';
import { signIn, unique, createSpace, createPage } from './helpers.js';

test('start page: what happened across Kanso in the last 30 days, own changes included, with charts', async ({ page }) => {
  await signIn(page, { sub: 'hanna', name: 'Hanna', admin: true });
  const space = unique('Neuigkeiten');
  await createSpace(page, space);
  const title = unique('Kellerplan');
  await createPage(page, title);

  await page.goto('/wiki');
  await page.getByRole('navigation', { name: 'Kanso' }).getByRole('link', { name: 'Start' }).click();
  await expect(page).toHaveURL(/\/$/);
  const summary = page.locator('main');
  await expect(summary.getByRole('heading', { level: 1, name: 'Was passiert ist' })).toBeVisible();
  await expect(summary.getByRole('link', { name: space })).toHaveCount(0); // the wiki's spaces live at /wiki
  await expect(summary.getByRole('toolbar')).toHaveCount(0); // nothing to switch: always 30 days, own changes included
  await expect(summary.locator('.home-sentence')).toContainText('In den letzten 30 Tagen');
  await expect(summary.locator('.home-sentence')).toContainText('neue Seite');
  await expect(summary.getByRole('link', { name: title })).toBeVisible();
  await expect(summary.locator('.report-chart[data-chart="spark"] svg').first()).toBeVisible();
  await expect(summary.locator('[data-id="band"] svg')).toBeVisible();
  await expect(summary.locator('[data-id="people"] svg')).toBeVisible();

  await page.setViewportSize({ width: 390, height: 800 });
  await page.reload();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});
