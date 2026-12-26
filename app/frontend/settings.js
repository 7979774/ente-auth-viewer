// 設定の画面。
import { $, app, ask, go, loadStatus, message } from './common.js';
import { t } from './i18n.js';
import { notice } from './vault.js';

$('settings-open').addEventListener('click', async () => {
  await loadStatus();
  const f = $('settings-form');
  showSettings();
  f.pin.value = '';
  $('settings-error').textContent = $('pin-error').textContent = '';
  showPinState();
  $('settings').showModal();
  f.autoLock.focus(); // 最初の選択が × にならないように
  if (!$('version').textContent) showVersion();
});

function showSettings() {
  const f = $('settings-form');
  f.autoLock.value = app.status.settings.autoLockMinutes;
  f.clipboard.value = app.status.settings.clipboardSeconds;
  f.tray.checked = app.status.settings.closeToTray;
  f.language.value = app.status.settings.language;
}

function showPinState(done = '') {
  $('pin-state').textContent = done || t(app.status.hasPin ? '設定済みです。' : '設定すると、PIN でロックを解除できます。起動したときはパスワードが必要です。');
  $('pin-set').textContent = t(app.status.hasPin ? '変更' : '設定する');
  $('pin-remove').hidden = !app.status.hasPin;
}

async function showVersion() {
  const v = await go.CLIVersion();
  $('version').textContent = v ? 'Ente CLI ' + v.replace(/^ente\s+/, '') : t('ente.exe を起動できません。');
}

// 1回目のクリックで確認し、新しい版があれば2回目のクリックで更新する
let updateFound = false;
$('update').addEventListener('click', async () => {
  const button = $('update');
  button.disabled = true;
  $('update-state').textContent = t(updateFound ? '更新しています…' : '確認しています…');
  try {
    if (!updateFound) {
      const info = await go.CheckUpdate();
      updateFound = info.current !== info.latest;
      $('update-state').textContent = updateFound ? t('{0} に更新できます。', info.latest) : t('最新です。');
    } else {
      const info = await go.InstallUpdate();
      updateFound = false;
      $('update-state').textContent = t('{0} に更新しました。', info.latest);
      await showVersion();
    }
  } catch (e) {
    $('update-state').textContent = t(updateFound ? '更新できませんでした。今のまま使えます。' : '更新を確認できませんでした。') + '\n' + message(e);
  } finally {
    button.disabled = false;
    button.textContent = t(updateFound ? '更新する' : '更新を確認');
  }
});
$('settings-close').addEventListener('click', () => $('settings').close());
// 設定の外側を押しても閉じる。中で押して外で離したとき (文字の選択など) は閉じない
$('settings').addEventListener('pointerdown', (e) => {
  const box = $('settings').getBoundingClientRect();
  const inside = e.clientX >= box.left && e.clientX <= box.right && e.clientY >= box.top && e.clientY <= box.bottom;
  if (e.target === $('settings') && !inside) $('settings').close();
});
// 選んだらすぐ保存する。失敗したら、保存されている値に戻す
for (const name of ['autoLock', 'clipboard', 'tray', 'language']) {
  $('settings-form')[name].addEventListener('change', async () => {
    const f = $('settings-form');
    $('settings-error').textContent = '';
    try {
      await go.SaveSettings({ ...app.status.settings, autoLockMinutes: Number(f.autoLock.value), clipboardSeconds: Number(f.clipboard.value), closeToTray: f.tray.checked, language: f.language.value });
    } catch (e) {
      $('settings-error').textContent = message(e);
    }
    const before = app.status.language;
    await loadStatus();
    if (app.status.language !== before) location.reload();
    showSettings();
  });
}

async function setPin(pin, done) {
  $('pin-error').textContent = '';
  try {
    await go.SetPIN(pin);
    await loadStatus();
    $('settings-form').pin.value = '';
    showPinState(done);
  } catch (e) {
    $('pin-error').textContent = message(e);
  }
}
$('settings-form').addEventListener('submit', (event) => {
  event.preventDefault();
  const pin = $('settings-form').pin.value;
  if (pin) setPin(pin, t(app.status.hasPin ? 'PIN を変更しました。' : 'PIN を設定しました。'));
  else $('settings-form').pin.focus(); // 空のまま押して、PIN が消えないように
});
$('pin-remove').addEventListener('click', () => setPin('', t('PIN を削除しました。')));
$('logout').addEventListener('click', async () => {
  $('settings').close();
  if (!await ask(t('ログアウトしますか?\n\nこの PC のデータは消えますが、登録したコードは消えません。'), t('ログアウト'))) return;
  try {
    await go.Logout(false);
  } catch (e) {
    if (await ask(t('ログアウトできませんでした。') + '\n' + message(e) + '\n\n' + t('この PC のデータだけを消しますか? サーバー側のログインは残るため、スマホの Ente Auth で無効にしてください。'), t('データを消す'))) {
      try { await go.Logout(true); } catch (e2) { notice(message(e2)); }
    }
  }
});
