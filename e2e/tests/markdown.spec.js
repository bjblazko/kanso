// SPDX-License-Identifier: Apache-2.0
import { test, expect } from '@playwright/test';
import { signIn } from './helpers.js';

test('a long checkbox item wraps under its text, not under the box', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await signIn(page, { sub: 'mara', name: 'Mara' });
  const title = `Packliste ${Date.now()}`;
  await page.goto('/notes/new');
  await page.getByLabel('Notiz', { exact: true }).fill(`${title}\n\n- [ ] Ladekabel, Adapter für das Ausland und die kleine Powerbank aus der Schublade\n- [x] Pass`);
  await page.getByRole('button', { name: 'Speichern' }).click();
  await expect(page.getByRole('status')).toHaveText('Gespeichert');
  await page.goto('/notes');
  await page.getByRole('link', { name: title }).click();
  const item = page.locator('.prose li').first();
  const lines = await item.evaluate((li) => {
    const text = [...li.childNodes].find((n) => n.nodeType === Node.TEXT_NODE && n.textContent.trim());
    const range = document.createRange();
    range.selectNodeContents(text);
    const rects = [...range.getClientRects()].map((r) => Math.round(r.left));
    const box = li.querySelector('input').getBoundingClientRect();
    return { lefts: [...new Set(rects)], boxRight: Math.round(box.right) };
  });
  expect(lines.lefts.length).toBe(1); // every line starts at the same edge
  expect(lines.lefts[0]).toBeGreaterThanOrEqual(lines.boxRight); // to the right of the box
});
