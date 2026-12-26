package backend

import (
	"os"
	"testing"
)

func TestWindowSize(t *testing.T) {
	h := &Host{start(t, t.TempDir()).App}
	first := Window{Width: 440, Height: 680}
	want := func(w Window) {
		t.Helper()
		if got := h.Window(); got != w {
			t.Fatalf("%+v (期待は %+v)", got, w)
		}
	}
	want(first)
	h.SaveWindow(Window{Width: 10, Height: 10})
	want(first)
	wide := Window{Width: 1000, Height: 700, Maximised: true, Placed: true, X: -1200, Y: 30}
	h.SaveWindow(wide)
	want(wide)
	for _, bad := range []string{"{", `{"width":99999,"height":700}`, `{"width":-1,"height":700}`} {
		if err := os.WriteFile(h.App.path("window.json"), []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
		want(first)
	}
}

func TestOnTopWhileLocked(t *testing.T) {
	root := t.TempDir()
	h := start(t, root)
	before := h.settings
	h.ok(h.SetOnTop(true)) // まだログインしていない
	if h.SaveSettings(Settings{AutoLockMinutes: 0}) == nil {
		t.Fatal("ロック中に、ほかの設定を変えられた")
	}
	before.OnTop = true
	if again := start(t, root); again.settings != before || !(&Host{again.App}).OnTop() {
		t.Fatalf("%+v (期待は %+v)", again.settings, before)
	}
}
