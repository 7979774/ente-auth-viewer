// Package backend は、画面以外の処理 (ログイン、鍵の保護、コードの計算、更新) を受け持つ。
package backend

import "context"

// Host は、アプリの起動・終了やトレイの側から使う入口。
// App に公開メソッドを足すと画面からも呼べてしまうので、ここに分ける。
type Host struct{ App *App }

// New の root はデータの保存先、exe は公式の ente.exe。
func New(root, exe string) (*Host, error) {
	app, err := newApp(root, exe)
	if err != nil {
		return nil, err
	}
	return &Host{app}, nil
}

// Start は、画面への知らせ方を決め、自動ロックの見張りを始める。
func (h *Host) Start(ctx context.Context, emit func(event string)) {
	h.App.emit = emit
	go h.App.watch(ctx)
}

func (h *Host) Emit(event string)  { h.App.emit(event) }
func (h *Host) Temp() string       { return h.App.cli.temp }
func (h *Host) ClosesToTray() bool { return h.settings().CloseToTray }
func (h *Host) OnTop() bool        { return h.settings().OnTop }
func (h *Host) Shutdown()          { h.App.shutdown() }

func (h *Host) settings() Settings {
	h.App.mu.Lock()
	defer h.App.mu.Unlock()
	return h.App.settings
}
