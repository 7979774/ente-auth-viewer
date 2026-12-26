import { app, go, loadStatus, win } from './common.js';
import { toGate } from './gate.js';
import { setLanguage } from './i18n.js';
import './editmenu.js';
import './settings.js';

// 自動ロックのため、操作されたことを Go 側に伝える
let touched = 0;
for (const type of ['pointerdown', 'pointermove', 'keydown', 'wheel']) {
  document.addEventListener(type, () => {
    if (app.mode === 'open' && Date.now() - touched > 5000) { touched = Date.now(); go.Touch(); }
  }, { passive: true });
}

await loadStatus();
setLanguage(app.status.language);
win.EventsOn('locked', toGate);
toGate();
