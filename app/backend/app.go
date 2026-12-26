package backend

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

const (
	stateSetup  = "setup"  // まだログインしていない
	stateLocked = "locked" // Ente のパスワードが必要
	statePIN    = "pin"    // PIN で開ける
	stateOpen   = "open"
)

// App の公開メソッドだけが画面 (JavaScript) から呼べる。
// 秘密の鍵や登録データの原文は画面に渡さない。
type App struct {
	root string
	cli  *cli
	kdf  kdf
	now  func() time.Time
	emit func(event string)
	copy func(text string) (uint32, error)
	wipe func(seq uint32) error

	browse func(link string) error

	auth    sync.Mutex    // パスワードを扱う処理を1つずつにする。mu より先に取る
	passkey *passkeyLogin // 確認待ちのログイン。auth で守る
	waiting atomic.Bool   // passkey があるか。画面に知らせる用

	mu           sync.Mutex
	key          *[32]byte
	email        string // ロック画面に出す。account.json に保存する
	open         bool
	session      int // ロックのたびに進む。古い処理の結果を捨てるため
	entries      []entry
	skipped      int
	pin          string
	pinFailures  int
	lastActivity time.Time
	settings     Settings
	copied       uint32
	copyID       int
}

func newApp(root, exe string) (*App, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	probe := filepath.Join(root, ".write-test")
	if err := os.WriteFile(probe, nil, 0o600); err != nil {
		return nil, err
	}
	if err := os.Remove(probe); err != nil {
		return nil, err
	}
	a := &App{
		root: root,
		cli:  &cli{exe: exe, home: filepath.Join(root, "cli"), temp: filepath.Join(root, "temp")},
		kdf:  defaultKDF, now: time.Now, emit: func(string) {},
		copy: copySecret, wipe: clearIfUnchanged, browse: openInBrowser(os.Environ()),
		settings: Settings{AutoLockMinutes: 15, ClipboardSeconds: 30, CloseToTray: true},
	}
	loaded := a.settings
	if readJSON(a.path("settings.json"), &loaded) && loaded.valid() {
		a.settings = loaded
	}
	setLanguage(a.settings.Language)
	var saved account
	if readJSON(a.path("account.json"), &saved) {
		a.email = saved.Email
	}
	return a, nil
}

func (a *App) path(name string) string { return filepath.Join(a.root, name) }

type Status struct {
	State    string   `json:"state"`
	Waiting  bool     `json:"waiting"` // パスキーの確認待ち
	NoCLI    bool     `json:"noCli"`   // ente.exe がない
	HasPIN   bool     `json:"hasPin"`
	Email    string   `json:"email"`
	Language string   `json:"language"` // 実際に使う言語。ja / en
	Settings Settings `json:"settings"`
}

func (a *App) GetStatus() Status {
	waiting := a.waiting.Load()
	a.mu.Lock()
	defer a.mu.Unlock()
	state := stateLocked
	switch {
	case a.open:
		state = stateOpen
	case a.key != nil && a.pin != "":
		state = statePIN
	case !exists(a.path("key.json")):
		state = stateSetup
	}
	return Status{State: state, Waiting: waiting, NoCLI: a.cli.missing(), HasPIN: a.pin != "", Email: a.email, Language: language(), Settings: a.settings}
}

func (a *App) CLIVersion() string { return a.cli.version() }

// CheckUpdate と InstallUpdate は、画面のボタンを押したときだけ動く。
func (a *App) CheckUpdate() (UpdateInfo, error)   { return a.update(true) }
func (a *App) InstallUpdate() (UpdateInfo, error) { return a.update(false) }

func (a *App) update(checkOnly bool) (UpdateInfo, error) {
	// ente.exe がないとロックも解除できないので、そのときの取得だけはロック中でも通す
	if checkOnly || !a.cli.missing() {
		if _, _, err := a.current(); err != nil {
			return UpdateInfo{}, err
		}
	}
	return a.cli.update(checkOnly)
}

func (a *App) shutdown() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lock(true)
	if a.settings.ClipboardSeconds > 0 {
		a.clearCopied()
	}
}
