// SPDX-License-Identifier: Apache-2.0
// Klänge: noise and a soft chord, endless or with a sleep timer that fades
// out over the last minute, and on request a meditation at the start: while
// it speaks, noise and chord step back. The choices stay on this device;
// while it plays the reminder (nudge.js) keeps quiet.
import { noise } from './soundscape.js';
import { pad } from './pads.js';
import { loadClips, speak } from './meditation-clips.js';

const $ = (id) => document.getElementById(id);
const root = $('sounds');
const toggle = $('sounds-toggle');
const user = document.querySelector('.rail')?.dataset.user ?? '';
const key = `kanso.sounds.${user}`;
const fade = 60000;
const lead = 4; // seconds of sound before the first spoken line
const under = 0.45; // how loud noise and chord stay while the meditation speaks
let play = null; // {ctx, master, duck, noiseGain, padGain, noise, pad, padKind, endsAt, tick, lock, fading, talk}

function prefs() {
  const noiseKind = document.querySelector('input[name="noise"]:checked')?.value ?? '';
  const padKind = document.querySelector('input[name="pad"]:checked')?.value ?? '';
  return { noise: noiseKind, noiseVol: Number($('noise-volume').value), pad: padKind,
    droneVol: Number($('drone-volume').value), timer: Number($('sleep-timer').value), awake: $('awake').checked,
    meditation: $('sounds-meditation').value,
    voice: document.querySelector('input[name="sounds-voice"]:checked')?.value ?? '' };
}

function restore() {
  let p = {};
  try { p = JSON.parse(localStorage.getItem(key) || '{}') || {}; } catch { p = {}; }
  const radio = document.querySelector(`input[name="noise"][value="${CSS.escape(p.noise ?? 'pink')}"]`);
  if (radio) radio.checked = true;
  if (Number.isFinite(p.noiseVol)) $('noise-volume').value = p.noiseVol;
  const padKind = typeof p.drone === 'boolean' ? (p.drone ? 'chord' : '') : p.pad; // before 0.18 a checkbox
  const padRadio = document.querySelector(`input[name="pad"][value="${CSS.escape(padKind ?? 'chord')}"]`);
  if (padRadio) padRadio.checked = true;
  if (Number.isFinite(p.droneVol)) $('drone-volume').value = p.droneVol;
  if ([0, 15, 30, 45, 60, 90].includes(p.timer)) $('sleep-timer').value = String(p.timer);
  if (typeof p.awake === 'boolean') $('awake').checked = p.awake;
  if ([...$('sounds-meditation').options].some((o) => o.value === p.meditation)) $('sounds-meditation').value = p.meditation;
  const voice = document.querySelector(`input[name="sounds-voice"][value="${CSS.escape(p.voice ?? '')}"]`);
  if (voice) voice.checked = true;
}

/** The meditation's controls stay as they are while it plays. */
function lockChoice(locked) {
  $('sounds-meditation').disabled = locked;
  document.querySelectorAll('input[name="sounds-voice"]').forEach((r) => { r.disabled = locked; });
}

/**
 * Plays the chosen meditation over the sounds: noise and chord step back
 * while it speaks and return slowly afterwards. If the clips do not load,
 * the sounds simply go on.
 */
async function meditate(id, voice) {
  const own = play;
  $('sounds-now').textContent = root.dataset.loading;
  try {
    const response = await fetch(`/care/m/${encodeURIComponent(id)}/clips`);
    if (!response.ok) throw new Error(response.statusText);
    const m = await response.json();
    const buffers = await loadClips(own.ctx, m.lines.map((l) => l.clips[voice]));
    if (play !== own) return; // stopped while loading
    const { t0, p } = speak(own.ctx, own.master, buffers, m.lines.map((l) => l.pause), m.minutes, lead);
    const g = own.duck.gain;
    g.setValueAtTime(1, t0);
    g.linearRampToValueAtTime(under, t0 + lead);
    g.setValueAtTime(under, t0 + p.endBell);
    g.linearRampToValueAtTime(1, t0 + p.total + 20);
    own.talk = { end: t0 + p.total, name: $('sounds-meditation').selectedOptions[0].textContent };
  } catch {
    if (play === own) $('sounds-now').textContent = root.dataset.failed;
  }
}

function save() { try { localStorage.setItem(key, JSON.stringify(prefs())); } catch { /* private mode */ } }

function busy(until) {
  try {
    if (until) localStorage.setItem(`kanso.busy.${user}`, String(until));
    else localStorage.removeItem(`kanso.busy.${user}`);
  } catch { /* private mode */ }
}

const clock = (ms) => {
  const s = Math.max(0, Math.ceil(ms / 1000));
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
};

function meter(share, mode) {
  const bar = $('sounds-meter');
  const pct = Math.round(Math.min(Math.max(share, 0), 1) * 100);
  bar.firstElementChild.style.width = `${pct}%`;
  bar.setAttribute('aria-valuenow', String(pct));
  bar.dataset.state = mode;
  bar.hidden = prefs().timer === 0;
}

/** (Re)starts the layers to match the choices, keeping what did not change. */
function layers() {
  const p = prefs();
  play.noiseGain.gain.value = p.noiseVol;
  play.padGain.gain.value = p.droneVol * 1.6;
  if (play.noiseKind !== p.noise) {
    play.noise?.stop();
    play.noise = p.noise ? noise(play.ctx, play.noiseGain, p.noise) : null;
    play.noiseKind = p.noise;
  }
  if (play.padKind !== p.pad) {
    play.pad?.stop();
    play.pad = pad(play.ctx, play.padGain, p.pad);
    play.padKind = p.pad;
  }
}

function setTimer() {
  const minutes = prefs().timer;
  play.endsAt = minutes ? Date.now() + minutes * 60000 : null;
  play.fading = false;
  play.master.gain.cancelScheduledValues(play.ctx.currentTime);
  play.master.gain.setValueAtTime(1, play.ctx.currentTime);
  busy(play.endsAt ?? Date.now() + 12 * 3600000);
}

/** Names the meditation while it speaks. */
function talking() {
  if (!play?.talk) return;
  const on = play.ctx.currentTime < play.talk.end;
  $('sounds-now').textContent = on ? play.talk.name : '';
  if (!on) play.talk = null;
}

function show() {
  const minutes = prefs().timer;
  talking();
  if (!play) {
    $('sounds-time').textContent = minutes ? clock(minutes * 60000) : root.dataset.endless;
    meter(0, 'idle');
    return;
  }
  if (!play.endsAt) {
    $('sounds-time').textContent = root.dataset.endless;
    meter(0, 'running');
    return;
  }
  const left = play.endsAt - Date.now();
  $('sounds-time').textContent = clock(left);
  meter(1 - left / (minutes * 60000), 'running');
  if (left <= fade && !play.fading) { // a slow fade, so the end does not wake anyone
    play.fading = true;
    const t = play.ctx.currentTime;
    play.master.gain.setValueAtTime(1, t);
    play.master.gain.linearRampToValueAtTime(0.0001, t + Math.max(left, 0) / 1000);
  }
  if (left <= 0) stop();
}

async function start() {
  const Ctx = window.AudioContext || window.webkitAudioContext;
  const ctx = new Ctx();
  const master = ctx.createGain();
  const limit = ctx.createDynamicsCompressor(); // noise and chord together never clip
  limit.threshold.value = -12;
  limit.ratio.value = 4;
  master.connect(limit);
  limit.connect(ctx.destination);
  const duck = ctx.createGain(); // noise and chord pass it, the voice does not
  duck.connect(master);
  const noiseGain = ctx.createGain();
  const padGain = ctx.createGain();
  noiseGain.connect(duck);
  padGain.connect(duck);
  play = { ctx, master, duck, noiseGain, padGain, noise: null, pad: null, noiseKind: '', padKind: '' };
  layers();
  setTimer();
  lockChoice(true);
  const { meditation, voice } = prefs();
  if (meditation) meditate(meditation, voice);
  toggle.dataset.running = 'true';
  toggle.querySelector(':scope > span:last-child').textContent = toggle.dataset.stop;
  if (prefs().awake) play.lock = await navigator.wakeLock?.request('screen').catch(() => null);
  if ('mediaSession' in navigator) navigator.mediaSession.metadata = new MediaMetadata({ title: document.title });
  play.tick = setInterval(show, 500);
  show();
}

function stop() {
  if (!play) return;
  clearInterval(play.tick);
  play.noise?.stop();
  play.pad?.stop();
  play.ctx.close();
  play.lock?.release?.();
  play = null;
  busy(0);
  lockChoice(false);
  $('sounds-now').textContent = '';
  toggle.dataset.running = 'false';
  toggle.querySelector(':scope > span:last-child').textContent = toggle.dataset.start;
  show();
}

restore();
show();
toggle.addEventListener('click', () => (play ? stop() : start()));
root.addEventListener('input', (e) => {
  save();
  if (!play) { show(); return; }
  if (e.target.id === 'sleep-timer') setTimer();
  else layers();
  show();
});
root.addEventListener('change', save);
