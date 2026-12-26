'use strict';
// 画面だけを確かめるための偽のバックエンド。Go も ente.exe も使わず、通信もしない。
(() => {
  const params = new URLSearchParams(location.search);
  let state = params.get('state') || 'setup';
  let hasPin = params.has('pin');
  let noCli = params.has('nocli');
  let settings = { autoLockMinutes: 15, clipboardSeconds: 30, closeToTray: true, compact: false, onTop: false, language: params.get('lang') || 'ja' };
  let failures = 0;
  let pk = '';
  const handlers = {};
  const wait = (ms) => new Promise((r) => setTimeout(r, ms));
  const locked = () => { state = hasPin ? 'pin' : 'locked'; handlers.locked?.(); };
  const names = [['GitHub', 'taro@example.com', '', true], ['Amazon', 'hanako@example.com', '買い物用'], ['Google', 'taro.yamada.with.a.very.long.address@example.com', ''],
    ['とても長い名前のサービスとても長い名前のサービス', 'user', ''], ['Steam', 'gamer', ''], ['', 'account-only', '']];
  const icons = [{ file: 'custom/github.svg', color: '181717' }, { file: 'custom/amazon.svg', color: 'ff9900' }, { file: 'custom/google.svg', color: '' }, {}, { file: 'simple/steam.svg', color: '000000' }, {}];
  const code = (i, step) => i === 4 ? 'PV9M4' : String(((i + 1) * 7919 * (step % 99991)) % 1000000).padStart(6, '0');
  window.mock = { copied: [], touches: 0, codes: 0, syncs: 0, fire: (name) => handlers[name](), syncError: '', skipped: 0, current: '0.4.10', updateError: '', locked, setNoCli: (v) => { noCli = v; } };
  let max = false;
  const act = (name) => () => { (window.mock.window ||= []).push(name); if (name === 'max') { max = !max; dispatchEvent(new Event('resize')); } };
  window.runtime = { EventsOn: (name, fn) => { handlers[name] = fn; }, ClipboardGetText: async () => window.mock.clipboard ?? '貼り付けた文', WindowIsMaximised: async () => max, WindowMinimise: act('min'), WindowToggleMaximise: act('max'), Quit: act('close'), EventsEmit: act('menu'), WindowSetAlwaysOnTop: (on) => (window.mock.window ||= []).push('top ' + on) };
  window.go = { backend: { App: {
    GetStatus: async () => ({ state, hasPin, noCli, email: state === 'setup' ? '' : params.get('email') ?? 'taro@example.com', language: settings.language || 'ja', settings, waiting: !!pk }),
    OpenPasskeyPage: async () => { window.mock.pages = (window.mock.pages || 0) + 1; },
    CheckPasskey: async () => {
      if (window.mock.passkey === 'dead') { pk = ''; throw 'ログインが中断されました。もう一度ログインしてください。'; }
      if (window.mock.passkey !== 'ok') return 'passkey';
      pk = ''; state = 'open'; return 'done';
    },
    CancelLogin: async () => { pk = ''; window.mock.cancels = (window.mock.cancels || 0) + 1; },
    CLIVersion: async () => 'ente ' + window.mock.current,
    CheckUpdate: async () => { await wait(200); if (window.mock.updateError) throw window.mock.updateError; return { current: window.mock.current, latest: '0.4.11', updated: false }; },
    InstallUpdate: async () => { await wait(200); if (window.mock.updateError) throw window.mock.updateError; window.mock.current = '0.4.11'; noCli = false; return { current: '0.4.10', latest: '0.4.11', updated: true }; },
    Touch: async () => { window.mock.touches++; },
    Lock: async () => locked(),
    Unlock: async (p) => { await wait(300); if (noCli) throw 'ente.exe がありません。'; if (p !== 'pw') throw 'パスワードが違います。'; state = 'open'; },
    UnlockWithPIN: async (p) => { if (p !== '1234') { if (++failures >= 5) { hasPin = false; failures = 0; locked(); throw 'PIN を5回間違えました。'; } throw 'PIN が違います。'; } state = 'open'; },
    Login: async (email, p, otp, totp) => {
      await wait(300);
      if (p !== 'pw') throw 'パスワードが違います。';
      if (email.startsWith('pk')) {
        if (!pk) return (pk = 'new-otp');
        if (pk === 'new-otp') { if (otp !== '123456') throw '確認コードが違います。'; return (pk = 'passkey'); }
        return 'passkey';
      }
      if (email.startsWith('mfa') && !otp) return 'otp';
      if (email.startsWith('mfa') && !totp) return 'totp';
      state = 'open'; return 'done';
    },
    Sync: async () => { window.mock.syncs++; await wait(300); if (window.mock.syncError) throw window.mock.syncError; },
    StartOver: async () => { state = 'setup'; },
    Logout: async (local) => { if (!local && window.mock.syncError) throw window.mock.syncError; state = 'setup'; handlers.locked(); },
    Codes: async () => {
      window.mock.codes++;
      if (state !== 'open') throw 'ロックされています。';
      const step = Math.floor(Date.now() / 30000);
      const items = names.map(([issuer, account, note, pinned], id) => ({ id, issuer, account, note, pinned: !!pinned, tags: null, icon: icons[id], period: 30, code: code(id, step), next: code(id, step + 1), validUntil: (step + 1) * 30, error: '' }));
      items.push({ id: items.length, issuer: 'VPN', account: 'old', note: '', tags: null, icon: {}, pinned: false, period: 30, code: '', next: '', validUntil: 0, error: '回数式のコードには対応していません' });
      return { session: 1, items, skipped: window.mock.skipped };
    },
    Copy: async (c) => { window.mock.copied.push(c); },
    SaveSettings: async (s) => { settings = s; },
    SetOnTop: async (onTop) => { settings = { ...settings, onTop }; },
    SetPIN: async (p) => { if (p && !/^\d{4,}$/.test(p)) throw 'PIN は4桁以上の数字にしてください。'; hasPin = !!p; },
  } } };
})();
