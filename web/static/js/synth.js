// SPDX-License-Identifier: Apache-2.0
// Small building blocks for the soundscapes (pads.js, lofi.js).

/** A tone that runs until stopped. */
export function tone(ctx, freq, type, level, out) {
  const osc = ctx.createOscillator();
  osc.type = type;
  osc.frequency.value = freq;
  const amp = ctx.createGain();
  amp.gain.value = level;
  osc.connect(amp);
  amp.connect(out);
  osc.start();
  return { osc, amp };
}

/** A slow oscillator that moves param by ±depth around its value. */
export function wobble(ctx, rate, depth, param) {
  const lfo = ctx.createOscillator();
  lfo.frequency.value = rate;
  const amount = ctx.createGain();
  amount.gain.value = depth;
  lfo.connect(amount);
  amount.connect(param);
  lfo.start();
  return lfo;
}

/**
 * Calls step(at) for every event a little ahead of time on the context's
 * clock; step returns when the next event is due. Returns a stop function.
 */
export function every(ctx, step, ahead = 2.5) {
  let at = ctx.currentTime + 0.3;
  let timer = null;
  const tick = () => {
    while (at < ctx.currentTime + ahead) at = step(at);
    timer = setTimeout(tick, 250);
  };
  tick();
  return () => clearTimeout(timer);
}
