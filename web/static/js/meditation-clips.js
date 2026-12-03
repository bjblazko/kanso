// SPDX-License-Identifier: Apache-2.0
// Loads a meditation's clips and puts them on the AudioContext's clock with
// the pauses between them (meditation-plan.js), so the timing holds even when
// the browser slows timers in a background tab. Used by the meditation page
// and by the sounds page, which plays a meditation over its noise.
import { plan } from './meditation-plan.js';

/** Fetches and decodes the clips, in order. */
export function loadClips(ctx, urls) {
  return Promise.all(urls.map(async (url) => {
    const response = await fetch(url);
    if (!response.ok) throw new Error(response.statusText);
    return ctx.decodeAudioData(await response.arrayBuffer());
  }));
}

/**
 * Plays the clips into out, the first after lead seconds, stretched to the
 * meditation's minutes. Returns when it started (t0, on the context's clock)
 * and the plan.
 */
export function speak(ctx, out, buffers, pauses, minutes, lead) {
  const p = plan(buffers.map((b) => b.duration), pauses, minutes, lead);
  const t0 = ctx.currentTime + 0.3;
  buffers.forEach((buffer, i) => {
    const src = ctx.createBufferSource();
    src.buffer = buffer;
    src.connect(out);
    src.start(t0 + p.starts[i]);
  });
  return { t0, p };
}
