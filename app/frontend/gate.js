// ログインとロックの画面。
import { $, app, ask, go, loadStatus, message } from './common.js';
import { isWrongCode, t } from './i18n.js';
import { showOnTop } from './titlebar.js';
import { hideVault, showVault } from './vault.js';

const texts = {
  setup: ['Ente のアカウントでログインしてください。', 'ログイン', ''],
  relogin: ['もう一度ログインしてください。', 'ログイン', 'キャンセル'],
  locked: ['', 'ロックを解除', 'パスワードを忘れた場合'],
  pin: ['', 'ロックを解除', ''],
};
// ログインの途中と、ente.exe がないときに出す画面
const stepTexts = {
  otp: ['メールに届いた確認コードを入力してください。', '次へ', ''],
  totp: ['2段階認証のコードを入力してください。', '次へ', ''],
  'new-otp': ['確認コードをもう一度送りました。新しいコードを入力してください。', '次へ', 'キャンセル'],
  'no-cli': ['Ente の公式プログラム ente.exe が必要です。GitHub から取得します。', 'ente.exe を取得', ''],
  passkey: ['ブラウザでパスキーを確認してください。確認が済むと、自動でログインします。', 'ブラウザをもう一度開く', 'キャンセル'],
};
const cancellable = () => app.step === 'passkey' || app.step === 'new-otp';

export function showGate(next, keepStep = false) {
  app.mode = next;
  if (!keepStep) app.step = '';
  if (app.status.noCli) app.step = 'no-cli';
  hideVault();
  for (const d of document.querySelectorAll('dialog[open]')) d.close('no');
  const login = next === 'setup' || next === 'relogin';
  // 途中の画面では、いま必要な入力だけを出す
  $('f-email').hidden = !login || !!app.step;
  $('f-password').hidden = next === 'pin' || !!app.step;
  $('f-otp').hidden = !(app.step === 'otp' || app.step === 'new-otp');
  $('f-totp').hidden = app.step !== 'totp';
  $('f-pin').hidden = next !== 'pin' || !!app.step;
  [$('gate-hint').textContent, $('gate-submit').textContent, $('gate-alt').textContent] = (stepTexts[app.step] || texts[next]).map((ja) => t(ja));
  if (app.step === 'no-cli' && next === 'relogin') $('gate-alt').textContent = t('キャンセル');
  // 誰のパスワードを入れるのかが分かるように出す
  $('gate-email').hidden = login || !!app.step || !app.status.email;
  $('gate-email').textContent = app.status.email;
  if (next === 'relogin' && !app.step && !$('gate-form').email.value) $('gate-form').email.value = app.status.email;
  $('gate-error').textContent = '';
  $('gate').hidden = false;
  focusGate();
}

export function focusGate() {
  const form = $('gate-form');
  if (app.step === 'passkey' || app.step === 'no-cli') return $('gate-submit').focus();
  const order = app.step ? [form[app.step === 'new-otp' ? 'otp' : app.step]] : app.mode === 'pin' ? [form.pin] : [form.email, form.password];
  const field = order.find((f) => !f.closest('label').hidden && !f.value) || order.at(-1);
  field.focus();
}

function clearSecrets() {
  for (const name of ['password', 'otp', 'totp', 'pin']) $('gate-form')[name].value = '';
}

// 終わるまで、ボタンを押せなくする
async function working(text, run) {
  if ($('gate-submit').disabled) return;
  const buttons = [$('gate-submit'), $('gate-alt')];
  $('gate-error').textContent = '';
  for (const b of buttons) b.disabled = true;
  if (text) $('gate-submit').textContent = text;
  try {
    await run();
  } catch (e) {
    await gateFailed(message(e));
  } finally {
    for (const b of buttons) b.disabled = false;
    if (texts[app.mode]) $('gate-submit').textContent = t((stepTexts[app.step] || texts[app.mode])[1]);
  }
}

async function gateFailed(text) {
  const f = $('gate-form');
  f.pin.value = '';
  if (app.mode === 'locked') f.password.value = '';
  f.totp.value = '';
  await loadStatus();
  // PIN の間違いが続くと、パスワードの画面に変わる
  if (app.mode === 'pin' && app.status.state !== 'pin') showGate(app.status.state);
  // ログインの途中でやり直しになったら、最初の入力に戻す。確認コードの打ち間違いは、その場で直せる
  if (app.status.noCli) showGate(app.mode);
  else if (app.step && !app.status.waiting) {
    const typo = (app.step === 'otp' || app.step === 'totp') && isWrongCode(text);
    if (!typo) { f.otp.value = ''; showGate(app.mode); }
  }
  $('gate-error').textContent = text;
  focusGate();
}

async function loggedIn() {
  app.step = '';
  clearSecrets();
  await showVault();
}

$('gate-form').addEventListener('submit', (event) => {
  event.preventDefault();
  if (app.step === 'passkey') return working('', () => go.OpenPasskeyPage());
  if (app.step === 'no-cli') return working(t('取得しています…'), getCLI);
  working(t('お待ちください…'), async () => {
    const f = $('gate-form');
    if (app.mode === 'pin') {
      await go.UnlockWithPIN(f.pin.value);
    } else if (app.mode === 'locked') {
      await go.Unlock(f.password.value);
    } else {
      const next = await go.Login(f.email.value, f.password.value, f.otp.value, f.totp.value);
      if (next !== 'done') {
        app.step = next;
        if (app.step === 'new-otp') f.otp.value = '';
        showGate(app.mode, true);
        if (app.step === 'passkey') {
          await go.OpenPasskeyPage();
          watchPasskey();
        }
        return;
      }
    }
    await loggedIn();
  });
});

async function getCLI() {
  await go.InstallUpdate();
  await leaveNoCLI();
}

async function leaveNoCLI() {
  await loadStatus();
  if (!app.status.noCli) showGate(app.mode === 'relogin' ? 'relogin' : app.status.state);
}

// 自分で ente.exe を置いて戻ってきたら、そのまま先へ進める
window.addEventListener('focus', () => {
  if (app.step === 'no-cli' && !$('gate-submit').disabled) leaveNoCLI();
});

// ブラウザでの確認が済むまで、少しずつ間をあけて調べる
let passkeyTimer;
function watchPasskey() {
  clearTimeout(passkeyTimer);
  passkeyTimer = setTimeout(async () => {
    if (app.step !== 'passkey') return;
    if (!$('gate-submit').disabled) {
      try {
        if (await go.CheckPasskey() === 'done') return await loggedIn();
      } catch (e) {
        if (app.step === 'passkey') await gateFailed(message(e));
      }
    }
    if (app.step === 'passkey') watchPasskey();
  }, 3000);
}

$('gate-alt').addEventListener('click', async () => {
  if (cancellable()) {
    app.step = '';
    await go.CancelLogin();
    $('gate-form').otp.value = '';
    showGate(app.mode);
  } else if (app.mode === 'relogin') {
    clearSecrets();
    await showVault(false);
  } else if (await ask(t('ログインからやり直しますか?\n\nコードは、ログインすると元に戻ります。'), t('やり直す'))) {
    try {
      await go.StartOver();
      await loadStatus();
      $('gate-form').email.value = '';
      showGate('setup');
    } catch (e) {
      $('gate-error').textContent = message(e);
    }
  }
});

// toGate は、Go 側の状態に合った画面を出す。起動したときと、ロックされたときに呼ぶ
export async function toGate() {
  clearSecrets();
  await loadStatus();
  showOnTop();
  if (app.status.state === 'open') return showVault(false);
  showGate(app.status.state);
}
