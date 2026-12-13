'use strict';

// Each group supplies a shortcut in the action library. The command picker
// also offers all other commands, including when editing a multi-action.
const obsCommands = {
  'Switch scene': {
    SetCurrentProgramScene: ['Switch scene', 'screen', 3, 'scene'],
    SetCurrentPreviewScene: ['Preview scene', 'screen', 1, 'scene'],
  },
  'Streaming': {
    ToggleStream: ['Toggle stream', 'broadcast', 4],
    StartStream: ['Start stream', 'broadcast', 4],
    StopStream: ['Stop stream', 'broadcast', 4],
  },
  'Recording': {
    ToggleRecord: ['Toggle recording', 'record', 4],
    StartRecord: ['Start recording', 'record', 4],
    StopRecord: ['Stop recording', 'record', 4],
    ToggleRecordPause: ['Pause / resume', 'pause', 5],
    PauseRecord: ['Pause recording', 'pause', 5],
    ResumeRecord: ['Resume recording', 'play', 0],
  },
  'Audio input': {
    ToggleInputMute: ['Toggle mute', 'mic', 0, 'input'],
    MuteInput: ['Mute input', 'mute', 4, 'input'],
    UnmuteInput: ['Unmute input', 'mic', 0, 'input'],
    AdjustVolume: ['Adjust volume', 'volume', 3, 'input', 'db'],
  },
  'Source visibility': {
    ToggleSource: ['Toggle source', 'eye', 2, 'scene', 'source'],
    ShowSource: ['Show source', 'eye', 0, 'scene', 'source'],
    HideSource: ['Hide source', 'eye', 4, 'scene', 'source'],
  },
  'Replay buffer': {
    SaveReplayBuffer: ['Save replay', 'replay', 5],
    ToggleReplayBuffer: ['Toggle replay buffer', 'replay', 5],
    StartReplayBuffer: ['Start replay buffer', 'replay', 5],
    StopReplayBuffer: ['Stop replay buffer', 'replay', 5],
  },
  'Studio Mode': {
    ToggleStudioMode: ['Toggle Studio Mode', 'video', 1],
    StudioOn: ['Enable Studio Mode', 'video', 1],
    StudioOff: ['Disable Studio Mode', 'video', 1],
  },
  'Transitions': {
    TriggerStudioModeTransition: ['Transition to program', 'transition', 3],
    SetCurrentSceneTransition: ['Select transition', 'transition', 3, 'transition'],
  },
};
const obsOps = Object.assign({}, ...Object.values(obsCommands));
const obsShortcuts = {};
const obsTerms = {};
for (const [group, commands] of Object.entries(obsCommands)) {
  const op = Object.keys(commands)[0];
  const [, glyph, color] = commands[op];
  obsShortcuts[op] = [group, glyph, color, JSON.stringify({ op })];
  obsTerms[op] = Object.values(commands).map(([name]) => name).join(' ');
}

let obsState = {};
function showOBS(st) {
  if (!st) return;
  const connected = st.Connected;
  const button = $('#obsSetup');
  const flags = [st.Live && 'LIVE', st.Recording && (st.Paused ? 'PAUSED' : 'REC'),
    st.Replay && 'REPLAY', st.Studio && 'STUDIO'].filter(Boolean);
  const line = connected ? (st.Scene || 'Connected') : st.Enabled ? 'Reconnecting…' : 'Connect';
  button.classList.toggle('connected', connected);
  button.title = st.Problem || 'OBS Studio · ' + line;
  $('#obsScene').textContent = line;
  $('#obsFlags').textContent = flags.join(' · ');
  $('#obsFlags').classList.toggle('active', st.Live || st.Recording);
  const changedConnection = connected !== obsState.Connected || st.Port !== obsState.Port;
  obsState = st;
  if (changedConnection) {
    document.querySelectorAll('.obsFields').forEach((el) => el.refresh?.());
  }
}

function obsSetup() {
  const st = obsState;
  modal('OBS Studio', `
    <p class="note">In OBS Studio 28 or newer, open <strong>Tools → WebSocket Server Settings</strong>.
    Enable the server, keep authentication on and copy the password from <strong>Show Connect Info</strong>.</p>
    <label class="field">Server port on this PC<input id="obsPort" type="number" min="1" max="65535" value="${st.Port || 4455}"></label>
    <label class="field">WebSocket password<input id="obsPassword" type="password" autocomplete="off"
      placeholder="Password from OBS" maxlength="1024"></label>
    <label class="row login"><input type="checkbox" id="obsRemember" ${st.Remembered ? 'checked' : ''}>Remember for this Windows account</label>
    <p class="note" role="status" id="obsNote"></p>
    <div class="row"><button id="obsConnect" class="primary">${st.Connected ? 'Reconnect' : 'Connect'}</button>
    ${st.Enabled || st.Remembered ? '<button id="obsForget">Disconnect and forget</button>' : ''}</div>`);
  const note = $('#obsNote');
  note.textContent = st.Problem || (st.Connected
    ? 'Connected. Re-enter the password to change settings.'
    : 'Leave Remember off to keep the connection only until Dialtone quits.');
  const submit = async (enabled) => {
    const port = Number($('#obsPort').value);
    if (enabled && (!Number.isInteger(port) || port < 1 || port > 65535)) {
      note.textContent = 'Use a port between 1 and 65535.';
      return;
    }
    const login = { port, password: $('#obsPassword').value };
    const remember = $('#obsRemember').checked;
    const buttons = document.querySelectorAll('#obsConnect,#obsForget');
    buttons.forEach((el) => (el.disabled = true));
    note.textContent = enabled ? 'Connecting to OBS Studio…' : 'Disconnecting…';
    try {
      const state = await api('obs/connect', { enabled, login, remember });
      showOBS(state);
      if (note.isConnected) {
        $('#obsPassword').value = '';
        dialog.close();
      }
      toast(enabled ? 'Connected to OBS Studio' : 'OBS disconnected and settings cleared');
    } catch (e) {
      note.textContent = e.message;
      buttons.forEach((el) => (el.disabled = false));
    }
  };
  $('#obsConnect').onclick = () => submit(true);
  if ($('#obsForget')) $('#obsForget').onclick = () => submit(false);
  $('#obsPassword').onkeydown = (e) => {
    if (e.key === 'Enter') $('#obsConnect').click();
  };
  dialog.addEventListener('close', () => {
    if (note.isConnected) $('#obsPassword').value = '';
  }, { once: true });
}

function obsTitle(a) {
  if (a.op === 'SetCurrentProgramScene' && a.scene) return a.scene.slice(0, 24);
  if (a.op === 'AdjustVolume') return (a.db > 0 ? '+' : '') + a.db + ' dB';
  return obsOps[a.op][0];
}

function obsField(container, step) {
  const a = JSON.parse(step.value);
  const [name, glyph, , ...targets] = obsOps[a.op];
  const body = document.createElement('div');
  body.className = 'obsFields';
  container.replaceChildren(body);
  const picker = document.createElement('select');
  picker.setAttribute('aria-label', 'OBS command');
  for (const [group, entries] of Object.entries(obsCommands)) {
    const section = document.createElement('optgroup');
    section.label = group;
    for (const [op, [text]] of Object.entries(entries))
      section.append(new Option(text, op, false, op === a.op));
    picker.append(section);
  }
  body.append(picker);
  function commit() {
    const old = JSON.parse(step.value);
    step.value = JSON.stringify(a);
    if (step === current()) {
      if (step.label === obsTitle(old)) {
        step.label = obsTitle(a);
        $('#label').value = step.label;
      }
      if (step.icon === glyph) step.icon = obsOps[a.op][1];
      redraw();
    }
    changed();
  }
  picker.onchange = () => {
    a.op = picker.value;
    if (a.op === 'AdjustVolume' && !a.db)
      a.db = isDial(selected) && gesture(selected) === 0 ? -1 : 1;
    commit();
    obsField(container, step);
  };
  const labels = { scene: 'Scene', input: 'Audio input', source: 'Source', transition: 'Transition' };
  const note = document.createElement('span');
  note.className = 'note';
  const refresh = document.createElement('button');
  const lists = {};
  const inputs = {};
  let generation = 0;
  let timer;
  async function load(key, token) {
    const list = lists[key];
    list.replaceChildren();
    if (!obsState.Connected || (key === 'source' && !a.scene)) return;
    try {
      const names = await api('obs/list', { list: key, scene: a.scene });
      if (token !== generation || !body.isConnected) return;
      for (const item of names) list.append(new Option(item, item));
    } catch (err) {
      if (token === generation) note.textContent = err.message;
    }
  }
  for (const target of targets) {
    if (target === 'db') {
      const level = document.createElement('select');
      level.setAttribute('aria-label', 'Volume step');
      for (let i = -20; i <= 20; i++) if (i)
        level.append(new Option((i > 0 ? '+' : '') + i + ' dB', String(i), false, i === a.db));
      level.onchange = () => { a.db = Number(level.value); commit(); };
      body.append(level);
      continue;
    }
    const input = document.createElement('input');
    const list = document.createElement('datalist');
    list.id = 'obs-' + crypto.randomUUID();
    input.setAttribute('list', list.id);
    input.setAttribute('aria-label', 'OBS ' + labels[target]);
    input.placeholder = labels[target];
    input.autocomplete = 'off';
    input.maxLength = 256;
    input.value = a[target] || '';
    inputs[target] = input;
    lists[target] = list;
    input.oninput = () => {
      a[target] = input.value;
      if (target === 'scene' && inputs.source) {
        inputs.source.value = a.source = '';
        lists.source.replaceChildren();
        clearTimeout(timer);
        const token = ++generation;
        timer = setTimeout(() => {
          if (body.isConnected && generation === token) load('source', token);
        }, 250);
      }
      commit();
    };
    body.append(input, list);
  }
  const footer = document.createElement('div');
  footer.className = 'row obsFooter';
  footer.append(note, refresh);
  body.append(footer);
  body.refresh = () => {
    const token = ++generation;
    const online = obsState.Connected;
    note.textContent = !online ? 'Connect to OBS or enter names manually.' :
      a.op === 'SetCurrentPreviewScene' || a.op === 'TriggerStudioModeTransition' ? 'Requires Studio Mode.' :
      a.op === 'SaveReplayBuffer' ? 'Start the replay buffer before saving.' :
      targets.includes('input') ? 'Choose an input with audio in the OBS mixer.' :
      targets.length ? 'Choose a suggestion or enter the exact name.' : 'Connected to OBS Studio';
    refresh.hidden = online && !targets.length;
    refresh.title = refresh.textContent = online ? 'Refresh lists' : 'Connect OBS';
    refresh.onclick = online ? body.refresh : obsSetup;
    for (const target of Object.keys(lists)) load(target, token);
  };
  body.refresh();
}
