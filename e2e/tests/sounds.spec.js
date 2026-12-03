// SPDX-License-Identifier: Apache-2.0
import { test, expect } from '@playwright/test';
import { signIn, silentWav } from './helpers.js';

async function open(page) {
  await page.clock.install({ time: new Date('2026-11-24T22:00:00') });
  await page.clock.pauseAt(new Date('2026-11-24T22:00:01'));
  await signIn(page, { sub: 'sven', name: 'Sven' });
  await page.goto('/care/sounds');
  await page.evaluate(() => localStorage.clear());
  await page.reload();
}

test('sounds play with a sleep timer and stop by themselves', async ({ page }) => {
  const errors = [];
  page.on('pageerror', (e) => errors.push(e.message));
  await open(page);
  await page.getByLabel('Schlaf-Timer').selectOption('15');
  await page.getByLabel('Wellen').check();
  await page.getByRole('button', { name: 'Abspielen' }).click();
  await expect(page.locator('#sounds-toggle')).toHaveAttribute('data-running', 'true');
  await expect(page.locator('#sounds-time')).toHaveText('15:00');
  await page.clock.fastForward('05:00');
  await expect(page.locator('#sounds-time')).toHaveText('10:00');
  await expect(page.locator('#sounds-meter')).toHaveAttribute('aria-valuenow', '33');
  const busy = await page.evaluate(() => localStorage.getItem(`kanso.busy.${document.querySelector('.rail').dataset.user}`));
  expect(Number(busy)).toBeGreaterThan(0); // the reminder keeps quiet
  await page.clock.fastForward('10:01');
  await expect(page.locator('#sounds-toggle')).toHaveAttribute('data-running', 'false');
  await expect(page.locator('#sounds-time')).toHaveText('15:00');
  expect(errors).toEqual([]);
});

test('endless, and the choices stay on the device', async ({ page }) => {
  await open(page);
  await page.getByLabel('Schlaf-Timer').selectOption('0');
  await page.getByLabel('Braun (tief)').check();
  await page.getByRole('group', { name: 'Klangfläche' }).getByLabel('Lofi mit Bass').check();
  await expect(page.locator('#sounds-time')).toHaveText('endlos');
  await expect(page.locator('#sounds-meter')).toBeHidden();
  await page.reload();
  await expect(page.getByLabel('Braun (tief)')).toBeChecked();
  await expect(page.getByLabel('Lofi mit Bass')).toBeChecked();
  await page.getByRole('button', { name: 'Abspielen' }).click();
  await page.clock.fastForward('02:00:00');
  await expect(page.locator('#sounds-toggle')).toHaveAttribute('data-running', 'true');
  await page.getByRole('button', { name: 'Beenden' }).click();
  await expect(page.locator('#sounds-toggle')).toHaveAttribute('data-running', 'false');
});

test('a meditation at the start plays over the sounds in the chosen voice', async ({ page }) => {
  const asked = [];
  await page.route('**/static/audio/meditation/**', (route) => {
    asked.push(new URL(route.request().url()).pathname);
    return route.fulfill({ contentType: 'audio/wav', body: silentWav() });
  });
  await signIn(page, { sub: 'mira', name: 'Mira' });
  await page.goto('/care/sounds');
  await page.evaluate(() => localStorage.clear());
  await page.reload();
  await page.getByLabel('Meditationen').selectOption('sleep-count');
  await page.getByLabel(/Orion/).check();
  await page.getByRole('button', { name: 'Abspielen' }).click();
  await expect(page.locator('#sounds-now')).toHaveText('Einschlafen mit Zählen · 10 Minuten');
  expect(asked.length).toBe(15);
  expect(asked.every((p) => p.startsWith('/static/audio/meditation/orion/de/sleep-count-'))).toBe(true);
  await expect(page.getByLabel('Meditationen')).toBeDisabled();
  await expect(page.getByLabel(/Lyra/)).toBeDisabled();
  await page.getByRole('button', { name: 'Beenden' }).click();
  await expect(page.locator('#sounds-now')).toHaveText('');
  await expect(page.getByLabel('Meditationen')).toBeEnabled();
  await page.reload(); // the choice stays on this device
  await expect(page.getByLabel('Meditationen')).toHaveValue('sleep-count');
  await expect(page.getByLabel(/Orion/)).toBeChecked();
});

test('sounds go on when the meditation cannot load', async ({ page }) => {
  await page.route('**/static/audio/meditation/**', (route) => route.fulfill({ status: 503, body: '' }));
  await signIn(page, { sub: 'nils', name: 'Nils' });
  await page.goto('/care/sounds');
  await page.getByLabel('Meditationen').selectOption('sleep');
  await page.getByRole('button', { name: 'Abspielen' }).click();
  await expect(page.locator('#sounds-now')).toHaveText(/ließ sich nicht laden/);
  await expect(page.locator('#sounds-toggle')).toHaveAttribute('data-running', 'true');
});

test('every soundscape plays, and switching while playing works', async ({ page }) => {
  const errors = [];
  page.on('pageerror', (e) => errors.push(e.message));
  await signIn(page, { sub: 'olga', name: 'Olga' });
  await page.goto('/care/sounds');
  await expect(page.getByLabel('Akkord mit leisen Glocken')).toBeChecked(); // the default
  await page.getByRole('button', { name: 'Abspielen' }).click();
  const pads = page.getByRole('group', { name: 'Klangfläche' });
  for (const name of ['Tiefer Grundton', 'Sphären', 'Spieluhr', 'Lofi mit Bass', 'Keins', 'Akkord mit leisen Glocken']) {
    await pads.getByLabel(name).check();
    await page.waitForTimeout(700); // the music box and the lofi beat schedule their first notes
  }
  await expect(page.locator('#sounds-toggle')).toHaveAttribute('data-running', 'true');
  await page.getByRole('button', { name: 'Beenden' }).click();
  expect(errors).toEqual([]);
});

test('a choice from before the soundscapes became a list still counts', async ({ page }) => {
  await signIn(page, { sub: 'paul', name: 'Paul' });
  await page.goto('/care/sounds');
  await page.evaluate(() => localStorage.setItem(`kanso.sounds.${document.querySelector('.rail').dataset.user}`, JSON.stringify({ drone: false })));
  await page.reload();
  await expect(page.getByRole('group', { name: 'Klangfläche' }).getByLabel('Keins')).toBeChecked();
});
