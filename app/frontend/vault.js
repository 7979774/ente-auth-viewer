// コードの一覧。
import { $, app, go, loadStatus, message, toast, win } from './common.js';
import { focusGate, showGate, toGate } from './gate.js';
import { isExpired, t } from './i18n.js';
import { createItem, fillItem, itemKey } from './item.js';

let items = [];
let fetching = false;
let inTray = false; // トレイにしまっている間は、計算も描画もしない
let lastSync = 0;
const rows = new Map(); // コードが変わるたびに絵を読み直してちらつかないよう、行を使い回す

export async function showVault(sync = true) {
  app.mode = 'open';
  await loadStatus();
  $('gate').hidden = true;
  $('vault').hidden = false;
  showView();
  await refresh();
  $('search').focus();
  if (sync) syncNow();
}

async function refresh() {
  if (fetching || app.mode !== 'open' || inTray) return;
  fetching = true;
  try {
    const list = await go.Codes();
    if (app.mode !== 'open' || inTray) return;
    items = list.items;
    render();
    if (list.skipped) notice(t('読み取れないコードが{0}件あります。', list.skipped));
  } catch {
    if (app.mode === 'open') await toGate();
  } finally {
    fetching = false;
  }
}

// hideVault は、見えない間にコードを残さないよう、中身も消す
export function hideVault() {
  clearList();
  $('search').value = '';
  $('notice').hidden = true;
  $('vault').hidden = true;
}

function render() {
  const words = $('search').value.toLowerCase().split(/\s+/).filter(Boolean);
  const shown = items.filter((i) => {
    const text = [i.issuer, i.account, i.note, ...(i.tags || [])].join(' ').toLowerCase();
    return words.every((w) => text.includes(w));
  });
  const focused = document.activeElement?.dataset?.id;
  const next = shown.map((i) => {
    const key = itemKey(i);
    return [key, rows.get(key) || createItem(i, (id) => copy(items[id])), i];
  });
  rows.clear();
  for (const [key, li] of next) rows.set(key, li);
  const now = [...$('list').children];
  if (now.length !== next.length || next.some(([, li], n) => li !== now[n])) $('list').replaceChildren(...next.map(([, li]) => li));
  for (const [, li, i] of next) fillItem(li, i);
  if (focused !== undefined) $('list').querySelector(`[data-id="${focused}"]`)?.focus();
  $('empty').hidden = shown.length > 0;
  $('empty').textContent = t(items.length ? '一致するコードはありません。' : 'コードがありません。スマホの Ente Auth で追加してから、同期してください。');
  tick();
}

function clearList() {
  items = [];
  rows.clear();
  $('list').replaceChildren();
}

function tick() {
  if (app.mode !== 'open' || inTray) return;
  const now = Date.now() / 1000;
  let expired = false;
  for (const row of $('list').querySelectorAll('.item:not(:disabled)')) {
    const left = items[row.dataset.id].validUntil - now;
    if (left <= 0) expired = true;
    for (const part of row.querySelectorAll('.code, .bar')) part.classList.toggle('soon', left <= 5);
  }
  if (expired) refresh();
}
let timer = setInterval(tick, 250);

const viewIcons = {
  standard: '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="4" width="16" height="6.5" rx="1.5"/><rect x="4" y="13.5" width="16" height="6.5" rx="1.5"/></svg>',
  compact: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M4 10h16M4 14h16M4 18h16"/></svg>',
};

function showView() {
  const { compact } = app.status.settings;
  $('list').classList.toggle('compact', compact);
  // ボタンには、押すと変わる先の形を出す
  const label = t(compact ? '標準表示にする' : 'コンパクト表示にする');
  $('view').innerHTML = viewIcons[compact ? 'standard' : 'compact'];
  $('view').title = label;
  $('view').setAttribute('aria-label', label);
}

$('view').addEventListener('click', async () => {
  try {
    await go.SaveSettings({ ...app.status.settings, compact: !app.status.settings.compact });
    await loadStatus();
    showView();
  } catch (e) {
    toast(message(e));
  }
});

win.EventsOn('hidden', () => {
  inTray = true;
  clearInterval(timer);
  clearList();
});
win.EventsOn('shown', async () => {
  if (!inTray) return;
  inTray = false;
  timer = setInterval(tick, 250);
  if (app.mode !== 'open') { focusGate(); return; }
  $('search').value = '';
  await refresh();
  if (app.mode !== 'open') return;
  if (!document.querySelector('dialog[open]')) $('search').focus();
  // 常駐中にスマホで登録した分を取り込む
  if (Date.now() - lastSync > 30 * 60 * 1000) syncNow();
});

async function copy(item) {
  try {
    await go.Copy(item.code);
    const after = app.status.settings.clipboardSeconds;
    toast(t(after ? '{0} をコピーしました({1}秒後に消去)' : '{0} をコピーしました', item.issuer || item.account, after));
  } catch (e) {
    toast(message(e));
  }
}

export function notice(text, relogin = false) {
  $('notice').hidden = !text;
  $('notice').firstElementChild.textContent = text;
  $('relogin').hidden = !relogin;
}

async function syncNow() {
  if ($('sync').disabled) return;
  $('sync').disabled = true;
  $('sync').classList.add('busy');
  try {
    await go.Sync();
    lastSync = Date.now();
    if (app.mode === 'open') {
      notice('');
      await refresh();
    }
  } catch (e) {
    const text = message(e);
    if (app.mode === 'open') notice(t('同期できませんでした。前回の内容を表示しています。') + '\n' + text, isExpired(text));
  } finally {
    $('sync').disabled = false;
    $('sync').classList.remove('busy');
  }
}

$('sync').addEventListener('click', syncNow);
$('search').addEventListener('input', render);
$('search').addEventListener('keydown', (e) => {
  // 検索して Enter で、一番上をコピーする
  if (e.key === 'Enter' && !e.isComposing) $('list').querySelector('.item:not(:disabled)')?.click();
  if (e.key === 'ArrowDown') $('list').querySelector('.item:not(:disabled)')?.focus();
});
$('list').addEventListener('keydown', (e) => {
  const columns = getComputedStyle($('list')).gridTemplateColumns.split(' ').length;
  const move = { ArrowDown: columns, ArrowUp: -columns, ArrowRight: 1, ArrowLeft: -1 }[e.key];
  if (!move) return;
  e.preventDefault();
  // 押せない行も数えて、見た目どおりに上下左右へ動く
  const cells = [...$('list').querySelectorAll('.item')];
  let to = cells.indexOf(document.activeElement) + move;
  while (cells[to]?.disabled) to += move;
  if (cells[to]) cells[to].focus();
  else if (to < 0 && e.key === 'ArrowUp') $('search').focus();
});
$('relogin').addEventListener('click', () => showGate('relogin'));
$('lock').addEventListener('click', () => go.Lock());
document.addEventListener('keydown', (e) => {
  if (e.ctrlKey && e.key.toLowerCase() === 'l') { e.preventDefault(); if (!$('vault').hidden) go.Lock(); }
  if (e.ctrlKey && e.key.toLowerCase() === 'f') { e.preventDefault(); if (!$('vault').hidden) $('search').focus(); }
});
