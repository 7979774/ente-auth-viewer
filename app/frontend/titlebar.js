// 自前のタイトルバー。× を押すと、設定によってはトレイに残る
import { $, app, go, loadStatus, message, toast, win } from './common.js';
import { t } from './i18n.js';

async function showMaximised() {
  const max = await win.WindowIsMaximised();
  document.documentElement.classList.toggle('max', max);
  $('win-max').title = $('win-max').ariaLabel = t(max ? '元に戻す' : '最大化');
}
export function showOnTop() {
  const on = app.status.settings.onTop;
  $('on-top').ariaPressed = on;
  $('on-top').title = t(on ? '最前面の固定をやめる' : '常に最前面に表示');
}
$('on-top').addEventListener('click', async () => {
  try {
    await go.SetOnTop(!app.status.settings.onTop);
    await loadStatus();
    win.WindowSetAlwaysOnTop(app.status.settings.onTop);
    showOnTop();
  } catch (e) { toast(message(e)); }
});
$('win-min').addEventListener('click', () => win.WindowMinimise());
$('win-max').addEventListener('click', () => win.WindowToggleMaximise());
$('win-close').addEventListener('click', () => win.Quit());
$('titlebar').addEventListener('dblclick', (e) => { if (!e.target.closest('button')) win.WindowToggleMaximise(); });
// Wails は、枠の端ではどのボタンでも大きさを変え始め、右クリックのメニューが閉じてしまう。左ボタンだけを渡す
window.addEventListener('mousedown', (e) => {
  if (e.button !== 0 && window.wails?.flags.resizeEdge) e.stopImmediatePropagation();
}, true);
window.addEventListener('contextmenu', (e) => {
  // resizeEdge は、枠の端 (大きさを変えられる所) にマウスがあるときに Wails が入れる
  const frame = !!window.wails?.flags.resizeEdge || !!e.target.closest('#titlebar button:not(#on-top)');
  if (!frame && !e.target.closest('#titlebar')) return;
  e.preventDefault();
  win.EventsEmit('titlemenu', frame, Math.round(e.clientX * devicePixelRatio), Math.round(e.clientY * devicePixelRatio));
});
window.addEventListener('resize', showMaximised);
showMaximised();
