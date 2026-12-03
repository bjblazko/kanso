// SPDX-License-Identifier: Apache-2.0
// Soundscapes for Klänge, all made in the browser: the chord with chimes
// (soundscape.js), a deep drone, slowly swelling spheres, a music box and
// lofi with bass (lofi.js). Each starts into an output node and returns
// {stop}.
import { drone, reverb } from './soundscape.js';
import { lofi } from './lofi.js';
import { every, tone, wobble } from './synth.js';

/** A deep, warm drone on A: two slightly apart saws, a fifth and an octave, under a slowly opening filter. */
function deep(ctx, out) {
  const filter = ctx.createBiquadFilter();
  filter.type = 'lowpass';
  filter.frequency.value = 320;
  filter.connect(out);
  const voices = [[55, 'sawtooth', 0.06], [55.4, 'sawtooth', 0.06], [82.41, 'triangle', 0.08], [110, 'sine', 0.08]]
    .map(([f, type, level]) => tone(ctx, f, type, level, filter).osc);
  const lfos = [wobble(ctx, 1 / 60, 160, filter.frequency), wobble(ctx, 1 / 23, 0.03, filter.Q)];
  return { stop: () => [...voices, ...lfos].forEach((n) => n.stop()) };
}

const sphere = [146.83, 220, 329.63, 415.3, 554.37, 659.25]; // D3 A3 E4 G#4 C#5 E5: Lydian, floating

/** Spheres: six soft voices that swell and fade on their own, in a long room. */
function spheres(ctx, out) {
  const room = reverb(ctx, 7);
  const soft = ctx.createBiquadFilter();
  soft.type = 'lowpass';
  soft.frequency.value = 2400;
  soft.connect(room);
  room.connect(out);
  const dry = ctx.createGain();
  dry.gain.value = 0.25;
  soft.connect(dry);
  dry.connect(out);
  const parts = [];
  for (const freq of sphere) {
    const { osc, amp } = tone(ctx, freq, 'triangle', 0.025, soft);
    parts.push(osc, wobble(ctx, 0.015 + Math.random() * 0.04, 0.025, amp.gain), wobble(ctx, 0.2 + Math.random() * 0.2, 3, osc.detune));
  }
  return { stop: () => parts.forEach((n) => n.stop()) };
}

const box = [523.25, 587.33, 659.25, 783.99, 880, 1046.5, 1174.66, 1318.51]; // C major pentatonic, C5 to E6

/** One music-box note: a bright tine over a soft fundamental, fading over three seconds. */
function pluck(ctx, freq, at, level, out) {
  for (const [ratio, share, length] of [[1, 1, 3], [4, 0.25, 0.4]]) {
    const osc = ctx.createOscillator();
    osc.frequency.value = freq * ratio;
    const amp = ctx.createGain();
    amp.gain.setValueAtTime(0.0001, at);
    amp.gain.exponentialRampToValueAtTime(level * share, at + 0.005);
    amp.gain.exponentialRampToValueAtTime(0.0001, at + length);
    osc.connect(amp);
    amp.connect(out);
    osc.start(at);
    osc.stop(at + length);
  }
}

/** A music box: short, slow phrases that wander up and down the scale, with rests between them. */
function musicbox(ctx, out) {
  const room = reverb(ctx, 5);
  room.connect(out);
  const dry = ctx.createGain();
  dry.gain.value = 0.5;
  dry.connect(out);
  let note = 3;
  let left = 0;
  const stop = every(ctx, (at) => {
    if (left === 0) left = 3 + Math.floor(Math.random() * 4); // a new phrase
    note = Math.min(box.length - 1, Math.max(0, note + [-2, -1, -1, 1, 1, 2][Math.floor(Math.random() * 6)]));
    const level = 0.05 + Math.random() * 0.03;
    pluck(ctx, box[note], at, level, room);
    pluck(ctx, box[note], at, level, dry);
    left -= 1;
    return at + (left === 0 ? 4 + Math.random() * 5 : 0.55 + Math.random() * 0.35);
  });
  return { stop };
}

// Each soundscape and its level, measured so that switching keeps about the
// loudness of the chord (RMS within ~2 dB; the music box is sparse, so by its peaks).
const kinds = {
  chord: [drone, 1], deep: [deep, 1.2], spheres: [spheres, 2.8], musicbox: [musicbox, 3.5], lofi: [lofi, 1.8],
};

/** Starts the soundscape `kind` into out, or nothing for an unknown kind. */
export function pad(ctx, out, kind) {
  if (!kinds[kind]) return null;
  const [make, level] = kinds[kind];
  const trim = ctx.createGain();
  trim.gain.value = level;
  trim.connect(out);
  const sound = make(ctx, trim);
  return { stop: () => { sound.stop(); trim.disconnect(); } };
}
