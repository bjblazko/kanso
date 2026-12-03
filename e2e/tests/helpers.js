// SPDX-License-Identifier: Apache-2.0
import { test, expect } from '@playwright/test';

/**
 * Signs in through the dev login form. The user id is made unique per
 * browser project, because all projects share one server and its data.
 */
export async function signIn(page, { sub = 'anna', name = 'Anna', admin = false } = {}) {
  await page.goto('/');
  await page.getByLabel('User id').fill(`${sub}-${test.info().project.name}`);
  await page.getByLabel('Name').fill(name);
  if (admin) await page.getByLabel('Admin').check();
  await page.getByRole('button', { name: 'Sign in' }).click();
}

/** Makes a name unique per browser project (projects share one server). */
export const unique = (name) => `${name} ${test.info().project.name}`;

/** Creates a space as the signed-in admin and opens it. */
export async function createSpace(page, name) {
  await page.goto('/admin/spaces/new');
  await page.getByLabel('Name', { exact: true }).fill(name);
  await page.getByRole('button', { name: 'Bereich anlegen' }).click();
}

/** Creates a page in the open space (or below the open page). */
export async function createPage(page, title, { child = false } = {}) {
  await page.getByRole('link', { name: child ? 'Unterseite anlegen' : 'Seite anlegen' }).click();
  await page.getByLabel('Titel').fill(title);
  await page.getByRole('button', { name: 'Seite anlegen' }).click();
}

/** Clicks a rare page action (Verschieben, Verlauf, Löschen): in the toolbar
 * on wide screens, behind "⋯" on phones. */
export async function pageAction(page, name) {
  const more = page.locator('.tb-more > summary');
  if (await more.isVisible()) await more.click();
  await page.getByRole('toolbar').getByRole('link', { name, exact: true }).click();
}

/** Makes the space named name the cookbook (ADR-016) as the signed-in admin. */
export async function useAsCookbook(page, name) {
  await page.goto('/admin/spaces');
  const row = page.locator('main li', { has: page.getByRole('link', { name, exact: true }) });
  await row.getByRole('button', { name: 'Als Kochbuch' }).click();
  await expect(row.getByText('Kochbuch', { exact: true })).toBeVisible();
}

/** A short silent WAV, so the player has something to decode without the real clips. */
export function silentWav(seconds = 0.5, rate = 8000) {
  const samples = Math.round(seconds * rate);
  const b = Buffer.alloc(44 + samples * 2);
  b.write('RIFF', 0); b.writeUInt32LE(36 + samples * 2, 4); b.write('WAVE', 8); b.write('fmt ', 12);
  b.writeUInt32LE(16, 16); b.writeUInt16LE(1, 20); b.writeUInt16LE(1, 22); b.writeUInt32LE(rate, 24);
  b.writeUInt32LE(rate * 2, 28); b.writeUInt16LE(2, 32); b.writeUInt16LE(16, 34); b.write('data', 36); b.writeUInt32LE(samples * 2, 40);
  return b;
}
