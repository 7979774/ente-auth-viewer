// 入力欄の右クリックメニュー。WebView2 標準のものは、パスワードの取り込みなど余計な項目が混ざるので使わない。
import { el, message, toast, win } from './common.js';
import { t } from './i18n.js';

const menu = el('div', 'edit-menu');
menu.popover = 'auto'; // 外側のクリックと Esc で閉じる
menu.setAttribute('role', 'menu');
let field;

const allowed = (command) => document.queryCommandEnabled(command);
const items = [
  ['切り取り', () => allowed('cut'), () => document.execCommand('cut')],
  ['コピー', () => allowed('copy'), () => document.execCommand('copy')],
  // 画面側からはクリップボードを読めないので、Go 側で読む。insertText なら Ctrl+Z で戻せる
  ['貼り付け', () => true, async () => document.execCommand('insertText', false, await win.ClipboardGetText())],
  ['すべて選択', () => field.value !== '', () => field.select()],
];

function open(x, y) {
  menu.replaceChildren(...items.map(([name, enabled, run]) => {
    const button = el('button', '', t(name));
    button.type = 'button';
    button.setAttribute('role', 'menuitem');
    button.disabled = !enabled();
    button.addEventListener('click', async () => {
      menu.hidePopover();
      field.focus();
      try { await run(); } catch (e) { toast(message(e)); }
    });
    return button;
  }));
  // 設定を開いている間は、その外にあるものを押せない
  (field.closest('dialog') || document.body).append(menu);
  menu.showPopover();
  menu.style.left = Math.max(4, Math.min(x, innerWidth - menu.offsetWidth - 4)) + 'px';
  menu.style.top = Math.max(4, Math.min(y, innerHeight - menu.offsetHeight - 4)) + 'px';
}

window.addEventListener('contextmenu', (e) => {
  field = e.target.closest('input:not([type=checkbox])');
  if (!field) return;
  e.preventDefault();
  field.focus();
  open(e.clientX, e.clientY);
  if (e.button !== 2) menu.querySelector(':enabled').focus(); // キーボードで開いたとき
});
menu.addEventListener('mousedown', (e) => e.preventDefault()); // 入力欄の選択を保つ
menu.addEventListener('keydown', (e) => {
  const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
  if (!step) return;
  e.preventDefault();
  const buttons = [...menu.querySelectorAll(':enabled')];
  buttons.at((buttons.indexOf(document.activeElement) + step) % buttons.length).focus();
});
window.addEventListener('blur', () => { if (menu.matches(':popover-open')) menu.hidePopover(); });
