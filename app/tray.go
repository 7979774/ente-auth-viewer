package main

import (
	"context"
	_ "embed"
	goruntime "runtime"
	"sync/atomic"
	"time"

	"enteauthviewer/backend"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed build/windows/tray.ico
var trayIcon []byte

// tray は、ウィンドウをトレイにしまう・戻す・終了する処理を受け持つ。
type tray struct {
	host             *backend.Host
	ctx              context.Context
	ready            atomic.Bool // アイコンを出せるまでは、しまうと戻せなくなるのでしまわない
	quitting         atomic.Bool
	done             chan struct{}
	clicked          time.Time
	place            placement
	open, lock, exit *systray.MenuItem
}

func newTray(host *backend.Host) *tray {
	return &tray{host: host, place: placement{host: host}}
}

func (t *tray) start(ctx context.Context) {
	t.ctx = ctx
	t.place.start(ctx)
	t.done = make(chan struct{})
	go func() {
		goruntime.LockOSThread() // Windows のメッセージは、窓を作ったスレッドにしか届かない
		systray.Run(func() {
			systray.SetIcon(trayIcon)
			systray.SetTooltip(appName)
			t.open, t.lock = systray.AddMenuItem("", ""), systray.AddMenuItem("", "")
			systray.AddSeparator()
			t.exit = systray.AddMenuItem("", "")
			t.open.Click(t.show)
			t.lock.Click(t.host.App.Lock)
			t.exit.Click(t.quit)
			t.setTitles()
			systray.SetOnClick(func(systray.IMenu) { t.toggle() })
			systray.SetOnRClick(func(menu systray.IMenu) { _ = menu.ShowMenu() })
			t.ready.Store(true)
		}, func() { close(t.done) })
	}()
}

// setTitles は、メニューの文字を今の言語にする。
func (t *tray) setTitles() {
	if t.exit == nil {
		return
	}
	t.open.SetTitle(backend.T("開く", "Open"))
	t.lock.SetTitle(backend.T("ロック", "Lock"))
	t.exit.SetTitle(backend.T("終了", "Quit"))
}

func (t *tray) show() {
	if t.ctx == nil {
		return
	}
	t.host.Emit("shown")
	runtime.WindowShow(t.ctx)
	if runtime.WindowIsMinimised(t.ctx) {
		runtime.WindowUnminimise(t.ctx)
	}
	raise()
}

// toggle は、手前に見えていればしまい、そうでなければ手前に出す。
func (t *tray) toggle() {
	if time.Since(t.clicked) < 500*time.Millisecond {
		return // ダブルクリックで、出してすぐしまわないように
	}
	t.clicked = time.Now()
	if t.ctx != nil && inFront() {
		t.place.save()
		t.hide(t.ctx)
	} else {
		t.show()
	}
}

func (t *tray) hide(ctx context.Context) {
	runtime.WindowHide(ctx)
	t.host.Emit("hidden")
}

func (t *tray) quit() {
	t.quitting.Store(true)
	runtime.Quit(t.ctx)
}

// beforeClose は × が押されたときに呼ばれ、true を返すと終了しない。
func (t *tray) beforeClose(ctx context.Context) bool {
	t.place.save()
	if t.quitting.Load() || !t.ready.Load() || !t.host.ClosesToTray() {
		return false
	}
	t.hide(ctx)
	return true
}

// stop は、終了後にアイコンだけが残らないよう、消えるのを少し待つ。
func (t *tray) stop() {
	if !t.ready.Load() {
		return
	}
	systray.Quit()
	select {
	case <-t.done:
	case <-time.After(time.Second):
	}
}
