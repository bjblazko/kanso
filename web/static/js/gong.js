// SPDX-License-Identifier: Apache-2.0
import { reverb } from './soundscape.js';

/**
 * A soft gong made in the browser (no sound file): a few partials of a bowl,
 * each fading out on its own, on the AudioContext's clock at `when`.
 */
export function gong(ctx, when, length = 6, level = 1) {
  for (const [freq, peak, decay] of [[432, 0.22, 1.2], [864.7, 0.08, 1.8], [1297, 0.04, 2.4], [1729, 0.02, 3]]) {
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.frequency.value = freq;
    gain.gain.setValueAtTime(0.0001, when);
    gain.gain.exponentialRampToValueAtTime(peak * level, when + 0.02);
    gain.gain.exponentialRampToValueAtTime(0.0001, when + length / decay);
    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start(when);
    osc.stop(when + length);
  }
}

// A singing bowl's partials over G2: ratio to the fundamental, level, and how
// long each rings as a share of the whole; each is two tones a little apart,
// so they beat slowly like a real bowl.
const partials = [[1, 0.2, 1, 0.6], [2.71, 0.07, 0.6, 1.1], [5.15, 0.025, 0.35, 1.7], [8.17, 0.01, 0.2, 2.3]];
const base = 98;

/** One tone: a soft strike, a long natural decay, and a gentle fade over its last second and a half. */
function ring(ctx, freq, peak, at, length, out) {
  const gain = ctx.createGain();
  gain.gain.setValueAtTime(0.0001, at);
  gain.gain.exponentialRampToValueAtTime(peak, at + 0.09); // a soft mallet, no click
  gain.gain.setTargetAtTime(0, at + 0.09, length * 0.5);
  const fade = ctx.createGain();
  fade.gain.setValueAtTime(1, at + Math.max(0.1, length - 1.5));
  fade.gain.linearRampToValueAtTime(0, at + length);
  gain.connect(fade);
  fade.connect(out);
  const osc = ctx.createOscillator();
  osc.frequency.value = freq;
  osc.connect(gain);
  osc.start(at);
  osc.stop(at + length);
}

/**
 * A deep singing bowl for meditations, made in the browser: low partials that
 * beat slowly, a soft hum an octave below that swells in, all in a large room.
 * It rings for `length` seconds from `when`, into out (the speakers by default).
 */
export function bowl(ctx, when, length = 12, level = 1, out = ctx.destination) {
  const room = reverb(ctx, 6);
  const wet = ctx.createGain();
  wet.gain.value = 0.5;
  room.connect(wet);
  wet.connect(out);
  const bus = ctx.createGain();
  bus.gain.value = level;
  bus.connect(out);
  bus.connect(room);
  for (const [ratio, peak, share, beat] of partials) {
    ring(ctx, base * ratio, peak, when, length * share, bus);
    ring(ctx, base * ratio + beat, peak, when, length * share, bus);
  }
  const hum = ctx.createGain(); // the octave below, swelling in slowly
  hum.gain.setValueAtTime(0.0001, when);
  hum.gain.exponentialRampToValueAtTime(0.12, when + 1.5);
  hum.gain.setTargetAtTime(0, when + 1.5, length * 0.3);
  hum.connect(bus);
  const sub = ctx.createOscillator();
  sub.frequency.value = base / 2;
  sub.connect(hum);
  sub.start(when);
  sub.stop(when + length);
}
