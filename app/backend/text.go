package backend

import (
	"fmt"
	"strings"
	"sync/atomic"

	"golang.org/x/sys/windows"
)

// message は、日本語と英語の文。取り出すときに、そのときの言語で選ぶ。そのままエラーとしても使える。
type message struct{ ja, en string }

func (m message) Error() string { return T(m.ja, m.en) }

func (m message) wrap(err error) error { return fmt.Errorf("%s: %w", m.Error(), err) }

// T は、今の言語の文を返す。
func T(ja, en string) string {
	if language() == "en" {
		return en
	}
	return ja
}

var english atomic.Bool

func init() { setLanguage("") }

func language() string {
	if english.Load() {
		return "en"
	}
	return "ja"
}

// setLanguage の空は、Windows の表示言語に合わせる。日本語でなければ英語にする。
func setLanguage(chosen string) {
	if chosen == "" {
		chosen = systemLanguage()
	}
	english.Store(chosen != "ja")
}

// systemLanguage は、テストで差し替える。
var systemLanguage = func() string {
	const byName = 0x8 // MUI_LANGUAGE_NAME
	names, err := windows.GetUserPreferredUILanguages(byName)
	if err == nil && len(names) > 0 && strings.HasPrefix(strings.ToLower(names[0]), "ja") {
		return "ja"
	}
	return "en"
}
