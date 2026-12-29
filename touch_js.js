// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0
//
// On-screen controls for phones and tablets, installed into the page by
// touch_js.go. Adapted from goxpyriment's apparatus/mobile_js.js.
//
//   pgzgoTouch.prepare(cfg)  before SDL creates the window
//   pgzgoTouch.place()       once SDL has sized the canvas
//
// Both do nothing unless the main pointer is a finger. "?touch=on" or
// "?touch=off" in the page URL overrides that test.
(() => {
  if (window.pgzgoTouch) return;
  const MIN_BELOW = 160;  // CSS px kept for the controls in portrait
  const MIN_SIDE = 120;   // same, on each side, in landscape
  const DEAD_ZONE = 0.2;  // fraction of the direction pad's radius

  let cfg = null, active = false, placed = false, portrait = null;
  let stick = null, buttons = null;
  const releasers = [];

  const canvas = () => (window.Module && Module.canvas) || document.getElementById('canvas');

  function wanted() {
    const q = new URLSearchParams(location.search).get('touch');
    if (q === 'on') return true;
    if (q === 'off') return false;
    return !!(window.matchMedia && matchMedia('(pointer: coarse)').matches);
  }

  // ── Keys ────────────────────────────────────────────────────────────────
  // SDL listens for key events on the window. Two controls may share a key
  // (a pad direction and a button), so count the holders of each.
  const holders = new Map();
  function send(k, type) {
    (canvas() || window).dispatchEvent(new KeyboardEvent(type, {
      key: k.key, code: k.code, keyCode: k.keyCode, which: k.keyCode,
      bubbles: true, cancelable: true,
    }));
  }
  function press(k) {
    const n = holders.get(k.code) || 0;
    holders.set(k.code, n + 1);
    if (n === 0) send(k, 'keydown');
  }
  function release(k) {
    const n = holders.get(k.code) || 0;
    if (n === 0) return;
    holders.set(k.code, n - 1);
    if (n === 1) send(k, 'keyup');
  }
  const releaseAll = () => releasers.forEach((f) => f());

  // Follow the fingers on el: move(e) on touch and slide of the newest one, end()
  // when it lifts or, with untilLast, when no finger is left. The newest finger
  // wins so that a palm resting on the pad does not block the thumb.
  function track(el, move, end, untilLast) {
    let ids = [];
    const stop = () => { if (ids.length) { ids = []; end(); } };
    el.addEventListener('pointerdown', (e) => {
      e.preventDefault(); // keep the focus on the canvas
      ids.push(e.pointerId);
      try { el.setPointerCapture(e.pointerId); } catch (_) {}
      move(e);
    });
    el.addEventListener('pointermove', (e) => { if (ids.length && e.pointerId === ids[ids.length - 1]) move(e); });
    for (const t of ['pointerup', 'pointercancel', 'lostpointercapture']) {
      el.addEventListener(t, (e) => {
        const i = ids.indexOf(e.pointerId);
        if (i < 0) return;
        const newest = i === ids.length - 1;
        if (ids.length === 1 || (newest && !untilLast)) return stop();
        ids.splice(i, 1);
      });
    }
    releasers.push(stop);
  }

  // ── Controls ────────────────────────────────────────────────────────────
  const css = `
  .pgzgo-touch, .pgzgo-touch body { overflow: hidden; overscroll-behavior: none; touch-action: none; }
  .pgzgo-touch #hint { display: none; }
  .pgzgo-box { position: fixed; z-index: 20; display: flex; flex-direction: column-reverse;
    touch-action: none; user-select: none; -webkit-user-select: none;
    -webkit-touch-callout: none; -webkit-tap-highlight-color: transparent;
    font-family: system-ui, sans-serif; }
  .pgzgo-cell { flex: 1; min-height: 0; display: flex; align-items: center; justify-content: center;
    touch-action: none; }
  .pgzgo-disc { position: relative; flex: none; box-sizing: border-box; border-radius: 50%;
    border: 2px solid #555; background: #262626; color: #ddd; display: flex; align-items: center;
    justify-content: center; font-weight: 600; pointer-events: none; }
  .pgzgo-disc.down { background: #4a4a4a; border-color: #aaa; }
  .pgzgo-arrow { position: absolute; color: #777; font-size: 24px; line-height: 1;
    transform: translate(-50%, -50%); }
  .pgzgo-arrow.down { color: #fff; }`;

  function element(cls, parent) {
    const el = document.createElement('div');
    el.className = cls;
    parent.appendChild(el);
    return el;
  }

  function buildStick() {
    stick = element('pgzgo-box', document.body);
    const disc = element('pgzgo-disc', element('pgzgo-cell', stick));
    const dirs = {};
    for (const [name, x, y, glyph] of [
      ['left', 14, 50, '◀'], ['right', 86, 50, '▶'], ['up', 50, 14, '▲'], ['down', 50, 86, '▼'],
    ]) {
      if (!cfg[name]) continue;
      const arrow = element('pgzgo-arrow', disc);
      arrow.textContent = glyph + '\uFE0E'; // text glyph, not emoji
      arrow.style.left = x + '%'; arrow.style.top = y + '%';
      dirs[name] = { key: cfg[name], arrow, on: false };
    }
    const horizontal = !!(dirs.left || dirs.right), vertical = !!(dirs.up || dirs.down);
    if (!horizontal && !vertical) disc.style.display = 'none';
    const set = (now) => {
      const names = Object.keys(dirs);
      // Release before pressing, so that opposite keys are never both down.
      for (const n of names) if (dirs[n].on && !now[n]) release(dirs[n].key);
      for (const n of names) if (!dirs[n].on && now[n]) press(dirs[n].key);
      for (const n of names) { dirs[n].on = !!now[n]; dirs[n].arrow.classList.toggle('down', !!now[n]); }
    };
    track(stick, (e) => {
      const r = disc.getBoundingClientRect(), radius = r.width / 2;
      let x = (e.clientX - r.left) / radius - 1, y = (e.clientY - r.top) / radius - 1;
      if (!horizontal) x = 0;
      if (!vertical) y = 0;
      if (Math.hypot(x, y) < DEAD_ZONE) return set({});
      // Nearest of the 8 directions; sin and cos of 45° round to 1.
      const a = Math.round(Math.atan2(y, x) / (Math.PI / 4)) * (Math.PI / 4);
      x = Math.round(Math.cos(a)); y = Math.round(Math.sin(a));
      set({ left: x < 0, right: x > 0, up: y < 0, down: y > 0 });
    }, () => set({}));
    stick.disc = disc;
  }

  function buildButtons() {
    buttons = element('pgzgo-box', document.body);
    buttons.discs = cfg.buttons.map((b, i) => {
      const cell = element('pgzgo-cell', buttons); // all of the cell reacts, not just the disc
      cell.style.flexGrow = i === 0 ? 1 : 0.7;
      const disc = element('pgzgo-disc', cell);
      disc.textContent = b.label;
      let on = false;
      track(cell, () => {
        if (on) return;
        on = true; disc.classList.add('down'); press(b.key);
      }, () => { on = false; disc.classList.remove('down'); release(b.key); }, true);
      return disc;
    });
  }

  // ── Layout ──────────────────────────────────────────────────────────────
  function layout() {
    if (!placed) return;
    const vv = window.visualViewport;
    const vw = Math.floor(vv ? vv.width : innerWidth), vh = Math.floor(vv ? vv.height : innerHeight);
    const tall = vh >= vw;
    if (portrait !== null && tall !== portrait) releaseAll(); // the controls move under the fingers
    portrait = tall;

    // SDL's window keeps its size; a uniform scale fits it in the page.
    const W = cfg.width, H = cfg.height;
    const s = tall ? Math.min(vw / W, Math.max(vh - MIN_BELOW, 1) / H)
                   : Math.min(vh / H, Math.max(vw - 2 * MIN_SIDE, 1) / W);
    const w = Math.round(W * s), h = Math.round(H * s);
    const x = Math.round((vw - w) / 2), y = tall ? 0 : Math.round((vh - h) / 2);
    Object.assign(canvas().style, { left: x + 'px', top: y + 'px', transform: 'scale(' + s + ')' });

    const half = Math.floor(vw / 2);
    if (tall) {
      box(stick, 0, h, half, vh - h);
      box(buttons, half, h, vw - half, vh - h);
    } else {
      box(stick, 0, 0, x, vh);
      box(buttons, x + w, 0, vw - x - w, vh);
    }
    const size = (el, d) => {
      d = Math.max(Math.floor(d), 40);
      Object.assign(el.style, { width: d + 'px', height: d + 'px', fontSize: Math.max(12, Math.round(d / 6)) + 'px' });
    };
    const bw = parseInt(stick.style.width, 10), bh = parseInt(stick.style.height, 10);
    size(stick.disc, Math.min(bw - 16, bh - 16, 240));
    const n = buttons.discs.length;
    const unit = bh / (1 + 0.7 * (n - 1)); // height of the first cell
    const d = Math.min(parseInt(buttons.style.width, 10) - 16, unit - 12, 170);
    buttons.discs.forEach((el, i) => size(el, i === 0 ? d : 0.7 * d));
  }
  function box(el, x, y, w, h) {
    Object.assign(el.style, { left: x + 'px', top: y + 'px', width: w + 'px', height: h + 'px' });
  }

  // Browsers start sound only from a real gesture, which synthetic keys are not.
  function resumeAudio() {
    const ctx = window.Module && Module.SDL3 && Module.SDL3.audioContext;
    if (ctx && ctx.state !== 'running') ctx.resume().catch(() => {});
  }

  function prepare(c) {
    if (active || !wanted() || !canvas()) return;
    cfg = c; cfg.buttons = cfg.buttons || [];
    active = true;

    let meta = document.querySelector('meta[name=viewport]');
    if (!meta) { meta = document.createElement('meta'); meta.name = 'viewport'; document.head.appendChild(meta); }
    meta.content = 'width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no';
    const style = document.createElement('style');
    style.textContent = css;
    document.head.appendChild(style);
    document.documentElement.classList.add('pgzgo-touch');

    // No limit and no transform yet: SDL is about to measure the canvas.
    Object.assign(canvas().style, {
      position: 'fixed', left: '0', top: '0', margin: '0', maxWidth: 'none', maxHeight: 'none',
      transformOrigin: '0 0', imageRendering: cfg.pixelated ? 'pixelated' : 'auto',
    });

    buildStick();
    buildButtons();
    document.addEventListener('contextmenu', (e) => e.preventDefault());
    for (const t of ['pointerup', 'touchend']) window.addEventListener(t, resumeAudio, { capture: true, passive: true });
    for (const t of ['resize', 'orientationchange']) window.addEventListener(t, layout);
    if (window.visualViewport) visualViewport.addEventListener('resize', layout);
    window.addEventListener('blur', releaseAll);
    document.addEventListener('visibilitychange', () => { if (document.hidden) releaseAll(); });
  }

  function place() {
    if (!active) return;
    placed = true;
    layout();
  }

  window.pgzgoTouch = { prepare, place };
})();
