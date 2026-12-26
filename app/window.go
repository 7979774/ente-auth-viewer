package main

import (
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procGetWindowLong    = user32.NewProc("GetWindowLongW")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
	procClientToScreen   = user32.NewProc("ClientToScreen")
	procPostMessage      = user32.NewProc("PostMessageW")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
	procGetPlacement     = user32.NewProc("GetWindowPlacement")
	procMonitorFromPoint = user32.NewProc("MonitorFromPoint")
	procIsIconic         = user32.NewProc("IsIconic")

	// Windows に渡す関数は解放できないので、1つだけ作って使い回す
	frontCallback = windows.NewCallback(checkFront)
	ownCallback   = windows.NewCallback(checkOwn)
	menuCallback  = windows.NewCallback(checkMenu)
)

const (
	styleEx          = ^uintptr(19) // GWL_EXSTYLE (-20)
	topmostStyle     = 0x00000008   // WS_EX_TOPMOST
	toolStyle        = 0x00000080   // WS_EX_TOOLWINDOW
	noActivateStyle  = 0x08000000   // WS_EX_NOACTIVATE
	insertTopmost    = ^uintptr(0)  // HWND_TOPMOST (-1)
	insertNotTopmost = ^uintptr(1)  // HWND_NOTOPMOST (-2)
	keepSize         = 0x0001       // SWP_NOSIZE
	keepPosition     = 0x0002       // SWP_NOMOVE
	keepOrder        = 0x0004       // SWP_NOZORDER
	keepFocus        = 0x0010       // SWP_NOACTIVATE
)

type (
	point struct{ x, y int32 }
	rect  struct{ left, top, right, bottom int32 }
)

// inFront は、このアプリのウィンドウがほかのアプリより手前に見えているかを返す。
// トレイを押した時点で入力先はタスクバーに移っているので、入力先ではなく重なりの順で見る。
func inFront() bool {
	own := ownWindow()
	if alwaysOnTop(own) && visible() {
		return true
	}
	return search(frontCallback) == own && own != 0
}

// visible は、しまっても最小化してもいないかを返す。
func visible() bool {
	own := ownWindow()
	return own != 0 && !minimised(own) && windows.IsWindowVisible(own)
}

// found は、ウィンドウを順に調べる関数が見つけたもの。
// 呼び出し元の変数に書かせると、途中で Go がスタックを移したときに結果が消えるので、動かない場所に置く。
var (
	found   windows.HWND
	finding sync.Mutex
)

func search(callback uintptr) windows.HWND {
	finding.Lock()
	defer finding.Unlock()
	found = 0
	_ = windows.EnumWindows(callback, nil) // 途中で止めるとエラー扱いになるが、問題ない
	return found
}

func minimised(window windows.HWND) bool {
	yes, _, _ := procIsIconic.Call(uintptr(window))
	return yes != 0
}

func hasStyle(window windows.HWND, any uintptr) bool {
	style, _, _ := procGetWindowLong.Call(uintptr(window), styleEx)
	return style&any != 0
}

func alwaysOnTop(window windows.HWND) bool { return hasStyle(window, topmostStyle) }

func bounds(window windows.HWND) (at rect, ok bool) {
	done, _, _ := procGetWindowRect.Call(uintptr(window), uintptr(unsafe.Pointer(&at)))
	return at, done != 0
}

// checkFront は、一番手前のふつうのウィンドウを探す。手前から順に呼ばれ、0 を返すとそこで終わる。
func checkFront(window windows.HWND, _ uintptr) uintptr {
	// 常に手前、ツール用、選べないもの (タスクバーなど) は、ふつうのウィンドウに数えない
	if !windows.IsWindowVisible(window) || minimised(window) || hasStyle(window, topmostStyle|toolStyle|noActivateStyle) {
		return 1
	}
	// 別の仮想デスクトップなど、あるのに見えていないもの
	var cloaked uint32
	if windows.DwmGetWindowAttribute(window, windows.DWMWA_CLOAKED, unsafe.Pointer(&cloaked), 4) == nil && cloaked != 0 {
		return 1
	}
	found = window
	return 0
}

// raise は、このアプリのウィンドウを重なりの一番上に出す。
// Windows は、操作中のほかのアプリから入力先を奪うのを断ることがある。そのときも見えるようにする。
func raise() {
	const keep = keepSize | keepPosition | keepFocus
	if window := ownWindow(); window != 0 {
		// 一度「常に手前」にしてから戻すと、一番上に残る。最前面に固定しているときは戻さない
		pinned := alwaysOnTop(window)
		_, _, _ = procSetWindowPos.Call(uintptr(window), insertTopmost, 0, 0, 0, 0, keep)
		if !pinned {
			_, _, _ = procSetWindowPos.Call(uintptr(window), insertNotTopmost, 0, 0, 0, 0, keep)
		}
	}
}

// windowMenu は、右クリックのメニューを出す。x と y は画面の左上から数えた画素数。
// frame は、右上のボタンか枠の端のとき。
func windowMenu(frame bool, x, y int32) {
	const (
		rightButtonUp = 0x00A5 // WM_NCRBUTTONUP
		maxButton     = 9      // HTMAXBUTTON
		// タスクバーも使う、資料にない合図。項目の有効・無効や、選んだあとの処理も Windows がやる
		popupSystemMenu = 0x0313
	)
	window := ownWindow()
	at := point{x, y}
	if window == 0 {
		return
	}
	if ok, _, _ := procClientToScreen.Call(uintptr(window), uintptr(unsafe.Pointer(&at))); ok == 0 {
		return
	}
	where := uintptr(uint32(uint16(at.y))<<16 | uint32(uint16(at.x)))
	if frame {
		// ボタンも枠も画面側で描いていて、Windows の普通の合図が出ない。代わりに送り、メニューが出ればそれに任せる
		_, _, _ = procPostMessage.Call(uintptr(window), rightButtonUp, maxButton, where)
		if menuAppears(200 * time.Millisecond) {
			return
		}
	}
	_, _, _ = procPostMessage.Call(uintptr(window), popupSystemMenu, 0, where)
}

// menuAppears は、右クリックのメニューが出るのを、limit まで待つ。
func menuAppears(limit time.Duration) bool {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if search(menuCallback) != 0 {
			return true
		}
	}
	return false
}

func checkMenu(window windows.HWND, _ uintptr) uintptr {
	if !windows.IsWindowVisible(window) || className(window) != "#32768" { // Windows のメニューの種類の名前
		return 1
	}
	found = window
	return 0
}

func className(window windows.HWND) string {
	var name [32]uint16
	n, err := windows.GetClassName(window, &name[0], int32(len(name)))
	if err != nil {
		return ""
	}
	return windows.UTF16ToString(name[:n])
}

func ownWindow() windows.HWND {
	return search(ownCallback)
}

func checkOwn(window windows.HWND, _ uintptr) uintptr {
	var owner uint32
	if _, err := windows.GetWindowThreadProcessId(window, &owner); err != nil || owner != windows.GetCurrentProcessId() {
		return 1
	}
	if className(window) != "wailsWindow" {
		return 1
	}
	found = window
	return 0
}

// position は、ウィンドウの左上の位置を返す。最大化しているときは、元に戻したときの位置。
func position(maximised bool) (x, y int32, ok bool) {
	window := ownWindow()
	if window == 0 {
		return 0, 0, false
	}
	if maximised {
		place := struct {
			length, flags, show uint32
			min, max            point
			normal              rect
		}{}
		place.length = uint32(unsafe.Sizeof(place))
		done, _, _ := procGetPlacement.Call(uintptr(window), uintptr(unsafe.Pointer(&place)))
		return place.normal.left, place.normal.top, done != 0
	}
	at, ok := bounds(window)
	return at.left, at.top, ok
}

// moveTo は、ウィンドウを前回の位置に置く。
// 外したモニターの上など、タイトルバーが見えずつかめなくなる位置なら動かさず、まん中のままにする。
func moveTo(x, y int32) {
	window := ownWindow()
	at, ok := bounds(window)
	if !ok {
		return
	}
	middle := uint64(uint32(x+(at.right-at.left)/2)) | uint64(uint32(y+19))<<32 // タイトルバーのまん中
	if monitor, _, _ := procMonitorFromPoint.Call(uintptr(middle), 0); monitor != 0 {
		_, _, _ = procSetWindowPos.Call(uintptr(window), 0, uintptr(x), uintptr(y), 0, 0, keepSize|keepOrder|keepFocus)
	}
}
