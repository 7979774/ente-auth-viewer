package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"enteauthviewer/backend"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	xwindows "golang.org/x/sys/windows"
)

const appName = "Ente Auth Viewer"

//go:embed all:frontend
var assets embed.FS

func fail(text string) {
	title, _ := xwindows.UTF16PtrFromString(appName)
	body, err := xwindows.UTF16PtrFromString(text)
	if err == nil {
		xwindows.MessageBox(0, body, title, xwindows.MB_ICONERROR)
	}
	os.Exit(1)
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		fail(err.Error())
	}
	dir := filepath.Dir(exe)
	root := filepath.Join(dir, "userdata")
	host, err := backend.New(root, filepath.Join(dir, "ente.exe"))
	if err != nil {
		// AppData には逃がさない。気づかないうちに PC にデータが残るため。
		fail(backend.T("このフォルダーにはデータを保存できません。\n"+appName+" をフォルダーごと別の場所に移してください。",
			"Data cannot be saved in this folder.\nMove the whole "+appName+" folder somewhere else.") + "\n\n" + err.Error())
	}
	// 画面のページからの通信を止める。個別の指定だけでは漏れうるので、名前解決もすべて失敗させる。
	// WebView2 本体が Microsoft へ行う接続は、これでも止まらない。
	edge.ExtraBrowserArgs = []string{
		"--disable-background-networking", "--disable-component-update",
		"--disable-domain-reliability", "--disable-sync",
		`--host-resolver-rules="MAP * ~NOTFOUND"`,
	}
	frontend, err := fs.Sub(assets, "frontend")
	if err != nil {
		log.Fatal(err)
	}

	// トレイの部品はアイコンを一時フォルダーに書き出す。PC 側に残さないよう userdata に向ける。
	if err := os.MkdirAll(host.Temp(), 0o700); err != nil {
		fail(err.Error())
	}
	os.Setenv("TEMP", host.Temp())
	os.Setenv("TMP", host.Temp())

	tray := newTray(host)
	size, state := host.Window(), options.Normal
	if size.Maximised {
		state = options.Maximised
	}
	err = wails.Run(&options.App{
		Title: appName, Width: size.Width, Height: size.Height, WindowStartState: state,
		MinWidth: backend.MinWidth, MinHeight: backend.MinHeight,
		AlwaysOnTop:      host.OnTop(),
		Frameless:        true,
		AssetServer:      &assetserver.Options{Assets: frontend, Handler: backend.IconHandler()},
		BackgroundColour: options.NewRGBA(0, 0, 0, 0),
		OnStartup: func(ctx context.Context) {
			host.Start(ctx, func(event string) { runtime.EventsEmit(ctx, event) })
			tray.start(ctx)
			runtime.EventsOn(ctx, "titlemenu", onTitleMenu)
			runtime.EventsOn(ctx, "language", func(...any) { tray.setTitles() })
		},
		OnBeforeClose: tray.beforeClose,
		OnShutdown:    func(context.Context) { host.Shutdown(); tray.stop() },
		SingleInstanceLock: &options.SingleInstanceLock{
			// 違う版どうしでも同時に起動しないよう、変えない
			UniqueId:               "auth-viewer-2f0c4b5e",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { tray.show() },
		},
		Windows: &windows.Options{
			WebviewUserDataPath: filepath.Join(root, "webview"),
			// 枠もタイトルバーも画面側 (style.css) で描く。ウィンドウそのものは透明にして、丸い角の外を透かす
			WebviewIsTransparent: true, WindowIsTranslucent: true, BackdropType: windows.None,
			DisableFramelessWindowDecorations: true,
		},
		Bind: []any{host.App},
	})
	if err != nil {
		fail(err.Error())
	}
}

// onTitleMenu は、タイトルバーか枠が右クリックされたときに、画面から windowMenu の引数を受け取る。
func onTitleMenu(at ...any) {
	if len(at) != 3 {
		return
	}
	frame, okFrame := at[0].(bool)
	x, okX := at[1].(float64)
	y, okY := at[2].(float64)
	if okFrame && okX && okY {
		windowMenu(frame, int32(x), int32(y))
	}
}
