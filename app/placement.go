package main

import (
	"context"
	"sync"
	"time"

	"enteauthviewer/backend"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// placement は、ウィンドウの位置と大きさを覚え、次に開いたときに戻す。
type placement struct {
	host  *backend.Host
	ctx   context.Context
	mu    sync.Mutex
	saved backend.Window // 最後に記録したもの
}

// start は、前回の位置に戻し、記録を始める。大きさは、ウィンドウを作るときに指定してある。
func (p *placement) start(ctx context.Context) {
	p.ctx, p.saved = ctx, p.host.Window()
	if p.saved.Placed {
		moveTo(p.saved.X, p.saved.Y)
	}
	fitToScreen(ctx, p.saved)
	go p.watch()
}

// watch は、閉じずに PC を切っても位置と大きさが残るよう、表示中だけときどき記録する。
func (p *placement) watch() {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-tick.C:
			if visible() {
				p.save()
			}
		}
	}
}

func (p *placement) save() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ctx == nil || runtime.WindowIsMinimised(p.ctx) {
		return
	}
	now := p.saved
	now.Maximised = runtime.WindowIsMaximised(p.ctx)
	if !now.Maximised { // 最大化しているときは、元に戻したときの大きさを残す
		now.Width, now.Height = runtime.WindowGetSize(p.ctx)
	}
	if x, y, ok := position(now.Maximised); ok {
		now.X, now.Y, now.Placed = x, y, true
	}
	if now != p.saved {
		p.host.SaveWindow(now)
		p.saved = now
	}
}

// fitToScreen は、大きな画面の PC で使ったあと小さな画面で開いても、はみ出さないようにする。
func fitToScreen(ctx context.Context, size backend.Window) {
	screens, err := runtime.ScreenGetAll(ctx)
	if err != nil || size.Maximised {
		return
	}
	for _, s := range screens {
		if s.IsPrimary && s.Size.Width > 0 && (size.Width > s.Size.Width || size.Height > s.Size.Height) {
			runtime.WindowSetSize(ctx, min(size.Width, s.Size.Width), min(size.Height, s.Size.Height))
			runtime.WindowCenter(ctx)
		}
	}
}
