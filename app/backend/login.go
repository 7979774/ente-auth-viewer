package backend

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Login は次に必要な入力 (done / otp / totp / new-otp / passkey) を返す。
func (a *App) Login(email, password, otp, totp string) (string, error) {
	a.auth.Lock()
	defer a.auth.Unlock()
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return "", message{"メールアドレスとパスワードを入力してください。", "Enter your email address and password."}
	}
	if p := a.passkey; p != nil {
		if p.email == email && p.password == password {
			return a.passkeyStep(func() (string, error) { return p.next(otp) })
		}
		a.dropPasskey() // 入力が変わったので、最初からやり直す
	}
	a.mu.Lock()
	key, open := a.key, a.open
	a.mu.Unlock()
	keyFile := a.path("key.json")
	if !open {
		if exists(keyFile) {
			return "", message{"先に、ロックを解除してください。", "Unlock the app first."}
		}
		// 途中で終わった前回の残り。鍵がなく二度と読めないが、消さずに移す。
		if exists(filepath.Join(a.cli.home, "vault.json")) {
			if err := a.setAside(); err != nil {
				return "", err
			}
		}
		key = new([32]byte)
		rand.Read(key[:])
	}

	err := a.cli.login(key, credentials{email, password, strings.TrimSpace(otp), strings.TrimSpace(totp)})
	var ce *cliError
	if errors.As(err, &ce) {
		switch ce.needs() {
		case stepEmailOTP:
			if err := a.cli.requestOTP(key, email); err != nil {
				return "", friendly(err)
			}
			return stepEmailOTP, nil
		case stepTOTP:
			return stepTOTP, nil
		case stepPasskey:
			p, err := a.startPasskey(key, email, password)
			if err != nil {
				return "", err
			}
			a.passkey = p
			a.waiting.Store(true)
			return a.passkeyStep(func() (string, error) { return p.begin() })
		}
	}
	if err != nil {
		return "", friendly(err)
	}
	return a.finishLogin(key, email, password)
}

func (a *App) finishLogin(key *[32]byte, email, password string) (string, error) {
	// Ente が正しいと認めたパスワードだけで鍵を保護する。
	if err := saveKey(a.path("key.json"), password, key, a.kdf); err != nil {
		return "", err
	}
	a.remember(email)
	a.mu.Lock()
	a.key = key
	a.mu.Unlock()
	return stepDone, a.enter(key)
}

func (a *App) Sync() error {
	key, session, err := a.current()
	if err != nil {
		return err
	}
	raw, err := a.cli.codes(key, false)
	if err != nil {
		return friendly(err)
	}
	entries, skipped := parseAll(raw)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.open && a.session == session { // 同期中にロックされたら捨てる
		a.entries, a.skipped = entries, skipped
	}
	return nil
}

// StartOver は、以前のパスワードも忘れたとき用。何も消さずに移すだけ。
func (a *App) StartOver() error {
	a.auth.Lock()
	defer a.auth.Unlock()
	a.dropPasskey()
	a.mu.Lock()
	a.lock(true)
	a.mu.Unlock()
	err := a.setAside()
	if err == nil {
		a.forget()
	}
	return err
}

func (a *App) setAside() error {
	target := a.path("old-" + a.now().Format("20060102-150405.000"))
	if err := os.Mkdir(target, 0o700); err != nil {
		return err
	}
	// key.json を最後にする。途中で失敗しても、もう一度やり直せる。
	for _, name := range []string{"cli", "pin.json", "account.json", "key.json"} {
		if from := a.path(name); exists(from) {
			if err := os.Rename(from, filepath.Join(target, name)); err != nil {
				return message{"前のデータを移動できませんでした", "Could not move the previous data"}.wrap(err)
			}
		}
	}
	return nil
}

// Logout は、local ならサーバーに知らせず、この端末の分だけを消す。
func (a *App) Logout(local bool) error {
	a.auth.Lock()
	defer a.auth.Unlock()
	key, _, err := a.current()
	if err != nil {
		return err
	}
	err = a.cli.logout(key, local)
	var ce *cliError
	if err != nil && !(errors.As(err, &ce) && ce.has("no accounts; use")) {
		return friendly(err)
	}
	for _, name := range []string{"pin.json", "account.json", "key.json"} {
		if err := removeFile(a.path(name)); err != nil {
			return err
		}
	}
	a.forget()
	a.mu.Lock()
	a.lock(true)
	a.mu.Unlock()
	a.emit("locked")
	return nil
}

type account struct {
	Email string `json:"email"`
}

// remember は、ログインしているメールアドレスを覚える。次に開くとき、誰のパスワードかを示すため。
func (a *App) remember(email string) {
	if email == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.email != email && writeJSON(a.path("account.json"), account{email}) == nil {
		a.email = email
	}
}

func (a *App) forget() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.email = ""
}
