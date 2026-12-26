# Ente Auth Viewer

[English](README.en.md)

[Ente Auth](https://ente.com/auth) のコードを Windows で見てコピーする、インストール不要の非公式アプリ。

<img src="docs/screenshot.png" width="400" alt="コードの一覧画面">

- 検索、コピー、オフライン表示、PIN ロック、トレイ常駐、最前面固定
- 日本語と英語に対応
- コードの追加・編集・削除は不可

## 使い方

1. [Releases](https://github.com/7979774/ente-auth-viewer/releases) から `EnteAuthViewer.exe` を取得し、好きなフォルダーに置く
2. 起動して「ente.exe を取得」を押す(公式 CLI を同じフォルダーに保存)
3. Ente のアカウントでログイン

データは同じフォルダーの `userdata` に保存。ログイン情報を含むため、人に渡さないこと。

## 通信と暗号化

主な通信先:

- `ente.exe`(公式 CLI)→ Ente: ログインと同期
- 「ente.exe を取得」「更新を確認」を押したとき → GitHub: `ente.exe` の取得と更新

コードは公式 CLI が暗号化して保存。その鍵は Ente のパスワードで暗号化(Argon2id + XSalsa20-Poly1305)。メールアドレスと設定は暗号化しない。

## ビルド

Go と [Wails v2](https://wails.io/) が必要。

```
cd app
wails build -trimpath
```

## ライセンス

[AGPL-3.0](LICENSE)。サービスのアイコンは [Ente](https://github.com/ente/ente) のソースに含まれるもの。
