package backend

// Window は、前回のウィンドウの大きさと位置。Placed が false なら位置の記録はなく、まん中に出す。
type Window struct {
	Width     int   `json:"width"`
	Height    int   `json:"height"`
	Maximised bool  `json:"maximised"`
	Placed    bool  `json:"placed"`
	X         int32 `json:"x"`
	Y         int32 `json:"y"`
}

const (
	MinWidth  = 360
	MinHeight = 420
)

func (w Window) valid() bool {
	return w.Width >= MinWidth && w.Width <= 10000 && w.Height >= MinHeight && w.Height <= 10000
}

// Window は、記録がないか壊れていれば最初の大きさを返す。
func (h *Host) Window() Window {
	saved := Window{}
	if readJSON(h.App.path("window.json"), &saved) && saved.valid() {
		return saved
	}
	return Window{Width: 440, Height: 680}
}

// SaveWindow は失敗しても知らせない。次に開く大きさと位置が変わるだけなので。
func (h *Host) SaveWindow(w Window) {
	if w.valid() {
		_ = writeJSON(h.App.path("window.json"), w)
	}
}
