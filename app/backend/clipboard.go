package backend

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")
	registerFormat   = user32.NewProc("RegisterClipboardFormatW")
	clipboardSeq     = user32.NewProc("GetClipboardSequenceNumber")
	createWindow     = user32.NewProc("CreateWindowExW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalFree       = kernel32.NewProc("GlobalFree")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
	moveMemory       = kernel32.NewProc("RtlMoveMemory")
)

func sequence() uint32 {
	n, _, _ := clipboardSeq.Call()
	return uint32(n)
}

// withClipboard は、他のアプリが使用中なら少し待つ。
func withClipboard(action func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// 持ち主のウィンドウがないと EmptyClipboard の後の書き込みが失敗する。
	class, _ := syscall.UTF16PtrFromString("STATIC")
	const messageOnly = ^uintptr(2) // HWND_MESSAGE (-3)
	owner, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, messageOnly, 0, 0, 0)
	if owner == 0 {
		return err
	}
	defer destroyWindow.Call(owner)
	for range 20 {
		if ok, _, _ := openClipboard.Call(owner); ok != 0 {
			defer closeClipboard.Call()
			if ok, _, err := emptyClipboard.Call(); ok == 0 {
				return err
			}
			return action()
		}
		time.Sleep(25 * time.Millisecond)
	}
	return message{"ほかのアプリがクリップボードを使用中です", "another app is using the clipboard"}
}

func setData(format uintptr, data []byte) error {
	const moveable = 0x0002
	handle, _, err := globalAlloc.Call(moveable, uintptr(len(data)))
	if handle == 0 {
		return err
	}
	pointer, _, err := globalLock.Call(handle)
	if pointer == 0 {
		globalFree.Call(handle)
		return err
	}
	moveMemory.Call(pointer, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	globalUnlock.Call(handle)
	if ok, _, err := setClipboardData.Call(format, handle); ok == 0 {
		globalFree.Call(handle) // 成功したときは Windows の持ち物になる
		return err
	}
	return nil
}

// copySecret は、Windows のクリップボード履歴やクラウド同期に残らない形でコピーし、
// あとで「まだ自分の内容か」を確かめるための番号を返す。
func copySecret(text string) (uint32, error) {
	err := withClipboard(func() error {
		for _, name := range []string{
			"ExcludeClipboardContentFromMonitorProcessing",
			"CanIncludeInClipboardHistory",
			"CanUploadToCloudClipboard",
		} {
			p, err := syscall.UTF16PtrFromString(name)
			if err != nil {
				return err
			}
			if format, _, _ := registerFormat.Call(uintptr(unsafe.Pointer(p))); format != 0 {
				if err := setData(format, make([]byte, 4)); err != nil { // DWORD の 0
					return err
				}
			}
		}
		wide, err := syscall.UTF16FromString(text)
		if err != nil {
			return err
		}
		const unicodeText = 13
		return setData(unicodeText, unsafe.Slice((*byte)(unsafe.Pointer(&wide[0])), len(wide)*2))
	})
	return sequence(), err
}

// clearIfUnchanged は、その後に別のものがコピーされていたら何もしない。
func clearIfUnchanged(seq uint32) error {
	if sequence() != seq {
		return nil
	}
	return withClipboard(func() error { return nil })
}
