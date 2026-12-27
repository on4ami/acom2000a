// Koppelt het paneel (index.html) aan het Windows-programma. De instellingen worden door main.go ingevuld.
(() => {
  let saved = SETTINGS;
  Object.defineProperty(window, 'localStorage', { configurable: true, value: {
    getItem: () => saved,
    setItem: (k, v) => { saved = v; __save(v); }
  } });
  if (!navigator.clipboard) Object.defineProperty(navigator, 'clipboard', { configurable: true, value: {
    writeText: async t => {
      const a = document.createElement('textarea');
      a.value = t; document.body.append(a); a.select();
      const ok = document.execCommand('copy'); a.remove();
      if (!ok) throw Error('kopieren mislukt');
    }
  } });
  const procs = {}; let next = 1;
  window.__ev = (id, kind, data) => {
    const p = procs[id]; if (!p) return;
    if (kind === 'data') p.data?.(data);
    else { delete procs[id]; p.close?.(); }
  };
  const waiting = {};
  window.__mq = (id, error) => { const [ok, bad] = waiting[id]; delete waiting[id]; error ? bad(Error(error)) : ok(); };
  let teleState = () => {};
  window.__ts = error => teleState(error);
  let radio = {};
  window.__fm = (name, value) => radio.value?.(name, value);
  window.__fs = error => radio.state?.(error);
  const no = async () => {};
  const desktop = {
    fs: { mkdir: no, writeFile: no },
    os: { platform: async () => 'win32', homedir: async () => '' },
    permissions: { state: async () => 'granted', manage: no },
    version: 'VERSION',
    app: { dock: { setIcon: no } },
    mqtt: {
      password: s => __mqttpass(s),
      telemetry: (config, list) => __tele(config ? JSON.stringify(config) : '', list),
      onTelemetry: f => { teleState = f; },
      follow: (config, base, handlers) => { if (handlers) radio = handlers; return __follow(config ? JSON.stringify(config) : '', base || ''); },
      send: (config, event) => new Promise((ok, bad) => { const id = next++; waiting[id] = [ok, bad]; __mqtt(id, JSON.stringify(config), event); })
    },
    window: { setOptions: o => __ontop(!!o.alwaysOnTop), place: p => __place(p.width, p.height),
      getBounds: () => __bounds(),
      setBounds: async p => { const b = { ...await __bounds(), ...p }; await __setbounds(b.x, b.y, b.width, b.height); } },
    childProcess: { spawn(cmd, args) {
      const id = next++, h = procs[id] = {}, v = n => args[args.indexOf(n) + 1];
      __open(id, v('-Port'), +v('-Baud'), v('-Parity'), +v('-Data'), +v('-Stop'));
      return {
        stdin: { write: s => __write(id, s) },
        stdout: { on: (e, f) => { h.data = f; } },
        stderr: { on() {} },
        on: (e, f) => { if (e === 'close') h.close = f; },
        kill: () => __write(id, 'C\n')
      };
    } }
  };
  window.claude = { use: async n => n === 'desktop' ? desktop : null };
})();
