package backend

import (
	"strings"
)

type Settings struct {
	AutoLockMinutes  int    `json:"autoLockMinutes"`  // 0 = しない
	ClipboardSeconds int    `json:"clipboardSeconds"` // 0 = 消さない
	CloseToTray      bool   `json:"closeToTray"`      // × を押しても終了せず、トレイにしまう
	Compact          bool   `json:"compact"`
	OnTop            bool   `json:"onTop"`
	Language         string `json:"language"` // ja / en。空なら Windows に合わせる
}

func (s Settings) valid() bool {
	return s.AutoLockMinutes >= 0 && s.AutoLockMinutes <= 24*60 &&
		s.ClipboardSeconds >= 0 && s.ClipboardSeconds <= 600 &&
		(s.Language == "" || s.Language == "ja" || s.Language == "en")
}

func (a *App) SaveSettings(s Settings) error {
	before := language()
	if err := a.saveSettings(s); err != nil {
		return err
	}
	if language() != before {
		a.emit("language")
	}
	return nil
}

func (a *App) saveSettings(s Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.open {
		return errLocked
	}
	if !s.valid() {
		return message{"設定を保存できませんでした。", "Could not save the settings."}
	}
	if err := a.storeSettings(s); err != nil {
		return err
	}
	setLanguage(s.Language)
	return nil
}

// SetOnTop は、安全に関わらないので、ロック中でも変えられる。
func (a *App) SetOnTop(on bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.settings
	s.OnTop = on
	return a.storeSettings(s)
}

// storeSettings は a.mu を持って呼ぶ。
func (a *App) storeSettings(s Settings) error {
	if err := writeJSON(a.path("settings.json"), s); err != nil {
		return err
	}
	a.settings = s
	return nil
}

// SetPIN は、空なら PIN をなくす。
func (a *App) SetPIN(pin string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.open {
		return errLocked
	}
	if pin == "" {
		if err := removeFile(a.path("pin.json")); err != nil {
			return err
		}
		a.pin = ""
		return nil
	}
	if len(pin) < 4 || len(pin) > 32 || strings.Trim(pin, "0123456789") != "" {
		return message{"PIN は4桁以上の数字で入力してください。", "The PIN must be at least 4 digits."}
	}
	if err := writeJSON(a.path("pin.json"), seal([]byte(pin), a.key)); err != nil {
		return err
	}
	a.pin, a.pinFailures = pin, 0
	return nil
}
