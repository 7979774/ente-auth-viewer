package backend

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// ユーザーのクリップボードに触れないよう、別プロセスの別ウィンドウステーションで試す
// (クリップボードはウィンドウステーションごとに独立している)。
func TestRealClipboardInPrivateStation(t *testing.T) {
	if os.Getenv("PRIVATE_CLIPBOARD") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRealClipboardInPrivateStation$", "-test.v")
		cmd.Env = append(os.Environ(), "PRIVATE_CLIPBOARD=1")
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "clipboard checked") {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	runtime.LockOSThread()
	must := func(name string, args ...uintptr) uintptr {
		t.Helper()
		result, _, err := user32.NewProc(name).Call(args...)
		if result == 0 {
			t.Fatal(name, err)
		}
		return result
	}
	const all = 0x10000000 // GENERIC_ALL
	before := must("GetProcessWindowStation")
	station := must("CreateWindowStationW", 0, 0, all, 0)
	must("SetProcessWindowStation", station)
	if station == before {
		t.Fatal("ウィンドウステーションが分かれていない")
	}
	name, err := syscall.UTF16PtrFromString("test")
	if err != nil {
		t.Fatal(err)
	}
	must("SetThreadDesktop", must("CreateDesktopW", uintptr(unsafe.Pointer(name)), 0, 0, 0, all, 0))

	available := func(format uintptr) bool {
		ok, _, _ := user32.NewProc("IsClipboardFormatAvailable").Call(format)
		return ok != 0
	}
	const unicodeText = 13
	if available(unicodeText) {
		t.Fatal("新しいクリップボードが空ではない")
	}
	first, err := copySecret("123456")
	if err != nil {
		t.Fatal(err)
	}
	if !available(unicodeText) {
		t.Fatal("コピーされていない")
	}
	for _, format := range []string{"ExcludeClipboardContentFromMonitorProcessing", "CanIncludeInClipboardHistory", "CanUploadToCloudClipboard"} {
		p, err := syscall.UTF16PtrFromString(format)
		if err != nil {
			t.Fatal(err)
		}
		if !available(must("RegisterClipboardFormatW", uintptr(unsafe.Pointer(p)))) {
			t.Fatal(format)
		}
	}
	second, err := copySecret("654321")
	if err != nil {
		t.Fatal(err)
	}
	if err := clearIfUnchanged(first); err != nil || !available(unicodeText) {
		t.Fatal("後からコピーしたものを消した", err)
	}
	if err := clearIfUnchanged(second); err != nil || available(unicodeText) {
		t.Fatal("消えていない", err)
	}
	t.Log("clipboard checked")
}
