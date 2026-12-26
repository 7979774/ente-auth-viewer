// 画面の文は日本語で書き、英語のときはこの表で置き換える。{0} には値が入る。
const en = {
  // ログインとロック
  'メールアドレス': 'Email',
  'パスワード': 'Password',
  '確認コード': 'Verification code',
  '2段階認証のコード': 'Two-factor code',
  'Ente のアカウントでログインしてください。': 'Log in with your Ente account.',
  'もう一度ログインしてください。': 'Please log in again.',
  'メールに届いた確認コードを入力してください。': 'Enter the verification code sent to your email.',
  '2段階認証のコードを入力してください。': 'Enter your two-factor code.',
  '確認コードをもう一度送りました。新しいコードを入力してください。': 'A new verification code was sent. Enter the new code.',
  'ブラウザでパスキーを確認してください。確認が済むと、自動でログインします。': 'Verify your passkey in the browser. You will be logged in automatically.',
  'Ente の公式プログラム ente.exe が必要です。GitHub から取得します。': 'The official Ente program, ente.exe, is required. It will be downloaded from GitHub.',
  'ente.exe を取得': 'Get ente.exe',
  '取得しています…': 'Downloading…',
  'ブラウザをもう一度開く': 'Open browser again',
  'ログイン': 'Log in',
  '次へ': 'Next',
  'キャンセル': 'Cancel',
  'ロックを解除': 'Unlock',
  'パスワードを忘れた場合': 'Forgot password?',
  'お待ちください…': 'Please wait…',
  'ログインからやり直しますか?\n\nコードは、ログインすると元に戻ります。': 'Start over from login?\n\nYour codes will come back after you log in.',
  'やり直す': 'Start over',

  // 一覧
  '検索': 'Search',
  '同期': 'Sync',
  '設定': 'Settings',
  'ロック': 'Lock',
  'ロック (Ctrl+L)': 'Lock (Ctrl+L)',
  '標準表示にする': 'Switch to standard view',
  'コンパクト表示にする': 'Switch to compact view',
  '次のコード': 'Next',
  '{0} のコードをコピー': 'Copy code for {0}',
  '{0} をコピーしました': 'Copied {0}',
  '{0} をコピーしました({1}秒後に消去)': 'Copied {0} (clears in {1} s)',
  '一致するコードはありません。': 'No matching codes.',
  'コードがありません。スマホの Ente Auth で追加してから、同期してください。': 'No codes yet. Add them in Ente Auth on your phone, then sync.',
  '読み取れないコードが{0}件あります。': 'Codes that could not be read: {0}',
  '同期できませんでした。前回の内容を表示しています。': 'Could not sync. Showing the last synced codes.',

  // 設定
  '閉じる': 'Close',
  '閉じる (Esc)': 'Close (Esc)',
  '自動でロック': 'Auto-lock',
  '1分後': 'After 1 minute',
  '5分後': 'After 5 minutes',
  '15分後': 'After 15 minutes',
  '1時間後': 'After 1 hour',
  'しない': 'Never',
  'コピーしたコードを消去': 'Clear copied code',
  '10秒後': 'After 10 seconds',
  '30秒後': 'After 30 seconds',
  '閉じてもトレイに残す': 'Keep in tray when closed',
  '言語': 'Language',
  '自動': 'Auto',
  'PIN(4桁以上の数字)': 'PIN (at least 4 digits)',
  '削除': 'Remove',
  '変更': 'Change',
  '設定する': 'Set',
  '設定済みです。': 'A PIN is set.',
  '設定すると、PIN でロックを解除できます。起動したときはパスワードが必要です。': 'Lets you unlock with a PIN. Your password is still needed when the app starts.',
  'PIN を変更しました。': 'PIN changed.',
  'PIN を設定しました。': 'PIN set.',
  'PIN を削除しました。': 'PIN removed.',
  'ente.exe を起動できません。': 'Could not start ente.exe.',
  '更新を確認': 'Check for updates',
  '更新する': 'Update',
  '確認しています…': 'Checking…',
  '更新しています…': 'Updating…',
  '{0} に更新できます。': '{0} is available.',
  '{0} に更新しました。': 'Updated to {0}.',
  '最新です。': 'Up to date.',
  '更新を確認できませんでした。': 'Could not check for updates.',
  '更新できませんでした。今のまま使えます。': 'Could not update. The current version still works.',
  'ログアウト': 'Log out',
  'ログアウトしますか?\n\nこの PC のデータは消えますが、登録したコードは消えません。': 'Log out?\n\nData on this PC will be deleted. Your codes stay in your Ente account.',
  'ログアウトできませんでした。': 'Could not log out.',
  'この PC のデータだけを消しますか? サーバー側のログインは残るため、スマホの Ente Auth で無効にしてください。': 'Delete only the data on this PC? The session stays active on the server, so end it from Ente Auth on your phone.',
  'データを消す': 'Delete data',

  // 入力欄の右クリック
  '切り取り': 'Cut',
  'コピー': 'Copy',
  '貼り付け': 'Paste',
  'すべて選択': 'Select all',

  // タイトルバー
  '最小化': 'Minimize',
  '最大化': 'Maximize',
  '元に戻す': 'Restore',
  '常に最前面に表示': 'Always on top',
  '最前面の固定をやめる': 'Stop keeping on top',
};

let english = false;

export function t(ja, ...values) {
  return (english ? en[ja] ?? ja : ja).replace(/\{(\d)\}/g, (_, n) => values[n]);
}

// setLanguage は、index.html に書いてある文も置き換える。言語を変えたときは画面ごと読み直すので、最初に1回だけ呼ぶ
export function setLanguage(language) {
  document.documentElement.lang = language;
  english = language === 'en';
  if (!english) return;
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    const ja = node.data.trim();
    if (ja) node.data = node.data.replace(ja, () => t(ja));
  }
  for (const node of document.querySelectorAll('[title], [aria-label], [placeholder]')) {
    for (const name of ['title', 'aria-label', 'placeholder']) {
      if (node.hasAttribute(name)) node.setAttribute(name, t(node.getAttribute(name)));
    }
  }
}

// Go 側のエラー文 (cli.go の friendly) の見分け
export const isWrongCode = (text) => /コードが違います|code is incorrect/.test(text);
export const isExpired = (text) => /ログインの期限が切れ|session has expired/.test(text);
