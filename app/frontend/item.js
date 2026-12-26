// 一覧の1件分の表示。
import { el } from './common.js';
import { t } from './i18n.js';

const spaced = (code) => (code.length < 6 ? code : code.slice(0, code.length / 2) + ' ' + code.slice(code.length / 2));

const avatarColors = ['#c2410c', '#a16207', '#4d7c0f', '#0f766e', '#0369a1', '#4338ca', '#7e22ce', '#be185d'];

function logo(item) {
  const node = el('span', 'logo');
  const { file, color } = item.icon;
  if (file && color) { // 単色の絵。公式アプリと同じく、背景に溶ける黒や白は文字の色にする
    const url = `url("/icons/${encodeURI(file)}")`;
    const [r, g, b] = [0, 2, 4].map((i) => parseInt(color.slice(i, i + 2), 16));
    const gray = Math.max(r, g, b) - Math.min(r, g, b) <= 3;
    node.classList.add('mono');
    node.style.setProperty('--logo', url);
    node.style.background = `light-dark(${gray && r > 217 ? 'var(--text)' : '#' + color}, ${gray && r < 64 ? 'var(--text)' : '#' + color})`;
  } else if (file) {
    const img = el('img');
    img.src = '/icons/' + encodeURI(file);
    img.alt = '';
    node.append(img);
  } else { // 絵がないサービスは頭文字
    const name = (item.issuer || item.account).trim();
    let hash = 0;
    for (const c of name) hash = (hash * 31 + c.codePointAt(0)) >>> 0;
    node.classList.add('letter');
    node.textContent = [...name.toUpperCase()][0] || '?';
    node.style.background = avatarColors[hash % avatarColors.length];
  }
  return node;
}

// itemKey が同じなら、同じ行を使い回せる
export const itemKey = (i) => JSON.stringify([i.id, i.issuer, i.account, i.note, i.pinned, i.icon, i.error]);

export function createItem(i, onClick) {
  const row = el('button', 'item');
  const name = el('span', 'name');
  name.append(el('b', '', (i.pinned ? '★ ' : '') + (i.issuer || i.account)));
  if (i.issuer && i.account) name.append(el('small', '', i.account));
  if (i.note) name.append(el('small', 'note', i.note));
  row.append(name, logo(i));
  row.dataset.id = i.id;
  if (i.error) {
    name.append(el('small', '', i.error));
    row.disabled = true;
  } else {
    row.append(el('span', 'code'), el('small', 'next'), el('span', 'bar'));
    row.setAttribute('aria-label', t('{0} のコードをコピー', `${i.issuer} ${i.account}`));
    row.addEventListener('click', () => onClick(row.dataset.id));
  }
  const li = el('li');
  li.append(row);
  return li;
}

export function fillItem(li, i) {
  const row = li.firstElementChild;
  if (i.error) return;
  row.querySelector('.code').textContent = spaced(i.code);
  row.querySelector('.next').replaceChildren(t('次のコード'), el('br'), spaced(i.next));
  // 残り時間は、期限までを1本の動きにして描画に任せる
  const bar = row.querySelector('.bar');
  for (const a of bar.getAnimations()) a.cancel();
  const left = Math.max(0, i.validUntil * 1000 - Date.now());
  bar.animate({ transform: [`scaleX(${Math.min(1, left / 1000 / i.period)})`, 'scaleX(0)'] }, { duration: left, fill: 'forwards' });
}
