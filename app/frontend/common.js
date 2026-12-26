export const go = window.go.backend.App;
export const win = window.runtime;
export const $ = (id) => document.getElementById(id);
export const message = (e) => (e && e.message) || String(e);

export const app = {
  mode: '',     // setup / locked / pin / open / relogin
  step: '',     // ログインで追加の入力が必要なとき otp / totp / new-otp / passkey
  status: null, // Go 側の状態 (GetStatus)
};

export async function loadStatus() {
  app.status = await go.GetStatus();
}

export function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

export function ask(text, yes) {
  $('confirm-text').textContent = text;
  $('confirm-text').style.whiteSpace = 'pre-wrap';
  $('confirm-yes').textContent = yes;
  $('confirm').returnValue = 'no';
  $('confirm').showModal();
  return new Promise((done) => $('confirm').addEventListener('close', () => done($('confirm').returnValue === 'yes'), { once: true }));
}

let toastTimer;
export function toast(text) {
  $('toast').textContent = text;
  $('toast').classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => $('toast').classList.remove('show'), 2200);
}
