package backend

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// fakePasskey は、本物の CLI が端末に出す文をまねる。
func fakePasskey(args string, die func(string)) {
	var mode uint32
	if windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &mode) != nil || windows.GetConsoleMode(windows.Handle(os.Stderr.Fd()), &mode) != nil {
		die("端末ではない")
	}
	if exec.Command("cmd.exe", "/c", "exit").Run() == nil {
		die("子プロセスを作れてしまった")
	}
	input := bufio.NewScanner(os.Stdin)
	ask := func(prompt string) string {
		fmt.Fprint(os.Stderr, prompt)
		input.Scan()
		fmt.Fprintln(os.Stderr, "\r\n"+prompt+"[hidden]")
		return strings.TrimSpace(input.Text())
	}
	if !strings.HasPrefix(ask("Password: "), "correct パス") {
		fmt.Fprintln(os.Stderr, "Incorrect password. Try again.")
		ask("Password: ")
	}
	if strings.Contains(args, "pk-otp") {
		for ask("Email verification code: ") != "654321" {
			fmt.Fprintln(os.Stderr, "Incorrect verification code. Try again.")
		}
	}
	site := "https://accounts.ente.com"
	if strings.Contains(args, "pk-bad") {
		site = "https://accounts.ente.com.example.org"
	}
	fmt.Fprintf(os.Stderr, "Could not open the browser. Open this URL to complete passkey authentication:\n%s/passkeys/verify?clientPackage=io.ente.auth&passkeySessionID=%s&redirect=ente-cli%%3A%%2F%%2Fpasskey\n\n", site, strings.Repeat("a", 300))
	for tries := 0; ; tries++ {
		ask("Press Enter after completing authentication: ")
		if tries == 1 {
			return
		}
		fmt.Fprintln(os.Stderr, "Passkey authentication is not complete.")
	}
}

func passkeyHarness(t *testing.T, root string) (*harness, *[]string) {
	h, opened := start(t, root), &[]string{}
	h.browse = func(link string) error { *opened = append(*opened, link); return nil }
	t.Cleanup(h.CancelLogin)
	return h, opened
}

func (h *harness) step(email, password, otp, want string) {
	h.t.Helper()
	step, err := h.Login(email, password, otp, "")
	h.ok(err)
	if step != want {
		h.t.Fatalf("%q (期待は %q)", step, want)
	}
}

func (h *harness) check(want string) {
	h.t.Helper()
	step, err := h.CheckPasskey()
	h.ok(err)
	if step != want {
		h.t.Fatalf("%q (期待は %q)", step, want)
	}
}

func (h *harness) wants(err error, want string, waiting bool) {
	h.t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		h.t.Fatalf("%v (期待は %q)", err, want)
	}
	if h.GetStatus().Waiting != waiting {
		h.t.Fatal("確認待ちの状態が違う")
	}
}

func (h *harness) fails(email, password, otp, want string, waiting bool) {
	h.t.Helper()
	_, err := h.Login(email, password, otp, "")
	h.wants(err, want, waiting)
}

func TestPasskeyInBrowser(t *testing.T) {
	root := t.TempDir()
	h, opened := passkeyHarness(t, root)
	const email, password = "pk@example.org", "correct パス"
	h.step(email, password, "", stepPasskey)
	h.ok(h.OpenPasskeyPage())
	link := "https://accounts.ente.com/passkeys/verify?clientPackage=io.ente.auth&passkeySessionID=" + strings.Repeat("a", 300) + "&redirect=ente-cli%3A%2F%2Fpasskey"
	if len(*opened) != 1 || (*opened)[0] != link {
		t.Fatal(*opened)
	}
	h.check(stepPasskey)
	h.check(stepDone)
	h.state(stateOpen)
	if h.GetStatus().Waiting {
		t.Fatal("終わったのに確認待ちのまま")
	}
	h = start(t, root)
	h.ok(h.Unlock(password))
	if len(h.names()) == 0 {
		t.Fatal("一覧が空")
	}
}

func TestPasskeyAfterEmailCode(t *testing.T) {
	h, _ := passkeyHarness(t, t.TempDir())
	const email, password = "pk-otp@example.org", "correct パス"
	h.step(email, password, "111111", stepNewOTP)
	h.wants(h.OpenPasskeyPage(), "中断", true) // まだ確認ページがない
	h.fails(email, password, "", "新しい確認コード", true)
	h.fails(email, password, "000000", "確認コードが違います", true)
	h.step(email, password, "654321", stepPasskey)
}

func TestPasskeyFailures(t *testing.T) {
	h, opened := passkeyHarness(t, t.TempDir())
	h.fails("pk@example.org", "wrong", "", "パスワードが違います", false)
	h.fails("pk-bad@example.org", "correct パス", "", "公式サイト以外", false)
	if len(*opened) != 0 {
		t.Fatal(*opened)
	}
	h.step("pk@example.org", "correct パス", "", stepPasskey)
	term := h.passkey.term
	term.kill() // CLI が勝手に終わった場合
	<-term.done
	_, err := h.CheckPasskey()
	h.wants(err, "中断", false)
	h.step("pk@example.org", "correct パス", "", stepPasskey)
	h.CancelLogin()
	_, err = h.CheckPasskey()
	h.wants(err, "中断", false)
	h.state(stateSetup)
}

func TestOfficialPage(t *testing.T) {
	for link, want := range map[string]bool{
		"https://accounts.ente.com/passkeys/verify?a": true, "https://accounts.ente.io/passkeys/verify?a": true,
		"http://accounts.ente.com/passkeys/verify?a": false, "https://accounts.ente.com@evil.example/passkeys/verify?a": false,
		"https://evilente.com/passkeys/verify?a": false, "https://accounts.ente.com:8443/passkeys/verify?a": false, "": false,
	} {
		if officialPage(link) != want {
			t.Error(link)
		}
	}
}

func TestPlainText(t *testing.T) {
	got := plainText([]byte("\x1b[?25l\x1b[2J\x1b[m\x1b[H\x1b]0;C:\\ente.exe\x07Error:\x1b[1CHTTP\x1b[1C401\x1b[K\r\n"))
	if got != "\nError: HTTP 401\n" {
		t.Fatalf("%q", got)
	}
}
