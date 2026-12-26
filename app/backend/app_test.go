package backend

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// テストの exe 自身が、FAKE_CLI があるときは ente.exe のふりをする。通信はしない。
func TestMain(m *testing.M) {
	if os.Getenv("FAKE_CLI") != "" {
		fakeCLI()
		return
	}
	systemLanguage = func() string { return "ja" } // どの PC でも同じ文で試す
	os.Exit(m.Run())
}

const uris = `otpauth://totp/GitHub:taro?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=GitHub
otpauth://totp/Amazon:hanako?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Amazon&codeDisplay=%7B%22pinned%22%3Afalse%2C%22note%22%3A%22%E8%B2%B7%E3%81%84%E7%89%A9%22%7D
otpauth://totp/Old:x?secret=GEZDGNBV&issuer=Old&codeDisplay=%7B%22trashed%22%3Atrue%7D
otpauth://totp/Zoo:z?secret=GEZDGNBV&issuer=Zoo&codeDisplay=%7B%22pinned%22%3Atrue%7D
otpauth://totp/Broken:b?secret=!!!&issuer=Broken
`

func fakeCLI() {
	die := func(text string) { fmt.Fprintln(os.Stderr, "Error: "+text); os.Exit(1) }
	home, key := os.Getenv("ENTE_CLI_HOME"), os.Getenv("ENTE_CLI_VAULT_KEY")
	vault, args := filepath.Join(home, "vault.json"), strings.Join(os.Args[1:], " ")
	if os.Getenv("ENTE_CLI_PASSWORD") != "" {
		die("環境変数が漏れています")
	}
	saved, _ := os.ReadFile(vault)
	switch args {
	case "account login --app auth --input - --json --no-input":
		var in map[string]string
		if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
			die(err.Error())
		}
		if strings.HasPrefix(in["email"], "pk") {
			die("passkey login requires an interactive terminal without --input or --no-input")
		}
		if in["email"] == "mfa@example.org" {
			if in["otp"] == "" {
				die("login requires otp in --input; request it with account request-otp --email EMAIL --purpose login")
			}
			if in["totp"] == "" {
				die("login requires Authenticator code; supply totp in --input")
			}
		}
		if !strings.HasPrefix(in["password"], "correct") {
			die("Incorrect password")
		}
		os.WriteFile(vault, []byte(key), 0o600)
	case "account login --app auth --email=pk@example.org", "account login --app auth --email=pk-otp@example.org", "account login --app auth --email=pk-bad@example.org":
		fakePasskey(args, die)
		os.WriteFile(vault, []byte(key), 0o600)
	case "account request-otp --email=mfa@example.org --app auth --purpose login --json --no-input":
		os.WriteFile(filepath.Join(home, "otp-sent"), nil, 0o600)
	case "auth export --plaintext --output - --offline --no-input", "auth export --plaintext --output - --no-input":
		if len(saved) == 0 {
			die("no accounts; use account login --app <APP>")
		}
		if string(saved) != key {
			die("cannot decrypt the CLI vault")
		}
		if os.Getenv("FAKE_CLI") == "401" && !strings.Contains(args, "--offline") {
			die("HTTP 401 at /authenticator/key")
		}
		io.WriteString(os.Stdout, uris)
		if !strings.Contains(args, "--offline") {
			io.WriteString(os.Stdout, "otpauth://totp/New:n?secret=GEZDGNBV&issuer=New\n")
		}
	case "account list --json --offline --no-input":
		io.WriteString(os.Stdout, `[{"email":"a@example.org","selected":true}]`)
	case "account logout --no-input", "account logout --local --no-input":
		os.Remove(vault)
	default:
		die("unexpected arguments: " + args)
	}
}

type harness struct {
	*App
	t      *testing.T
	clock  time.Time
	copied []string
	wiped  int
	events int
}

func start(t *testing.T, root string) *harness {
	t.Helper()
	t.Setenv("FAKE_CLI", "1")
	t.Setenv("ENTE_CLI_PASSWORD", "leak")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if other := os.Getenv("FAKE_EXE"); other != "" { // テスト自体をコンソールなしで作ったときに、偽の CLI だけ普通の exe にする
		exe = other
	}
	app, err := newApp(root, exe)
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{App: app, t: t, clock: time.Unix(59, 0)}
	app.kdf = kdf{MemoryKiB: 64, Passes: 1, Threads: 1} // 重さではなく動作を試す
	app.now = func() time.Time { return h.clock }
	app.emit = func(string) { h.events++ }
	app.copy = func(s string) (uint32, error) { h.copied = append(h.copied, s); return 7, nil }
	app.wipe = func(uint32) error { h.wiped++; return nil }
	return h
}

func (h *harness) ok(err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) state(want string) {
	h.t.Helper()
	if got := h.GetStatus().State; got != want {
		h.t.Fatalf("状態が %q (期待は %q)", got, want)
	}
}

func (h *harness) login(password string) {
	h.t.Helper()
	step, err := h.Login("a@example.org", password, "", "")
	h.ok(err)
	if step != stepDone {
		h.t.Fatal(step)
	}
}

func (h *harness) names() (out []string) {
	h.t.Helper()
	list, err := h.Codes()
	h.ok(err)
	for _, item := range list.Items {
		out = append(out, item.Issuer)
	}
	return out
}

func TestLoginRestartAndUnlock(t *testing.T) {
	root := filepath.Join(t.TempDir(), "日本語 folder")
	h := start(t, root)
	h.state(stateSetup)
	if _, err := h.Login("a@example.org", "bad", "", ""); err == nil || !strings.Contains(err.Error(), "違います") {
		t.Fatal(err)
	}
	if exists(h.path("key.json")) {
		t.Fatal("失敗したログインで鍵が保存された")
	}
	h.login("correct 1")
	h.state(stateOpen)
	if got := h.names(); !slices.Equal(got, []string{"Zoo", "Amazon", "GitHub"}) {
		t.Fatal(got)
	}

	// フォルダーごと別の場所へ移しても開ける
	moved := filepath.Join(t.TempDir(), "usb")
	h.ok(os.Rename(root, moved))
	h = start(t, moved)
	h.state(stateLocked)
	if err := h.Unlock("wrong"); err != errWrongPassword {
		t.Fatal(err)
	}
	if _, err := h.Codes(); err == nil {
		t.Fatal("ロック中に読めた")
	}
	h.ok(h.Unlock("correct 1"))
	list, err := h.Codes()
	h.ok(err)
	if list.Skipped != 1 || list.Items[1].Note != "買い物" || list.Items[2].Code != "287082" || list.Items[2].ValidUntil != 60 {
		t.Fatalf("%+v", list)
	}
	h.ok(h.Sync())
	if !slices.Contains(h.names(), "New") {
		t.Fatal("同期が反映されない")
	}

	// 秘密の値が、自分で書くファイルに平文で残らない
	for _, name := range []string{"key.json"} {
		raw, err := os.ReadFile(h.path(name))
		h.ok(err)
		if strings.Contains(string(raw), "correct") || strings.Contains(string(raw), "GEZDG") {
			t.Fatal(name)
		}
	}
}

func TestTwoStepLogin(t *testing.T) {
	h := start(t, t.TempDir())
	for _, c := range []struct{ otp, totp, want string }{
		{"", "", stepEmailOTP}, {"111111", "", stepTOTP}, {"111111", "222222", stepDone},
	} {
		step, err := h.Login("mfa@example.org", "correct", c.otp, c.totp)
		h.ok(err)
		if step != c.want {
			t.Fatalf("%q (期待は %q)", step, c.want)
		}
	}
	if !exists(filepath.Join(h.cli.home, "otp-sent")) {
		t.Fatal("確認コードを頼んでいない")
	}
	h.state(stateOpen)
}

func TestPIN(t *testing.T) {
	root := t.TempDir()
	h := start(t, root)
	h.login("correct")
	if h.SetPIN("12a4") == nil || h.SetPIN("123") == nil {
		t.Fatal("不正な PIN を受け付けた")
	}
	h.ok(h.SetPIN("1234"))
	raw, err := os.ReadFile(h.path("pin.json"))
	h.ok(err)
	if strings.Contains(string(raw), "1234") {
		t.Fatal("PIN が平文")
	}
	h.Lock()
	h.state(statePIN)
	if h.UnlockWithPIN("0000") == nil {
		t.Fatal("違う PIN で開いた")
	}
	h.ok(h.UnlockWithPIN("1234"))
	h.state(stateOpen)

	// 再起動した直後は PIN では開けない
	h = start(t, root)
	h.state(stateLocked)
	if h.UnlockWithPIN("1234") == nil {
		t.Fatal("起動直後に PIN で開いた")
	}
	h.ok(h.Unlock("correct"))
	h.Lock()
	for range maxPINAttempts {
		if h.UnlockWithPIN("0000") == nil {
			t.Fatal("違う PIN で開いた")
		}
	}
	h.state(stateLocked)
	if h.key != nil || h.UnlockWithPIN("1234") == nil {
		t.Fatal("5回間違えても PIN が使える")
	}
	h.ok(h.Unlock("correct"))
	h.ok(h.SetPIN(""))
	h.Lock()
	h.state(stateLocked)
}

func TestAutoLock(t *testing.T) {
	h := start(t, t.TempDir())
	h.login("correct")
	h.clock = h.clock.Add(14 * time.Minute)
	h.Touch()
	h.clock = h.clock.Add(14 * time.Minute)
	h.lockIfIdle()
	h.state(stateOpen)
	h.clock = h.clock.Add(time.Minute)
	h.lockIfIdle()
	h.state(stateLocked)
	if h.key != nil || h.entries != nil || h.events != 1 {
		t.Fatal("鍵か登録データが残っている")
	}
	h.ok(h.Unlock("correct"))
	h.ok(h.SaveSettings(Settings{AutoLockMinutes: 0, ClipboardSeconds: 0}))
	h.clock = h.clock.Add(100 * time.Hour)
	h.lockIfIdle()
	h.state(stateOpen)
}

func TestCloseToTraySetting(t *testing.T) {
	root := t.TempDir()
	// この項目がない設定ファイルでも、ほかの値を保ったまま「しまう」になる
	if err := os.WriteFile(filepath.Join(root, "settings.json"), []byte(`{"autoLockMinutes":5,"clipboardSeconds":10}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h := start(t, root)
	if !(&Host{h.App}).ClosesToTray() || h.settings.AutoLockMinutes != 5 {
		t.Fatalf("%+v", h.settings)
	}
	h.login("correct")
	h.ok(h.SaveSettings(Settings{AutoLockMinutes: 5, ClipboardSeconds: 10}))
	if (&Host{start(t, root).App}).ClosesToTray() {
		t.Fatal("設定が保存されない")
	}
}

func TestClipboardIsWiped(t *testing.T) {
	h := start(t, t.TempDir())
	h.login("correct")
	h.ok(h.SaveSettings(Settings{AutoLockMinutes: 15, ClipboardSeconds: 1}))
	h.ok(h.Copy("111111"))
	time.Sleep(600 * time.Millisecond)
	h.ok(h.Copy("222222")) // 前の予約で、新しいコピーを消さない
	time.Sleep(700 * time.Millisecond)
	h.mu.Lock()
	early := h.wiped
	h.mu.Unlock()
	time.Sleep(600 * time.Millisecond)
	h.mu.Lock()
	late := h.wiped
	h.mu.Unlock()
	if early != 0 || late != 1 || !slices.Equal(h.copied, []string{"111111", "222222"}) {
		t.Fatal(early, late, h.copied)
	}
	h.Lock()
	if h.Copy("333333") == nil {
		t.Fatal("ロック中にコピーできた")
	}
}

func TestSessionEndedThenLoginWithNewPassword(t *testing.T) {
	root := t.TempDir()
	h := start(t, root)
	h.login("correct old")
	t.Setenv("FAKE_CLI", "401")
	if err := h.Sync(); err == nil || !strings.Contains(err.Error(), "もう一度ログイン") {
		t.Fatal(err)
	}
	if len(h.names()) == 0 {
		t.Fatal("同期の失敗で一覧が消えた")
	}
	h.login("correct new")
	h = start(t, root)
	if h.Unlock("correct old") != errWrongPassword {
		t.Fatal("古いパスワードで開けた")
	}
	h.ok(h.Unlock("correct new"))
	if len(h.names()) == 0 {
		t.Fatal("一覧が空")
	}
}

func TestStartOverKeepsOldData(t *testing.T) {
	root := t.TempDir()
	h := start(t, root)
	h.login("correct")
	h = start(t, root)
	if _, err := h.Login("a@example.org", "correct", "", ""); err == nil {
		t.Fatal("鍵があるのに新しくログインできた")
	}
	h.ok(h.StartOver())
	h.state(stateSetup)
	for _, name := range []string{"key.json", "cli/vault.json"} {
		if found, _ := filepath.Glob(filepath.Join(root, "old-*", name)); len(found) != 1 {
			t.Fatal(name)
		}
	}
	h.login("correct again")
}

func TestLogoutRemovesKeys(t *testing.T) {
	h := start(t, t.TempDir())
	h.login("correct")
	h.ok(h.SetPIN("1234"))
	h.ok(h.Logout(false))
	h.state(stateSetup)
	if exists(h.path("key.json")) || exists(h.path("pin.json")) || h.key != nil {
		t.Fatal("鍵が残っている")
	}
}

func TestMissingCLI(t *testing.T) {
	h := start(t, t.TempDir())
	h.cli.exe = filepath.Join(t.TempDir(), "ente.exe")
	if _, err := h.Login("a@example.org", "correct", "", ""); err != errNoCLI {
		t.Fatal(err)
	}
}

func TestDamagedKeyFileIsLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key.json")
	for _, contents := range []string{"", "{}", `{"version":2}`, `{"version":1,"kdf":{"memoryKiB":4294967295,"passes":1,"threads":1},"salt":"AAAAAAAAAAAAAAAAAAAAAA=="}`} {
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := openKey(path, "x"); err != errKeyFile {
			t.Fatal(contents, err)
		}
		if raw, _ := os.ReadFile(path); string(raw) != contents {
			t.Fatal("ファイルが変わった")
		}
	}
}

func TestDefaultKDF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key.json")
	began := time.Now()
	if err := saveKey(path, "pw", &[32]byte{1}, defaultKDF); err != nil {
		t.Fatal(err)
	}
	t.Logf("鍵の計算: %v", time.Since(began))
	if key, err := openKey(path, "pw"); err != nil || key[0] != 1 {
		t.Fatal(err)
	}
}

func TestEmailIsShownWhileLocked(t *testing.T) {
	root := t.TempDir()
	h := start(t, root)
	email := func(want string) {
		t.Helper()
		if got := h.GetStatus().Email; got != want {
			t.Fatalf("%q (期待は %q)", got, want)
		}
	}
	email("")
	h.login("correct")
	h = start(t, root)
	h.state(stateLocked)
	email("a@example.org")

	// account.json がなければ、次に開いたときに CLI から知る
	h.ok(os.Remove(h.path("account.json")))
	h = start(t, root)
	email("")
	h.ok(h.Unlock("correct"))
	email("a@example.org")
	h = start(t, root)
	email("a@example.org")

	h.ok(h.StartOver())
	email("")
	h.login("correct")
	h.ok(h.Logout(false))
	email("")
	if exists(h.path("account.json")) {
		t.Fatal("ログアウトしてもメールアドレスが残った")
	}
}
