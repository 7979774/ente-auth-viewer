package backend

import (
	"strings"
	"testing"
)

func TestLanguage(t *testing.T) {
	t.Cleanup(func() { setLanguage("ja") })
	root := t.TempDir()
	h := start(t, root)
	h.login("correct")
	events := 0
	h.emit = func(event string) {
		if event == "language" {
			events++
		}
	}
	choose := func(language, want string, wantEvents int) {
		t.Helper()
		s := h.settings
		s.Language = language
		h.ok(h.SaveSettings(s))
		if got := h.GetStatus().Language; got != want || events != wantEvents {
			t.Fatalf("%q %d回 (期待は %q %d回)", got, events, want, wantEvents)
		}
	}
	choose("ja", "ja", 0) // 見た目が変わらなければ知らせない
	choose("en", "en", 1)
	if err := h.UnlockWithPIN("1"); err == nil || err.Error() != "Enter your password." {
		t.Fatal(err)
	}
	s := h.settings
	s.Language = "fr"
	if err := h.SaveSettings(s); err == nil || !strings.HasPrefix(err.Error(), "Could not save") {
		t.Fatal(err)
	}
	setLanguage("")
	if start(t, root); language() != "en" {
		t.Fatal("選んだ言語を覚えていない")
	}
	choose("", "ja", 2)
}
