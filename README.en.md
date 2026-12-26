# Ente Auth Viewer

[日本語](README.md)

An unofficial, portable Windows app for viewing and copying [Ente Auth](https://ente.com/auth) codes.

<img src="docs/screenshot-en.png" width="400" alt="Code list">

- Search, copy, offline viewing, PIN lock, system tray, always on top
- English and Japanese
- Cannot add, edit or delete codes

## Usage

1. Download `EnteAuthViewer.exe` from [Releases](https://github.com/7979774/ente-auth-viewer/releases) and put it in any folder
2. Start it and press "Get ente.exe" (saves the official CLI in the same folder)
3. Log in with your Ente account

Data is saved in `userdata` in the same folder. It contains your login, so do not share it.

## Network and encryption

Main connections:

- `ente.exe` (official CLI) → Ente: login and sync
- "Get ente.exe" and "Check for updates" → GitHub: download and update `ente.exe`

Codes are encrypted and stored by the official CLI. Its key is encrypted with your Ente password (Argon2id + XSalsa20-Poly1305). Your email address and settings are not encrypted.

## Build

Requires Go and [Wails v2](https://wails.io/).

```
cd app
wails build -trimpath
```

## License

[AGPL-3.0](LICENSE). Service icons come from the [Ente](https://github.com/ente/ente) source.
