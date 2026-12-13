'use strict';
const $ = (s) => document.querySelector(s);
let model, catalog;
let chosen = sessionStorage.getItem('model') || '';
const token = location.hash.slice(1) || sessionStorage.getItem('token');
if (token) {
  sessionStorage.setItem('token', token);
  history.replaceState(null, '', '/');
}
async function api(path, data = {}, signal) {
  const r = await fetch('/' + path, {
    method: 'POST',
    signal,
    headers: { 'X-Dialtone': token, 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...data, model: model?.ID || chosen }),
  });
  if (!r.ok) throw Error((await r.text()).trim());
  return r.json();
}
const esc = (v) =>
  String(v ?? '').replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c],
  );
const dialog = $('dialog');
let timer;
function toast(msg) {
  const el = $('#toast');
  (dialog.open ? dialog : document.body).append(el);
  el.textContent = msg;
  clearTimeout(timer);
  timer = setTimeout(() => (el.textContent = ''), 3800);
}
function modal(name, html) {
  $('#modal').innerHTML =
    '<div class="title"><h2 class="grow">' +
    esc(name) +
    '</h2><button class="quiet" id="close" aria-label="Close">' +
    icon('close') +
    '</button></div>' +
    html;
  $('#close').onclick = () => dialog.close();
  dialog.showModal();
}
dialog.onclick = (e) => {
  if (e.target === dialog) dialog.close();
};
window.addEventListener('unhandledrejection', (e) => toast(e.reason.message));
const colors = ['#59edb4', '#bf9bff', '#ff9863', '#65caff', '#ff789b', '#ffda6d', '#f0f1f4'];
const media = [
  'Play / pause',
  'Next track',
  'Previous track',
  'Stop',
  'Volume up',
  'Volume down',
  'Mute',
];
const actions = {
  ...obsShortcuts,
  obs: ['OBS Studio', 'screen', 3, JSON.stringify({ op: 'SetCurrentProgramScene' })],
  hotkey: ['Hotkey', 'hotkey', 1, ''],
  open: ['Open app or file', 'open', 3, ''],
  web: ['Website', 'web', 0, 'https://'],
  text: ['Text', 'text', 2, ''],
  media: ['Media control', 'media', 0, media[0]],
  volume: ['Volume', 'volume', 3, media[4]],
  mute: ['Mute', 'mute', 4, media[6]],
  page: ['Go to page', 'page', 1, ''],
  prev: ['Previous page', 'prev', 5, ''],
  next: ['Next page', 'next', 5, ''],
  macro: ['Multi-action', 'macro', 2, ''],
  none: ['Unassigned', 'none', 6, ''],
  delay: ['Delay (ms)', 'clock', 6, '500'],
};
const groups = {
  System: ['hotkey', 'open', 'web', 'text'],
  'Audio & media': ['media', 'volume', 'mute'],
  'OBS Studio': Object.keys(obsShortcuts),
  Navigation: ['page', 'prev', 'next'],
  Automation: ['macro'],
};
const nameOf = (k) => actions[k.kind][0];
const key = (
  kind = 'none',
  label = '',
  glyph = actions[kind][1],
  c = actions[kind][2],
  value = actions[kind][3],
) => ({ kind, label, icon: glyph, color: colors[c], value });
const dialStart = () => model.Screens.length + model.Buttons.length;
const isDial = (i) => i >= dialStart();
const dialIndex = (i) => Math.floor((i - dialStart()) / 3);
const gesture = (i) => (i - dialStart()) % 3;
const output = (i) => model.Screens[i] || (i === dialStart() + 1 ? model.DialScreen : null);
const isLCD = (i) => !!output(i);
const blank = () => ({
  id: crypto.randomUUID(),
  keys: Array.from({ length: dialStart() + 3 * model.Dials.length }, () => key()),
});
function defaults(st) {
  const first = blank(),
    second = blank();
  const starter = [
    key('media', 'Play / Pause'),
    key('media', 'Mute', 'mute', 1, 'Mute'),
    key('hotkey', 'Capture', 'screen', 2, 'Win+Shift+S'),
    key('hotkey', 'Files', 'folder', 3, 'Win+E'),
    key('hotkey', 'Task View', 'page', 4, 'Win+Tab'),
    key('page', 'More', 'stack', 5, second.id),
    key('prev', 'Back'),
    key('media', 'Play', 'play'),
    key('next', 'Next'),
    key('media', 'Quieter', 'volume', 0, 'Volume down'),
    key('media', 'Mute', 'mute', 1, 'Mute'),
    key('media', 'Louder', 'volume', 0, 'Volume up'),
    key('media', 'Previous', 'prevTrack', 2, 'Previous track'),
    key('media', 'Play'),
    key('media', 'Next', 'nextTrack', 2, 'Next track'),
    key('hotkey', 'Zoom out', 'minus', 3, 'Ctrl+Minus'),
    key('hotkey', 'Reset', 'screen', 3, 'Ctrl+0'),
    key('hotkey', 'Zoom in', 'plus', 3, 'Ctrl+Equal'),
  ];
  if (model.ID === 'n3') first.keys = starter;
  else {
    first.keys.splice(0, 6, ...starter.slice(0, 6));
    for (let i = 0; i < model.Dials.length; i++)
      first.keys.splice(dialStart() + 3 * i, 3, ...starter.slice(9 + (i % 3) * 3, 12 + (i % 3) * 3));
    if (model.ID === 'm18') first.keys.splice(15, 3, ...starter.slice(6, 9));
    if (model.ID === 'n4' || model.ID === 'n4pro')
      first.keys.splice(14, 2, key('next', 'Next'), key('prev', 'Back'));
  }
  second.keys[0] = key('page', 'Home', 'prev', 2, first.id);
  second.keys[1] = key('hotkey', 'Copy', 'copy', 3, 'Ctrl+C');
  second.keys[2] = key('hotkey', 'Paste', 'text', 0, 'Ctrl+V');
  second.keys.splice(
    model.Screens.length,
    Infinity,
    ...structuredClone(first.keys.slice(model.Screens.length)),
  );
  const legacy = model.ID === 'n3' && st.Device.startsWith('6602:');
  return {
    profiles: [{ name: 'Studio', pages: [first, second] }],
    brightness: 80,
    model: model.ID,
    legacy,
    rotation: legacy ? 0 : model.Rotation,
    active: first.id,
  };
}
let cfg,
  selected = 0,
  rev = 0,
  dirty = false,
  busy = false,
  status = {},
  changeID = 0,
  ready = false;
const profile = () => cfg.profiles.find((p) => p.pages.some((x) => x.id === cfg.active));
const page = () => profile().pages.find((p) => p.id === cfg.active);
const current = () => page().keys[selected];
const direction = (i) => ['Turn left', 'Press', 'Turn right'][i % 3];
const control = (i) =>
  i < model.Screens.length
    ? 'LCD key ' + (i + 1)
    : isDial(i)
      ? model.Dials[dialIndex(i)]
      : model.Buttons[i - model.Screens.length];
function dimensions(i, layout) {
  if (layout.legacy && model.ID === 'n3') return [60, 60];
  if (layout.legacy && model.ID === 'h1pro') return [70, 70];
  const screen = output(i);
  return [screen.Width, screen.Height];
}
const btn = (id, glyph, title, cls = '') =>
  '<button id="' +
  id +
  '" class="' +
  cls +
  '" title="' +
  title +
  '" aria-label="' +
  title +
  '">' +
  icon(glyph) +
  '</button>';
const options = (arr, value) =>
  arr
    .map(
      (a) =>
        '<option ' + (a === value ? 'selected' : '') + ' value="' + esc(a) + '">' + esc(a) + '</option>',
    )
    .join('');
function changed() {
  dirty = true;
  changeID++;
  $('#save').disabled = busy;
  $('#saved').textContent = 'Unsaved changes';
}
window.onbeforeunload = (e) => {
  if (dirty) {
    e.preventDefault();
    e.returnValue = true;
  }
};
// Old layouts used "open" for the untouched default glyph. Preserve any
// uploaded artwork or custom glyph when upgrading those layouts.
const usesAppIcon = (k) => k.kind === 'open' && (k.appIcon ?? (k.icon === 'open' && !k.art));
const iconJobs = new WeakMap();
const validPath = (path) => /^[a-z]:[\\/]/i.test(path);
function iconStatus(k) {
  const hint = $('#icon-status');
  if (!hint || k !== current()) return;
  const job = iconJobs.get(k);
  hint.textContent = !usesAppIcon(k)
    ? 'Custom icon'
    : k.art
      ? 'Windows icon'
      : job?.failed
        ? 'Icon unavailable · using default'
        : validPath(k.value)
          ? 'Loading icon…'
          : 'Uses the Windows icon';
}
function requestIcon(k) {
  if (!usesAppIcon(k) || k.art || !validPath(k.value)) return;
  const previous = iconJobs.get(k);
  if (previous?.path === k.value) return previous.promise;
  const job = { path: k.value };
  iconJobs.set(k, job);
  job.promise = (async () => {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 5000);
    let art = '';
    try {
      art = await api('icon', { path: job.path }, controller.signal);
    } catch {
      // Keep the launch action usable if Windows cannot provide an icon.
    } finally {
      clearTimeout(timeout);
    }
    if (job !== iconJobs.get(k) || job.path !== k.value || !usesAppIcon(k)) return;
    job.failed = !art;
    if (art) {
      const legacy = k.appIcon === undefined;
      k.appIcon = true;
      k.art = art;
      if (legacy && k.label === actions.open[0]) k.label = '';
      if (!dirty && !busy) {
        changed();
        toast('App icons found. Apply changes to update the dock.');
      }
      if (current() === k) $('#label').value = k.label;
      redraw();
    }
    iconStatus(k);
  })();
  return job.promise;
}
function refreshAppIcon(k, delay = 0) {
  iconJobs.delete(k);
  k.appIcon = true;
  k.icon = 'open';
  k.art = '';
  redraw();
  iconStatus(k);
  const path = k.value;
  setTimeout(() => {
    if (path === k.value) requestIcon(k);
  }, delay);
}
function loadAppIcons() {
  const pending = [];
  for (const profile of cfg.profiles)
    for (const pg of profile.pages)
      for (const [i, k] of pg.keys.entries()) {
        if (!isLCD(i)) continue;
        const job = requestIcon(k);
        if (job) pending.push(job);
      }
  return Promise.all(pending);
}

async function apply() {
  if (busy) return;
  busy = true;
  $('#save').disabled = true;
  $('#saved').textContent = 'Saving…';
  const version = changeID;
  try {
    await loadAppIcons();
    if (version !== changeID) {
      $('#saved').textContent = 'Unsaved changes';
      return;
    }
    const copy = structuredClone(cfg);
    for (const p of copy.profiles)
      for (const pg of p.pages)
        for (const [i, k] of pg.keys.entries()) {
          if (!isLCD(i)) continue;
          const c = document.createElement('canvas');
          const [width, height] = dimensions(i, copy);
          await paint(c, k, width, copy.rotation, height);
          for (let q = 94; q >= 24; q -= 10) {
            k.jpeg = c.toDataURL('image/jpeg', q / 100).split(',')[1];
            if (k.jpeg.length <= 12000) break;
          }
        }
    await api('save', { config: copy, revision: rev });
    rev++;
    if (version === changeID) {
      dirty = false;
      $('#saved').textContent = 'Saved locally';
    } else $('#saved').textContent = 'Unsaved changes';
  } catch (e) {
    dirty = true;
    toast(e.message);
    $('#saved').textContent = 'Save failed';
  } finally {
    busy = false;
    $('#save').disabled = !dirty;
  }
}
$('#save').onclick = apply;
async function paint(canvas, k, size = 192, rotation = 0, height = size) {
  canvas.width = size;
  canvas.height = height;
  const ctx = canvas.getContext('2d');
  ctx.fillStyle = '#101114';
  ctx.fillRect(0, 0, size, height);
  const side = Math.min(size, height);
  ctx.translate((size - side) / 2, (height - side) / 2);
  ctx.scale(side / 96, side / 96);
  ctx.translate(48, 48);
  ctx.rotate((rotation * Math.PI) / 180);
  ctx.translate(-48, -48);
  const bg = ctx.createLinearGradient(0, 0, 96, 96);
  bg.addColorStop(0, k.kind === 'none' ? '#191a1d' : '#141517');
  bg.addColorStop(1, '#0a0b0e');
  ctx.fillStyle = bg;
  ctx.fillRect(0, 0, 96, 96);
  if (k.kind === 'none' && !k.art && !k.label && k.icon === 'none') return;
  ctx.fillStyle = k.color + '23';
  ctx.fillRect(0, 0, 96, 96);
  if (k.art) {
    const img = new Image();
    img.src = k.art;
    await img.decode();
    if (usesAppIcon(k)) {
      const side = k.label ? 61 : 88;
      ctx.drawImage(img, (96 - side) / 2, 4, side, side);
    } else ctx.drawImage(img, 0, 0, 96, 96);
    if (k.label && !usesAppIcon(k)) {
      ctx.fillStyle = '#000b';
      ctx.fillRect(0, 65, 96, 31);
    }
  } else if (k.icon !== 'none') {
    ctx.save();
    ctx.translate(48, k.label ? 36 : 48);
    ctx.scale(1.68, 1.68);
    ctx.translate(-12, -12);
    ctx.strokeStyle = k.color;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';
    ctx.lineWidth = 1.9;
    ctx.stroke(new Path2D(paths[k.icon] || ''));
    ctx.restore();
  }
  ctx.fillStyle = '#fff';
  ctx.font = 'bold 14px "Segoe UI",sans-serif';
  ctx.textAlign = 'center';
  ctx.fillText(k.label, 48, k.icon === 'none' && !k.art ? 53 : 84, 88);
}
// A relative encoder has no absolute angle. Animate one visual step per
// detent, preserving the current angle across selection and page redraws.
const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)');
const dialMotion = new Map();
function attachRotor(button, index) {
  const rotor = document.createElement('span');
  rotor.className = 'rotor';
  rotor.setAttribute('aria-hidden', 'true');
  button.append(rotor);
  let motion = dialMotion.get(index);
  if (!motion) {
    motion = { angle: 0, steps: [], frame: 0 };
    dialMotion.set(index, motion);
  }
  motion.rotor = rotor;
  rotor.style.transform = 'rotate(' + motion.angle + 'deg)';
}

function turnDial(index, delta) {
  const motion = dialMotion.get(index);
  if (!motion) return;
  // Coalesce adjacent turns, but show a reversal even when both
  // directions arrive together in the same USB burst.
  const last = motion.steps.length - 1;
  if (last >= 0 && Math.sign(motion.steps[last]) === delta) motion.steps[last] += delta;
  else motion.steps.push(delta);
  if (motion.frame) return;
  let previous = performance.now();
  function advance(now) {
    const elapsed = Math.max(0, now - previous);
    previous = now;
    const pending = motion.steps;
    if (reduceMotion.matches || document.hidden || elapsed > 250 || pending.length > 5) {
      motion.angle += pending.reduce((sum, n) => sum + n, 0) * 15;
      pending.length = 0;
    } else {
      // Exponential settling is independent of the screen refresh rate.
      // Speed up a queued change of direction to avoid trailing the hand.
      const fraction = 1 - Math.exp(-elapsed / (pending.length > 1 ? 13 : 38));
      const amount = Math.abs(pending[0]) < 0.015 ? pending[0] : pending[0] * fraction;
      motion.angle += amount * 15;
      pending[0] -= amount;
      if (pending[0] === 0) pending.shift();
    }
    if (!pending.length) motion.angle = Math.round(motion.angle) % 360;
    motion.rotor.style.transform = 'rotate(' + motion.angle + 'deg)';
    motion.frame = pending.length ? requestAnimationFrame(advance) : 0;
  }
  motion.frame = requestAnimationFrame(advance);
}

function showInput(index) {
  if (isDial(index) && gesture(index) !== 1) {
    turnDial(dialIndex(index), gesture(index) === 0 ? -1 : 1);
    return;
  }
  const button = $('[data-index="' + index + '"]');
  if (!button) return;
  button.classList.add('hit');
  clearTimeout(button.hitTimer);
  button.hitTimer = setTimeout(() => button.classList.remove('hit'), 200);
}

function drawDeck() {
  $('#profileMenu').innerHTML =
    icon('stack') + '<span>' + esc(profile().name) + '</span>' + icon('down', 15);
  $('#brightness').value = cfg.brightness;
  $('output').textContent = cfg.brightness + '%';
  $('#deck').dataset.model = model.ID;
  $('#deck').classList.toggle('multi', model.ID !== 'n3');
  $('#deck').style.setProperty('--columns', model.Columns);
  $('#extra').innerHTML = '';
  $('#pad').innerHTML = '';
  $('#dials').innerHTML = '';
  page().keys.forEach((k, i) => {
    if (isDial(i) && gesture(i) !== 1) return;
    const b = document.createElement('button');
    const active = i === selected || (isDial(i) && dialIndex(selected) === dialIndex(i));
    b.className = (isDial(i) ? 'dial' : isLCD(i) ? 'lcd' : 'round') + (active ? ' selected' : '');
    b.dataset.index = i;
    if (isDial(i)) attachRotor(b, dialIndex(i));
    b.title = control(i) + ' · ' + (k.label || nameOf(k));
    if (isDial(i))
      b.title =
        control(i) +
        ' · ' +
        page()
          .keys.slice(i - 1, i + 2)
          .map((x, j) => direction(j) + ': ' + (x.label || nameOf(x)))
          .join(' · ');
    b.setAttribute('aria-label', b.title);
    if (isLCD(i)) {
      const c = document.createElement('canvas');
      b.append(c);
      const { Width, Height } = output(i);
      if (Width !== Height) {
        b.classList.add('wide');
        paint(c, k, Width, 0, Height);
      } else paint(c, k);
    } else if (!isDial(i)) {
      b.innerHTML = icon(k.icon);
      if (['xl', 'mini', 'n4', 'n4pro'].includes(model.ID)) {
        b.classList.add('named');
        b.append(document.createTextNode(control(i)));
      }
    }
    b.onclick = () => {
      selected = i;
      drawDeck();
      edit();
    };
    b.ondragover = (e) => {
      e.preventDefault();
      b.classList.add('over');
    };
    b.ondragleave = () => b.classList.remove('over');
    b.ondrop = (e) => {
      e.preventDefault();
      b.classList.remove('over');
      const type = e.dataTransfer.getData('application/dialtone');
      if (!Object.hasOwn(actions, type)) return;
      if (!active) selected = i;
      assign(type);
    };
    $(isDial(i) ? '#dials' : isLCD(i) || model.ID === 'n3' ? '#pad' : '#extra').append(b);
  });
  const pages = profile().pages;
  $('#pages').innerHTML =
    btn('before', 'left', 'Previous page') +
    pages
      .map(
        (p, i) =>
          '<button class="' +
          (p === page() ? 'active' : '') +
          '" data-page="' +
          p.id +
          '" title="Page ' +
          (i + 1) +
          '">' +
          (i + 1) +
          '</button>',
      )
      .join('') +
    btn('after', 'right', 'Next page') +
    '<i></i>' +
    btn('addPage', 'plus', 'Add page') +
    btn('delPage', 'trash', 'Delete this page');
  $('#pages')
    .querySelectorAll('[data-page]')
    .forEach((b) => (b.onclick = () => switchTo(b.dataset.page)));
  $('#before').onclick = () => turn(-1);
  $('#after').onclick = () => turn(1);
  $('#before').disabled = $('#after').disabled = $('#delPage').disabled = pages.length === 1;
  $('#addPage').onclick = () => {
    const p = blank();
    pages.push(p);
    switchTo(p.id);
  };
  $('#delPage').onclick = () => removePages(false);
}
function switchTo(id) {
  if (cfg.active === id) return;
  cfg.active = id;
  changed();
  drawDeck();
  edit();
}
function turn(delta) {
  const p = profile().pages;
  switchTo(p[(p.indexOf(page()) + delta + p.length) % p.length].id);
}
$('#brightness').oninput = (e) => {
  cfg.brightness = +e.target.value;
  $('output').textContent = cfg.brightness + '%';
  changed();
};
$('#sun').innerHTML = icon('sun');
$('#manage').innerHTML = icon('dots');
$('#settings').innerHTML = icon('gear', 20);
$('#find').insertAdjacentHTML('afterbegin', icon('search'));
$('#obsSetup').onclick = obsSetup;
$('#obsMark').innerHTML = icon('broadcast', 21);
$('#obsGear').innerHTML = icon('gear', 16);
function library() {
  const query = $('#find input').value.toLowerCase().trim();
  const panel = $('#library');
  panel.innerHTML = '';
  for (const [group, types] of Object.entries(groups)) {
    const list = types.filter((t) =>
      (actions[t][0] + ' ' + group + ' ' + (t === 'media' ? media.join(' ') : obsTerms[t] || ''))
        .toLowerCase()
        .includes(query),
    );
    if (!list.length) continue;
    const h = document.createElement('h3');
    h.textContent = group;
    panel.append(h);
    for (const t of list) {
      const [name, glyph, n] = actions[t],
        b = document.createElement('button');
      b.innerHTML =
        '<span class="badge" style="--bg:' +
        colors[n] +
        '40;--tone:' +
        colors[n] +
        ';--fg:' +
        ['#128260', '#784bc1', '#b84d16', '#2169b1', '#bc3259', '#996300'][n] +
        '">' +
        icon(glyph) +
        '</span>' +
        name +
        icon('grip', 16);
      b.draggable = true;
      b.ondragstart = (e) => e.dataTransfer.setData('application/dialtone', t);
      b.onclick = () => assign(t);
      panel.append(b);
    }
  }
  if (!panel.children.length) panel.textContent = 'No matching actions';
}
$('#find input').oninput = library;
function assign(type) {
  const [name, glyph, c, val] = actions[type];
  const k = key(
    ['mute', 'volume'].includes(type) ? 'media' : type,
    type === 'none' ? '' : type === 'media' ? val : name,
    glyph,
    c,
    val,
  );
  if (Object.hasOwn(obsShortcuts, type)) {
    k.kind = 'obs';
    const binding = JSON.parse(k.value);
    if (type === 'ToggleInputMute' && isDial(selected) && gesture(selected) !== 1) {
      binding.op = 'AdjustVolume';
      binding.db = gesture(selected) === 0 ? -1 : 1;
      k.value = JSON.stringify(binding);
      k.icon = 'volume';
    }
    k.label = obsTitle(binding);
  }
  if (type === 'open' && isLCD(selected)) {
    k.label = '';
    k.appIcon = true;
  }
  if (type === 'page') k.value = profile().pages.find((p) => p !== page())?.id || cfg.active;
  if (type === 'macro') k.steps = [{ kind: 'hotkey', value: '' }];
  page().keys[selected] = k;
  changed();
  drawDeck();
  edit();
}
function capture(e) {
  if (e.code === 'Tab' && !e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey) return;
  e.preventDefault();
  if (/^(Control|Shift|Alt|Meta)/.test(e.code)) return;
  const code = e.code.replace(/^Key|^Digit|^Arrow/, '').replace(/^Escape$/, 'Esc');
  if (
    !/^([A-Z0-9]|F([1-9]|1[0-9]|2[0-4])|Enter|Esc|Space|Tab|Backspace|Delete|Insert|Home|End|PageUp|PageDown|Left|Up|Right|Down|PrintScreen|Minus|Equal|Comma|Period|Slash|Semicolon|Quote|BracketLeft|BracketRight|Backslash|Backquote)$/.test(
      code,
    )
  ) {
    toast('This key is unsupported');
    return;
  }
  e.target.value = [
    e.ctrlKey && 'Ctrl',
    e.altKey && 'Alt',
    e.shiftKey && 'Shift',
    e.metaKey && 'Win',
    code,
  ]
    .filter(Boolean)
    .join('+');
  e.target.dispatchEvent(new Event('input'));
}
function valueField(container, s) {
  if (s.kind === 'obs') return obsField(container, s);
  const val = esc(s.value);
  const lcdField = isLCD(selected) && s === current();
  if (s.kind === 'media')
    container.innerHTML = '<select aria-label="Media command">' + options(media, s.value) + '</select>';
  if (s.kind === 'open')
    container.innerHTML =
      '<input aria-label="Local path" placeholder="Full path to an app, file or folder" value="' +
      val +
      '"><button>Browse</button>';
  if (s.kind === 'text')
    container.innerHTML =
      '<textarea aria-label="Text to type" placeholder="Text to type" maxlength="1024" rows="2">' +
      val +
      '</textarea>';
  if (s.kind === 'web')
    container.innerHTML =
      '<input aria-label="Website URL" placeholder="https://example.com" value="' + val + '">';
  if (s.kind === 'hotkey')
    container.innerHTML =
      '<input aria-label="Record shortcut" placeholder="Press your shortcut" readonly value="' +
      val +
      '"><button title="Type a shortcut manually">' +
      icon('edit', 16) +
      '</button>';
  if (s.kind === 'delay')
    container.innerHTML =
      '<input aria-label="Delay in milliseconds" type="number" min="0" max="10000" value="' + val + '">';
  if (s.kind === 'page')
    container.innerHTML =
      '<select aria-label="Destination">' +
      cfg.profiles
        .map((p) =>
          p.pages
            .map(
              (pg, i) =>
                '<option value="' +
                pg.id +
                '" ' +
                (s.value === pg.id ? 'selected' : '') +
                '>' +
                esc(p.name) +
                ' · Page ' +
                (i + 1) +
                '</option>',
            )
            .join(''),
        )
        .join('') +
      '</select>';
  const input = container.firstElementChild;
  if (!input) return;
  input.oninput = () => {
    const old = s.value;
    if (s.kind === 'open' && /^".*"$/.test(input.value.trim()))
      input.value = input.value.trim().slice(1, -1);
    s.value = input.value;
    if (lcdField && usesAppIcon(s) && old !== s.value) refreshAppIcon(s, 250);
    if (s === current() && s.kind === 'media') {
      if (s.label === old || s.label === 'Volume') {
        s.label = s.value;
        $('#label').value = s.value;
      }
      s.icon =
        {
          Mute: 'mute',
          'Next track': 'nextTrack',
          'Previous track': 'prevTrack',
          'Volume up': 'volume',
          'Volume down': 'volume',
        }[s.value] || 'media';
      redraw();
    }
    changed();
  };
  if (s.kind === 'hotkey') {
    input.onkeydown = capture;
    container.lastElementChild.onclick = () => {
      input.readOnly = !input.readOnly;
      input.onkeydown = input.readOnly ? capture : null;
      input.placeholder = input.readOnly ? 'Press your shortcut' : 'Ctrl+Shift+A';
      input.focus();
      input.select();
      toast(input.readOnly ? 'Press your shortcut' : 'Type a shortcut, such as Win+Shift+S');
    };
  }
  if (s.kind === 'open')
    container.lastElementChild.onclick = async () => {
      const path = await api('browse');
      if (path && input.isConnected) {
        input.value = path;
        input.oninput();
        if (lcdField && usesAppIcon(s)) requestIcon(s);
      }
    };
}
function redraw() {
  drawDeck();
  if (isLCD(selected)) {
    const canvas = document.createElement('canvas');
    $('#preview').replaceChildren(canvas);
    paint(canvas, current());
  }
}
function edit() {
  const k = current(),
    lcd = isLCD(selected),
    dial = isDial(selected);
  let html =
    '<div class="title"><h2>' +
    control(selected) +
    '</h2><span class="pill">' +
    nameOf(k) +
    '</span><div class="grow"></div><button id="test">' +
    icon('play', 14) +
    ' Test</button>' +
    btn('clear', 'trash', 'Clear assignment', 'quiet danger') +
    '</div>';
  if (dial)
    html +=
      '<div class="row tabs">' +
      [0, 1, 2]
        .map(
          (i) =>
            '<button data-dir="' +
            i +
            '" class="' +
            (i === gesture(selected) ? 'active' : '') +
            '">' +
            direction(i) +
            '</button>',
        )
        .join('') +
      '</div>';
  html += '<div class="design">';
  if (lcd)
    html +=
      '<div class="appearance"><button id="preview" title="Change icon"><canvas></canvas></button><button class="quiet" id="changeIcon">' +
      icon('edit', 14) +
      ' Edit icon</button></div>';
  html +=
    '<div class="fields"><label class="field">Title<input id="label" maxlength="24" placeholder="Optional title" value="' +
    esc(k.label) +
    '"></label>';
  const hasValue = !['macro', 'none', 'prev', 'next'].includes(k.kind);
  if (lcd)
    html +=
      '<div class="field">Icon color<div class="swatches">' +
      colors
        .map(
          (c) =>
            '<button aria-label="Color ' +
            c +
            '" class="' +
            (k.color === c ? 'active' : '') +
            '" data-color="' +
            c +
            '" style="background:' +
            c +
            '"></button>',
        )
        .join('') +
      '<label title="Custom color">' +
      icon('plus', 14) +
      '<input aria-label="Custom color" type="color" value="' +
      k.color +
      '"></label></div></div>';
  if (hasValue)
    html +=
      '<div class="field ' +
      (lcd || k.kind === 'obs' ? 'full' : '') +
      '"><div class="row">' +
      {
        obs: 'OBS command',
        hotkey: 'Shortcut',
        media: 'Command',
        web: 'URL',
        open: 'App, file or folder',
        text: 'Text to type',
        page: 'Destination',
      }[k.kind] +
      (lcd && k.kind === 'open' ? '<span id="icon-status" class="note" role="status"></span>' : '') +
      '</div><div class="row" id="value"></div></div>';
  if (model.ID.startsWith('293s') && (selected + 1) % 6 === 0)
    html +=
      '<p class="note full">Side display. Some revisions show artwork here without sending button presses.</p>';
  if (k.kind === 'none')
    html += '<p class="note full">Choose an action from the library to assign this control.</p>';
  if (k.kind === 'macro')
    html +=
      '<div class="steps full"></div><button id="addStep">' + icon('plus', 16) + ' Add step</button>';
  $('#editor').innerHTML = html + '</div></div>';
  $('#label').oninput = (e) => {
    k.label = e.target.value;
    changed();
    redraw();
  };
  $('#clear').onclick = () => assign('none');
  $('#test').disabled = $('#clear').disabled = k.kind === 'none';
  $('#test').onclick = async () => {
    if (k.kind === 'page') return switchTo(k.value);
    if (k.kind === 'prev' || k.kind === 'next') return turn(k.kind === 'next' ? 1 : -1);
    if (k.kind === 'obs' || k.steps?.some((s) => s.kind === 'obs')) {
      if (!obsState.Connected) return obsSetup();
      if (!confirm('Run this in OBS now? This can change your live output, start or stop streaming, or affect recordings.')) return;
    }
    if (k.kind === 'text' || k.kind === 'hotkey' || k.kind === 'macro') {
      if (!confirm('Run this action in 3 seconds? Switch to the target window after clicking OK.'))
        return;
      toast('Testing in 3 seconds…');
      await new Promise((r) => setTimeout(r, 3000));
    }
    await api('test', { key: k });
    toast('Action queued');
  };
  if (lcd) {
    paint($('#preview canvas'), k);
    $('#changeIcon').onclick = $('#preview').onclick = iconPicker;
    document.querySelectorAll('[data-color]').forEach(
      (b) =>
        (b.onclick = () => {
          k.color = b.dataset.color;
          changed();
          drawDeck();
          edit();
        }),
    );
    $('.swatches input').oninput = (e) => {
      k.color = e.target.value;
      changed();
      redraw();
      $('.swatches .active')?.classList.remove('active');
    };
  }
  if (dial)
    document.querySelectorAll('[data-dir]').forEach(
      (b) =>
        (b.onclick = () => {
          selected = selected - gesture(selected) + Number(b.dataset.dir);
          edit();
        }),
    );
  if (lcd && k.kind === 'open') iconStatus(k);
  if (hasValue) valueField($('#value'), k);
  if (k.kind === 'macro') {
    k.steps.forEach((s, i) => {
      const row = document.createElement('div');
      row.className = 'row';
      row.innerHTML =
        '<select aria-label="Step ' +
        (i + 1) +
        '" class="kind">' +
        ['hotkey', 'open', 'web', 'text', 'media', 'obs', 'delay']
          .map(
            (t) =>
              '<option value="' +
              t +
              '" ' +
              (s.kind === t ? 'selected' : '') +
              '>' +
              actions[t][0] +
              '</option>',
          )
          .join('') +
        '</select><div class="row grow"></div>' +
        btn('remove' + i, 'minus', 'Remove step');
      row.firstChild.onchange = (e) => {
        s.kind = e.target.value;
        s.value = actions[s.kind][3];
        changed();
        edit();
      };
      valueField(row.children[1], s);
      row.lastChild.disabled = k.steps.length === 1;
      row.lastChild.onclick = () => {
        k.steps.splice(i, 1);
        changed();
        edit();
      };
      $('.steps').append(row);
    });
    $('#addStep').disabled = k.steps.length >= 24;
    $('#addStep').onclick = () => {
      k.steps.push({ kind: 'delay', value: '500' });
      changed();
      edit();
    };
  }
}
function iconPicker() {
  const k = current();
  modal(
    'Choose an icon',
    (k.kind === 'open' ? '<button id="useAppIcon">' + icon('open') + ' Use Windows icon</button>' : '') +
      '<div class="icons">' +
      Object.keys(paths)
        .filter((n) => !['grip', 'dots', 'none'].includes(n))
        .map((n) => '<button data-icon="' + n + '" title="' + n + '">' + icon(n, 23) + '</button>')
        .join('') +
      '</div><div class="row"><button id="upload">' +
      icon('upload') +
      ' Upload image</button><button data-icon="none">Title only</button><input hidden type="file" accept="image/png,image/jpeg,image/webp"></div><p class="note">Images are cropped to a square. Clear the title to show the whole image.</p>',
  );
  if (k.kind === 'open')
    $('#useAppIcon').onclick = () => {
      dialog.close();
      changed();
      refreshAppIcon(k);
    };
  function finish(glyph, art) {
    iconJobs.delete(k);
    if (k.kind === 'open') k.appIcon = false;
    k.icon = glyph;
    k.art = art;
    dialog.close();
    changed();
    drawDeck();
    edit();
  }
  document
    .querySelectorAll('[data-icon]')
    .forEach((b) => (b.onclick = () => finish(b.dataset.icon, '')));
  const file = $('#modal input');
  $('#upload').onclick = () => file.click();
  file.onchange = async () => {
    const f = file.files[0];
    if (!f) return;
    if (f.size > 10 * 1024 * 1024 || !['image/png', 'image/jpeg', 'image/webp'].includes(f.type))
      return toast('Choose a PNG, JPEG or WebP up to 10 MB.');
    const img = await createImageBitmap(f),
      s = Math.min(img.width, img.height);
    const c = document.createElement('canvas');
    c.width = c.height = 144;
    c.getContext('2d').drawImage(img, (img.width - s) / 2, (img.height - s) / 2, s, s, 0, 0, 144, 144);
    img.close();
    finish('none', c.toDataURL());
  };
}
function profiles() {
  modal(
    'Profiles',
    cfg.profiles
      .map(
        (p, i) =>
          '<div class="row"><button data-p="' +
          i +
          '" class="grow ' +
          (p === profile() ? 'choice' : '') +
          '">' +
          icon('stack') +
          esc(p.name) +
          '</button>' +
          btn('rename' + i, 'edit', 'Rename') +
          btn('copy' + i, 'copy', 'Duplicate') +
          btn('delete' + i, 'trash', 'Delete', 'danger') +
          '</div>',
      )
      .join('') +
      '<div class="row"><input id="name" placeholder="New profile name" maxlength="32"><button id="new" class="primary">Create</button></div>',
  );
  function valid(name) {
    if (
      !name ||
      name.length > 32 ||
      cfg.profiles.some((p) => p.name.toLowerCase() === name.toLowerCase())
    ) {
      toast('Use a unique name of 1–32 characters.');
      return false;
    }
    return true;
  }
  cfg.profiles.forEach((p, i) => {
    $('[data-p="' + i + '"]').onclick = () => {
      dialog.close();
      switchTo(p.pages[0].id);
    };
    $('#rename' + i).onclick = () => {
      const n = prompt('Profile name', p.name)?.trim();
      if (n && n !== p.name && valid(n)) {
        p.name = n;
        changed();
        drawDeck();
        profiles();
      }
    };
    $('#copy' + i).onclick = () => {
      const n = prompt('Name for the copy', p.name + ' copy')?.trim();
      if (!n || !valid(n)) return;
      const copy = structuredClone(p),
        ids = new Map(copy.pages.map((pg) => [pg.id, crypto.randomUUID()]));
      copy.name = n;
      for (const pg of copy.pages) {
        pg.id = ids.get(pg.id);
        for (const k of pg.keys) if (k.kind === 'page' && ids.has(k.value)) k.value = ids.get(k.value);
      }
      cfg.profiles.push(copy);
      dialog.close();
      switchTo(copy.pages[0].id);
    };
    $('#delete' + i).disabled = cfg.profiles.length === 1;
    $('#delete' + i).onclick = () => removePages(true, p);
  });
  $('#new').onclick = () => {
    const name = $('#name').value.trim();
    if (!valid(name)) return;
    const pg = blank();
    cfg.profiles.push({ name, pages: [pg] });
    dialog.close();
    switchTo(pg.id);
  };
}
function removePages(all, p = profile()) {
  if (
    !confirm(
      'Delete ' + (all ? 'profile “' + p.name + '”' : 'this page') + ' and clear all links to it?',
    )
  )
    return;
  const removed = new Set(all ? p.pages.map((x) => x.id) : [cfg.active]);
  if (all) cfg.profiles.splice(cfg.profiles.indexOf(p), 1);
  else p.pages.splice(p.pages.indexOf(page()), 1);
  if (removed.has(cfg.active)) cfg.active = (all ? cfg.profiles[0] : p).pages[0].id;
  for (const profile of cfg.profiles)
    for (const pg of profile.pages)
      pg.keys = pg.keys.map((k) => (k.kind === 'page' && removed.has(k.value) ? key() : k));
  dialog.close();
  changed();
  drawDeck();
  edit();
}
$('#profileMenu').onclick = $('#manage').onclick = profiles;
let appearance;
function showAppearance(style) {
  const theme = $('#theme');
  document.documentElement.dataset.theme = style.dark ? 'dark' : 'light';
  theme.setAttribute('aria-pressed', String(style.dark));
  theme.title = style.dark ? 'Switch to light mode' : 'Switch to dark mode';
  theme.innerHTML = icon(style.dark ? 'sun' : 'moon', 20);
  const finish = style.white ? 'white' : 'black';
  $('#deck').dataset.finish = finish;
  $('#finish input[value="' + finish + '"]').checked = true;
}
async function changeAppearance(patch) {
  const controls = document.querySelectorAll('#theme, #finish input');
  const focused = document.activeElement;
  controls.forEach((control) => (control.disabled = true));
  showAppearance({ ...appearance, ...patch });
  try {
    appearance = await api('appearance', patch);
  } catch (err) {
    toast(err.message);
  } finally {
    showAppearance(appearance);
    controls.forEach((control) => (control.disabled = false));
    if (document.activeElement === document.body && focused.matches('#theme, #finish input'))
      focused.focus({ preventScroll: true });
  }
}
function settings() {
  modal(
    'MiraBox ' + model.Name,
    '<p><strong>' +
      (status.Online ? 'Connected' : 'Disconnected') +
      '</strong> ' +
      esc(status.Device) +
      '</p><p class="note">' +
      esc(
        status.Detail ||
          'Dialtone is connected to the USB interface. Keep it running in the system tray.',
      ) +
      '</p><label class="row login"><input type="checkbox" id="startup" disabled>Start Dialtone when I sign in to Windows</label><p class="note" id="startupNote">Checking startup setting…</p>' +
      (model.ID === 'n3' || model.ID === 'h1pro'
        ? '<label class="row login"><input type="checkbox" id="legacy" ' +
          (cfg.legacy ? 'checked' : '') +
          '>Legacy display format (' +
          (model.ID === 'n3' ? '60' : '70') +
          ' px)</label>'
        : '') +
      '<div class="row"><button id="pause"></button><span id="event" class="note"></span></div><p class="note">Pause new dock actions to check which control you press. Running macros continue.</p><label class="field">LCD image rotation<select id="rotation">' +
      [0, 90, 180, 270]
        .map(
          (d) =>
            '<option ' +
            (d === cfg.rotation ? 'selected' : '') +
            ' value="' +
            d +
            '">' +
            d +
            '° clockwise</option>',
        )
        .join('') +
      '</select></label><p class="note">Apply changes to save this layout on your PC and update the connected dock. Closing this tab leaves Dialtone running in the tray.</p><button id="exit" class="danger">' +
      icon('power') +
      ' Quit Dialtone</button>',
  );
  diagnostics(status);
  const box = $('#startup'),
    note = $('#startupNote');
  const startupSetting = async (enabled) => {
    box.disabled = true;
    try {
      box.checked = await api('startup', { enabled });
      box.disabled = false;
      note.textContent = box.checked
        ? 'Starts in the tray without opening a browser.'
        : 'Off. Changes to this setting take effect immediately.';
    } catch (err) {
      if (enabled !== undefined) {
        box.checked = !enabled;
        box.disabled = false;
      }
      note.textContent = 'Could not access Windows startup. ' + err.message;
    }
  };
  startupSetting();
  box.onchange = () => startupSetting(box.checked);
  if ($('#legacy'))
    $('#legacy').onchange = (e) => {
      cfg.legacy = e.target.checked;
      cfg.rotation = cfg.legacy ? 0 : model.Rotation;
      $('#rotation').value = cfg.rotation;
      changed();
    };
  $('#pause').onclick = async () => {
    await api('pause', { paused: !status.Paused });
    update(await api('status', { after: status.Event }));
  };
  $('#rotation').onchange = (e) => {
    cfg.rotation = Number(e.target.value);
    changed();
  };
  $('#exit').onclick = async () => {
    if (dirty && !confirm('Discard unapplied changes and quit?')) return;
    await api('quit');
    dirty = false;
    ready = false;
    dialog.close();
    document.body.innerHTML =
      '<header><strong>Dialtone has stopped. You can close this tab.</strong></header>';
  };
}
$('#connection').onclick = $('#settings').onclick = settings;
function diagnostics(st) {
  if (!$('#pause')) return;
  $('#pause').textContent = st.Paused ? 'Resume actions' : 'Pause actions';
  $('#event').textContent = st.Event
    ? control(st.Input) + (isDial(st.Input) ? ' · ' + direction(gesture(st.Input)) : '')
    : 'No input yet';
}
function update(st) {
  if (ready && st.Event < status.Event) return;
  diagnostics(st);
  showOBS(st.OBS);
  $('#connection').classList.toggle('on', st.Online);
  $('#connection span').textContent = st.Paused
    ? 'Actions paused'
    : st.Online
      ? 'Connected'
      : 'Disconnected';
  $('#connection').title = st.Detail || st.Device;
  if (ready && st.Alert !== status.Alert) toast(st.Message);
  if (!dirty && !busy && st.Revision === rev && st.Active && st.Active !== cfg.active) {
    cfg.active = st.Active;
    drawDeck();
    edit();
  }
  if (ready && st.Event > status.Event) {
    const count = st.Event - status.Event;
    // A settings refresh can overlap the normal status request.
    // Only play events this tab has not already handled.
    const batch = st.Inputs || [st.Input];
    for (const index of batch.slice(-count)) showInput(index);
  }
  status = st;
}
async function poll() {
  if (!ready) return;
  try {
    const st = await api('status', { after: status.Event, wait: true });
    if (!ready) return;
    if (st.Attached && st.Attached !== model.ID && st.Attached !== status.Attached) {
      if (!dirty && !busy) {
        chooseModel(st.Attached);
        return;
      }
      toast('A different dock is connected. Save your draft before switching models.');
    }
    if (!dirty && !busy && st.Revision > rev) {
      location.reload();
      return;
    }
    if (st.Revision < rev) {
      setTimeout(poll, 400);
      return;
    }
    update(st);
    setTimeout(poll, 0);
    return;
  } catch {
    if (!ready) return;
    $('#connection span').textContent = 'Controller stopped';
    $('#connection').classList.remove('on');
  }
  setTimeout(poll, 400);
}
function chooseModel(id) {
  if (busy || (dirty && !confirm('Discard unapplied changes and switch models?'))) {
    $('#model').value = model.ID;
    return;
  }
  dirty = false;
  sessionStorage.setItem('model', id);
  location.reload();
}
async function init() {
  try {
    const data = await api('state');
    model = data.model;
    catalog = data.models;
    appearance = data.appearance;
    showAppearance(appearance);
    $('#theme').disabled = false;
    $('#theme').onclick = () => changeAppearance({ dark: !appearance.dark });
    $('#finish').onchange = (e) => changeAppearance({ white: e.target.value === 'white' });
    document.title = 'Dialtone · MiraBox ' + model.Name;
    $('#model').innerHTML = catalog
      .map((m) => '<option value="' + m.ID + '">MiraBox ' + esc(m.Name) + '</option>')
      .join('');
    $('#model').value = model.ID;
    $('#model').onchange = (e) => chooseModel(e.target.value);
    cfg = data.config || defaults(data.status);
    cfg.model = model.ID;
    rev = data.status.Revision;
    update(data.status);
    drawDeck();
    edit();
    library();
    if (!data.config) await apply();
    else loadAppIcons();
    ready = true;
    poll();
  } catch (e) {
    modal(
      'Cannot start the editor',
      '<p>' + esc(e.message) + '</p><p>Reopen Dialtone from the Windows tray or start Dialtone.exe.</p>',
    );
  }
}
init();
