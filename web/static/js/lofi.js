// SPDX-License-Identifier: Apache-2.0
// Lofi with bass, made in the browser: four soft seventh chords on an
// electric-piano sound that wobbles like old tape, a round bass, a quiet,
// lazy beat and a little vinyl crackle. 72 beats a minute, dull on purpose.
import { every, wobble } from './synth.js';

const beat = 60 / 72;
// Fmaj9, Em11, Dm9, Cmaj9 – each a bass note and four keys, in Hz
const chords = [
  [87.31, [220, 261.63, 329.63, 392]],
  [82.41, [196, 246.94, 293.66, 440]],
  [73.42, [174.61, 220, 261.63, 329.63]],
  [65.41, [164.81, 196, 246.94, 293.66]],
];

function noiseBuffer(ctx) {
  const buffer = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate);
  const data = buffer.getChannelData(0);
  for (let i = 0; i < data.length; i += 1) data[i] = Math.random() * 2 - 1;
  return buffer;
}

/** Sends node through an envelope: rise, then fall to nothing after length seconds. */
function envelope(ctx, node, at, level, length, out) {
  const amp = ctx.createGain();
  amp.gain.setValueAtTime(0.0001, at);
  amp.gain.exponentialRampToValueAtTime(level, at + 0.012);
  amp.gain.exponentialRampToValueAtTime(0.0001, at + length);
  node.connect(amp);
  amp.connect(out);
}

/** Plays a source once, with an envelope. */
function note(ctx, src, at, level, length, out) {
  envelope(ctx, src, at, level, length, out);
  src.start(at);
  src.stop(at + length + 0.05);
}

function keys(ctx, kit, freqs, at, level) {
  freqs.forEach((f, i) => {
    for (const [type, share] of [['sine', 1], ['triangle', 0.25]]) {
      const osc = ctx.createOscillator();
      osc.type = type;
      osc.frequency.value = f;
      kit.tape.connect(osc.detune);
      note(ctx, osc, at + i * 0.025, level * share, beat * 3.6, kit.keys);
    }
  });
}

function bass(ctx, kit, freq, at, length) {
  const osc = ctx.createOscillator();
  osc.type = 'triangle';
  osc.frequency.value = freq;
  note(ctx, osc, at, 0.22, length, kit.low);
}

function kick(ctx, kit, at, level) {
  const osc = ctx.createOscillator();
  osc.frequency.setValueAtTime(110, at);
  osc.frequency.exponentialRampToValueAtTime(42, at + 0.18);
  note(ctx, osc, at, level, 0.35, kit.drums);
}

function hiss(ctx, kit, at, level, length, type, freq) {
  const src = ctx.createBufferSource();
  src.buffer = kit.noise;
  const filter = ctx.createBiquadFilter();
  filter.type = type;
  filter.frequency.value = freq;
  src.connect(filter);
  envelope(ctx, filter, at, level, length, kit.drums);
  src.start(at, Math.random() * 0.5);
  src.stop(at + length + 0.05);
}

/** One bar: the chord, the bass, and a lazy beat with swung hi-hats. */
function bar(ctx, kit, [root, freqs], at) {
  keys(ctx, kit, freqs, at, 0.035);
  keys(ctx, kit, freqs, at + beat * 2.5, 0.018); // a softer touch on the "and" of three
  bass(ctx, kit, root, at, beat * 1.6);
  bass(ctx, kit, root, at + beat * 2.5, beat * 0.9);
  bass(ctx, kit, root * 1.5, at + beat * 3.5, beat * 0.45);
  kick(ctx, kit, at, 0.32);
  kick(ctx, kit, at + beat * 1.5, 0.16);
  kick(ctx, kit, at + beat * 2, 0.26);
  for (const b of [1, 3]) hiss(ctx, kit, at + b * beat, 0.09, 0.2, 'bandpass', 1800);
  for (let e = 0; e < 8; e += 1) {
    const swing = e % 2 ? beat * 0.12 : 0;
    hiss(ctx, kit, at + e * beat / 2 + swing, 0.012 + Math.random() * 0.01, 0.05, 'highpass', 7000);
  }
  return at + beat * 4;
}

/** Vinyl: sparse clicks and a faint hiss, looped. */
function crackle(ctx, out) {
  const buffer = ctx.createBuffer(1, ctx.sampleRate * 5, ctx.sampleRate);
  const data = buffer.getChannelData(0);
  for (let i = 0; i < data.length; i += 1) {
    data[i] = (Math.random() * 2 - 1) * 0.004 + (Math.random() < 0.0004 ? (Math.random() - 0.5) * 0.5 : 0);
  }
  const src = ctx.createBufferSource();
  src.buffer = buffer;
  src.loop = true;
  src.connect(out);
  src.start();
  return src;
}

/** The buses: keys through a soft filter with tremolo and tape wobble, bass and drums dull. */
function rig(ctx, out) {
  const dull = ctx.createBiquadFilter();
  dull.type = 'lowpass';
  dull.frequency.value = 3200;
  dull.connect(out);
  const keysBus = ctx.createGain();
  const soft = ctx.createBiquadFilter();
  soft.type = 'lowpass';
  soft.frequency.value = 1500;
  keysBus.connect(soft);
  soft.connect(dull);
  const low = ctx.createBiquadFilter();
  low.type = 'lowpass';
  low.frequency.value = 260;
  low.connect(dull);
  const drums = ctx.createGain();
  drums.gain.value = 0.7;
  drums.connect(dull);
  const tape = ctx.createConstantSource(); // a shared wobble, in cents, every key's detune follows
  tape.offset.value = 0;
  tape.start();
  const lfos = [wobble(ctx, 0.5, 7, tape.offset), wobble(ctx, 4.5, 0.25, keysBus.gain)];
  return { keys: keysBus, low, drums, tape, noise: noiseBuffer(ctx), parts: [...lfos, tape, crackle(ctx, dull)] };
}

/** Lofi with bass: the four chords round and round, until stopped. */
export function lofi(ctx, out) {
  const kit = rig(ctx, out);
  let n = 0;
  const stop = every(ctx, (at) => bar(ctx, kit, chords[n++ % chords.length], at));
  return { stop: () => { stop(); kit.parts.forEach((p) => p.stop()); } };
}
