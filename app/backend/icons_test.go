package backend

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFindIcon(t *testing.T) {
	for _, c := range []struct{ chosen, issuer, want string }{
		{"", "GitHub", "custom/github.svg"},
		{"", "Git Hub (work)", "custom/github.svg"},
		{"", "github.com", "custom/github.svg"},
		{"google", "GitHub", "custom/google.svg"},
		{"そんな絵はない", "GitHub", "custom/github.svg"},
		{"", ".ENV", "simple/dotenv.svg"},
		{"", "UIDAI", "custom/aadhaar.svg"},
		{"", "知らないサービス", ""}, {"", "", ""}, {"", ".", ""},
	} {
		if got := findIcon(c.chosen, c.issuer); got.File != c.want {
			t.Errorf("%q %q: %q (期待は %q)", c.chosen, c.issuer, got.File, c.want)
		}
	}
}

func TestIconHandler(t *testing.T) {
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		IconHandler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	_, index := loadIcons()
	for name, i := range index { // 名前だけあって絵がない、ということがないか
		if w := get("/icons/" + i.File); w.Code != 200 || !strings.Contains(w.Body.String(), "<svg") || w.Header().Get("Content-Type") != "image/svg+xml" {
			t.Errorf("%s: %s %d", name, i.File, w.Code)
		}
	}
	for _, path := range []string{"/", "/icons/", "/icons/index.json", "/icons/none.svg", "/icons/../app.go", "/other.svg"} {
		if w := get(path); w.Code != 404 {
			t.Error(path, w.Code)
		}
	}
}

func TestChosenIconIsRead(t *testing.T) {
	list, _ := parseAll([]byte(`otpauth://totp/Work:a?secret=GEZDGNBV&issuer=Work&codeDisplay={"iconSrc":"simpleIcon","iconID":"GitHub"}`))
	if len(list) != 1 || list[0].icon.File != "custom/github.svg" {
		t.Fatalf("%+v", list)
	}
}
