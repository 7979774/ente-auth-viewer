package webviewloader

import (
	"github.com/wailsapp/go-webview2/pkg/combridge"
	"golang.org/x/sys/windows"
)

// Ente Auth Viewer 用の追加。クラッシュの記録には画面のコードや入力中のパスワードが
// 含まれうるため、Microsoft へ送らず手元に残すだけにする。
// ICoreWebView2EnvironmentOptions3::IsCustomCrashReportingEnabled = TRUE

var _ iCoreWebView2EnvironmentOptions3 = &environmentOptions{}

type iCoreWebView2EnvironmentOptions3 interface {
	combridge.IUnknown

	IsCustomCrashReportingEnabled() bool
}

func (o *environmentOptions) IsCustomCrashReportingEnabled() bool { return true }

func init() {
	combridge.RegisterVTable[combridge.IUnknown, iCoreWebView2EnvironmentOptions3](
		"{4a5c436e-a9e3-4a2e-89c3-910d3513f5cc}",
		func(this uintptr, value *int32) uintptr {
			*value = boolToInt(combridge.Resolve[iCoreWebView2EnvironmentOptions3](this).IsCustomCrashReportingEnabled())
			return uintptr(windows.S_OK)
		},
		_iCoreWebView2EnvironmentOptionsNOP,
	)
}
