package backend

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// cli は公式の ente.exe を呼び出す。秘密の値は引数に載せず
// (他のプログラムから見えるため)、標準入力か環境変数で渡す。
type cli struct {
	exe, home, temp string
	updateArgs      []string   // テスト用
	loginArgs       []string   // テスト用。このPC内の偽のサーバーを指定する
	mu              sync.Mutex // 同時に2つ動かさない
}

type cliError struct{ text string }

func (e *cliError) Error() string { return e.text }

var errNoCLI = message{"ente.exe がありません。EnteAuthViewer.exe と同じフォルダーに置いてください。", "ente.exe is missing. Put it in the same folder as EnteAuthViewer.exe."}

func (c *cli) missing() bool {
	_, err := os.Stat(c.exe)
	return err != nil
}

func (c *cli) prepare() error {
	if c.missing() {
		return errNoCLI
	}
	for _, dir := range []string{c.home, c.temp} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return nil
}

func (c *cli) env(key *[32]byte) []string {
	return childEnv(c.temp,
		func(name string) bool { return strings.HasPrefix(name, "ENTE_") || name == "RUST_LOG" },
		"ENTE_CLI_HOME="+c.home,
		"ENTE_CLI_VAULT_KEY="+base64.StdEncoding.EncodeToString(key[:]))
}

// terminal は、CLI を見えない端末で動かす。人の操作が必要なパスキーの確認だけに使う。
func (c *cli) terminal(key *[32]byte, args ...string) (*terminal, error) {
	if err := c.prepare(); err != nil {
		return nil, err
	}
	return startTerminal(c.exe, filepath.Dir(c.exe), c.env(key), args...)
}

func (c *cli) run(key *[32]byte, stdin []byte, timeout time.Duration, args ...string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.prepare(); err != nil {
		return nil, err
	}
	p := program{exe: c.exe, dir: filepath.Dir(c.exe), env: c.env(key), stdin: bytes.NewReader(stdin), timeout: timeout}
	stdout, stderr, err := p.run(append(args, "--no-input")...)
	if err == errTimeout {
		return nil, err
	}
	if err != nil {
		text := strings.TrimSpace(string(stderr))
		if text == "" {
			text = err.Error()
		}
		return nil, &cliError{strings.TrimPrefix(text, "Error: ")}
	}
	return stdout, nil
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	OTP      string `json:"otp,omitempty"`
	TOTP     string `json:"totp,omitempty"`
}

func (c *cli) login(key *[32]byte, cred credentials) error {
	input, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	_, err = c.run(key, input, 3*time.Minute, append([]string{"account", "login", "--app", "auth", "--input", "-", "--json"}, c.loginArgs...)...)
	return err
}

func (c *cli) requestOTP(key *[32]byte, email string) error {
	_, err := c.run(key, nil, time.Minute, append([]string{"account", "request-otp", "--email=" + email,
		"--app", "auth", "--purpose", "login", "--json"}, c.loginArgs...)...)
	return err
}

// codes は otpauth:// の行を返す。offline なら前回同期した分を使い、通信しない。
func (c *cli) codes(key *[32]byte, offline bool) ([]byte, error) {
	args := []string{"auth", "export", "--plaintext", "--output", "-"}
	if offline {
		args = append(args, "--offline")
	}
	return c.run(key, nil, 2*time.Minute, args...)
}

func (c *cli) logout(key *[32]byte, local bool) error {
	args := []string{"account", "logout"}
	if local {
		args = append(args, "--local")
	}
	_, err := c.run(key, nil, time.Minute, args...)
	return err
}

// email は、ログイン中のメールアドレスを返す。通信しない。分からなければ空。
func (c *cli) email(key *[32]byte) string {
	out, err := c.run(key, nil, 20*time.Second, "account", "list", "--json", "--offline")
	var accounts []struct{ Email string }
	if err != nil || json.Unmarshal(out, &accounts) != nil || len(accounts) != 1 {
		return ""
	}
	return accounts[0].Email
}

func (c *cli) version() string {
	out, err := c.run(new([32]byte), nil, 20*time.Second, "--version")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ログインの次の段階。画面はこれを見て入力欄を出す。
const (
	stepDone     = "done"
	stepEmailOTP = "otp"
	stepTOTP     = "totp"
	stepNewOTP   = "new-otp" // メールの確認コードをもう一度(パスキーのとき)
	stepPasskey  = "passkey" // パスキーの確認を待っている
)

func (e *cliError) has(parts ...string) bool {
	text := strings.ToLower(e.text)
	for _, part := range parts {
		if strings.Contains(text, strings.ToLower(part)) {
			return true
		}
	}
	return false
}

// needs は、CLI が次に求めている入力を返す。
func (e *cliError) needs() string {
	switch {
	case e.has("login requires otp", "supply otp in"):
		return stepEmailOTP
	case e.has("supply totp in"):
		return stepTOTP
	case e.has("passkey login requires"):
		return stepPasskey
	}
	return ""
}

func (e *cliError) sessionEnded() bool {
	return e.has("HTTP 401", "Session is invalid", "no accounts; use", "is not logged into")
}

// friendly は、よくあるエラーをわかりやすい文にする。それ以外は CLI の文をそのまま見せる。
// 「コードが違います」と「ログインの期限が切れ」は、画面側 (i18n.js) でも見分けに使う。
func friendly(err error) error {
	var ce *cliError
	if !errors.As(err, &ce) {
		return err
	}
	for _, m := range []struct {
		part string
		text message
	}{
		{"Incorrect password", message{"パスワードが違います。", "The password is incorrect."}},
		{"Incorrect email verification code", message{"確認コードが違います。", "The verification code is incorrect."}},
		{"verification code has expired", message{"確認コードの期限が切れました。もう一度ログインしてください。", "The verification code has expired. Please log in again."}},
		{"Too many incorrect", message{"入力の間違いが続きました。しばらく待ってからお試しください。", "Too many incorrect attempts. Please wait a while and try again."}},
		{"Incorrect TOTP code", message{"2段階認証のコードが違います。", "The two-factor code is incorrect."}},
		{"Account is not registered", message{"このメールアドレスは登録されていません。", "This email address is not registered."}},
		{"does not match the saved account", message{"前回と別のアカウントです。前回と同じアカウントでログインしてください。", "This is a different account. Please log in with the same account as before."}},
		{"cannot reach the selected Ente server", message{"サーバーに接続できません。ネットワークとファイアウォールを確認してください。", "Could not reach the server. Check your network and firewall."}},
	} {
		if ce.has(m.part) {
			return m.text
		}
	}
	if ce.sessionEnded() {
		return message{"ログインの期限が切れました。もう一度ログインしてください。", "Your session has expired. Please log in again."}
	}
	return errors.New(T("エラー: ", "Error: ") + ce.text)
}
