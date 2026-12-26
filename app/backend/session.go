package backend

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"
)

var errLocked = message{"ロック中です。", "The app is locked."}

const maxPINAttempts = 5

// current は、開いているときだけ鍵を返す。
func (a *App) current() (*[32]byte, int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.open {
		return nil, 0, errLocked
	}
	return a.key, a.session, nil
}

// Touch は、画面が操作されたことを伝える。
func (a *App) Touch() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastActivity = a.now()
}

func (a *App) Lock() {
	a.mu.Lock()
	a.lock(false)
	a.mu.Unlock()
	a.emit("locked")
}

// lock は a.mu を持って呼ぶ。full なら PIN があっても鍵を捨てる。
func (a *App) lock(full bool) {
	a.open, a.entries, a.skipped = false, nil, 0
	a.session++
	if full || a.pin == "" {
		a.key, a.pin, a.pinFailures = nil, "", 0
	}
}

func (a *App) lockIfIdle() {
	a.mu.Lock()
	limit := time.Duration(a.settings.AutoLockMinutes) * time.Minute
	// Round(0) で実時刻の差にする。スリープ中の時間も数えるため。
	idle := a.now().Round(0).Sub(a.lastActivity.Round(0))
	due := a.open && limit > 0 && idle >= limit
	if due {
		a.lock(false)
	}
	a.mu.Unlock()
	if due {
		a.emit("locked")
	}
}

func (a *App) watch(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.lockIfIdle()
		}
	}
}

func (a *App) Unlock(password string) error {
	a.auth.Lock()
	defer a.auth.Unlock()
	key, err := openKey(a.path("key.json"), password)
	if err != nil {
		return err
	}
	pin := ""
	var box []byte
	if readJSON(a.path("pin.json"), &box) {
		if plain, ok := unseal(box, key); ok {
			pin = string(plain)
		}
	}
	a.mu.Lock()
	a.key, a.pin = key, pin
	a.mu.Unlock()
	return a.enter(key)
}

func (a *App) UnlockWithPIN(pin string) error {
	a.auth.Lock()
	defer a.auth.Unlock()
	a.mu.Lock()
	if a.key == nil || a.pin == "" || a.open {
		a.mu.Unlock()
		return message{"パスワードを入力してください。", "Enter your password."}
	}
	if subtle.ConstantTimeCompare([]byte(pin), []byte(a.pin)) != 1 {
		a.pinFailures++
		left := maxPINAttempts - a.pinFailures
		if left <= 0 {
			a.lock(true)
		}
		a.mu.Unlock()
		if left <= 0 {
			a.emit("locked")
			return message{"PIN を5回間違えました。パスワードを入力してください。", "Incorrect PIN 5 times. Enter your password."}
		}
		return fmt.Errorf(T("PIN が違います。あと%d回間違えると、パスワードが必要です。", "Incorrect PIN. Attempts left before the password is required: %d"), left)
	}
	key := a.key
	a.mu.Unlock()
	return a.enter(key)
}

// enter は、前回同期した分を読んで開く。通信しない。
// 読めなくても開き、画面から同期やログインをやり直せるようにする。
func (a *App) enter(key *[32]byte) error {
	raw, err := a.cli.codes(key, true)
	entries, skipped := parseAll(raw)
	a.mu.Lock()
	known := a.email != ""
	a.mu.Unlock()
	if !known && err == nil { // account.json がないとき
		a.remember(a.cli.email(key))
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if errors.Is(err, errNoCLI) {
		a.lock(true)
		return err
	}
	a.key, a.open, a.pinFailures, a.lastActivity = key, true, 0, a.now()
	a.entries, a.skipped = entries, skipped
	return nil
}
