package backend

import (
	"errors"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// passkeyLogin は、パスキーが必要なアカウントのログイン。確認が済むまで CLI を待たせておく。
type passkeyLogin struct {
	term            *terminal
	key             *[32]byte
	email, password string
	waiting         string // 次に必要な入力 (stepNewOTP / stepPasskey)
	link            string // Ente の確認ページ
	expire          *time.Timer
}

const (
	passkeyLimit = 10 * time.Minute // 放置したら CLI を止める
	passkeyReply = 90 * time.Second

	askPassword   = "Password:"
	askEmailCode  = "Email verification code:"
	askPasskey    = "Press Enter after completing authentication"
	wrongPassword = "Incorrect password"
	wrongCode     = "Incorrect verification code"
	expiredCode   = "Verification code expired"
	notYet        = "Passkey authentication is not complete"
)

var verifyURL = regexp.MustCompile(`https?://\S+/passkeys/verify\?\S+`)

func (a *App) startPasskey(key *[32]byte, email, password string) (*passkeyLogin, error) {
	term, err := a.cli.terminal(key, append([]string{"account", "login", "--app", "auth", "--email=" + email}, a.cli.loginArgs...)...)
	if err != nil {
		return nil, err
	}
	p := &passkeyLogin{term: term, key: key, email: email, password: password}
	p.expire = time.AfterFunc(passkeyLimit, term.kill)
	return p, nil
}

func (p *passkeyLogin) stop() {
	p.expire.Stop()
	p.term.kill()
	<-p.term.done
}

// begin は、パスワードを渡し、次に必要な入力まで進める。
func (p *passkeyLogin) begin() (string, error) {
	got, text, err := p.term.wait(passkeyReply, askPassword)
	if err != nil {
		return "", err
	}
	if got == "" {
		return "", p.failure(text)
	}
	if err := p.term.send(p.password); err != nil {
		return "", err
	}
	return p.until(askPasskey, askEmailCode, wrongPassword)
}

// next は、画面で入力や確認が済んだあとに呼ぶ。
func (p *passkeyLogin) next(otp string) (string, error) {
	if p.waiting == stepNewOTP {
		otp = strings.TrimSpace(otp)
		if otp == "" {
			return "", retry{message{"新しい確認コードを入力してください。", "Enter the new verification code."}}
		}
		if err := p.term.send(otp); err != nil {
			return "", err
		}
		return p.until(wrongCode, expiredCode, askPasskey, wrongPassword)
	}
	if err := p.term.send(""); err != nil {
		return "", err
	}
	return p.until(notYet, wrongPassword)
}

// retry は、CLI がまだ待っていて、同じところからやり直せるエラー。
type retry struct{ error }

func (p *passkeyLogin) until(wants ...string) (string, error) {
	got, text, err := p.term.wait(passkeyReply, wants...)
	if err != nil {
		return "", err
	}
	switch got {
	case askEmailCode:
		p.waiting = stepNewOTP
		return stepNewOTP, nil
	case askPasskey:
		link := verifyURL.FindString(text)
		if !officialPage(link) {
			return "", message{"公式サイト以外に案内されたため、中止しました。", "Stopped because the link was not to an official Ente site."}
		}
		p.waiting, p.link = stepPasskey, link
		return stepPasskey, nil
	case wrongPassword:
		return "", friendly(&cliError{wrongPassword})
	case wrongCode:
		return "", retry{message{"確認コードが違います。", "The verification code is incorrect."}}
	case expiredCode:
		return "", retry{message{"確認コードの期限が切れたため、新しいコードを送りました。", "The verification code expired, so a new one was sent."}}
	case notYet:
		return stepPasskey, nil
	}
	if p.term.code != 0 {
		return "", p.failure(text)
	}
	return stepDone, nil
}

// failure は、CLI が終わったときのエラー文を取り出す。
func (p *passkeyLogin) failure(text string) error {
	if i := strings.LastIndex(text, "Error: "); i >= 0 {
		return friendly(&cliError{strings.TrimSpace(text[i+len("Error: "):])})
	}
	return errPasskeyEnded
}

func officialPage(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return strings.HasSuffix(host, ".ente.com") || strings.HasSuffix(host, ".ente.io")
}

// openInBrowser は、アプリ用に変える前の環境変数で、既定のブラウザを開く。
func openInBrowser(env []string) func(string) error {
	return func(link string) error {
		cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link)
		cmd.Env = env
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err != nil {
			return err
		}
		go func() { _ = cmd.Wait() }()
		return nil
	}
}

func (a *App) OpenPasskeyPage() error {
	a.auth.Lock()
	defer a.auth.Unlock()
	p, err := a.waitingPasskey()
	if err != nil {
		return err
	}
	if err := a.browse(p.link); err != nil {
		return message{"ブラウザを開けませんでした。", "Could not open the browser."}
	}
	return nil
}

// CheckPasskey は、ブラウザでの確認が済んだかを調べる。まだなら stepPasskey を返す。
func (a *App) CheckPasskey() (string, error) {
	a.auth.Lock()
	defer a.auth.Unlock()
	p, err := a.waitingPasskey()
	if err != nil {
		return "", err
	}
	return a.passkeyStep(func() (string, error) { return p.next("") })
}

// waitingPasskey は a.auth を持って呼ぶ。
func (a *App) waitingPasskey() (*passkeyLogin, error) {
	if a.passkey == nil || a.passkey.waiting != stepPasskey {
		return nil, errPasskeyEnded
	}
	select {
	case <-a.passkey.term.done: // 時間切れなどで CLI が終わっていた
		a.dropPasskey()
		return nil, errPasskeyEnded
	default:
		return a.passkey, nil
	}
}

var errPasskeyEnded = message{"ログインが中断されました。もう一度ログインしてください。", "The login was interrupted. Please log in again."}

func (a *App) CancelLogin() {
	a.auth.Lock()
	defer a.auth.Unlock()
	a.dropPasskey()
}

// dropPasskey は a.auth を持って呼ぶ。
func (a *App) dropPasskey() {
	if a.passkey != nil {
		a.passkey.stop()
		a.passkey = nil
		a.waiting.Store(false)
	}
}

// passkeyStep は a.auth を持って呼ぶ。
func (a *App) passkeyStep(run func() (string, error)) (string, error) {
	step, err := run()
	var again retry
	if errors.As(err, &again) {
		return "", again.error
	}
	if err != nil {
		a.dropPasskey()
		return "", err
	}
	if step != stepDone {
		return step, nil
	}
	p := a.passkey
	a.dropPasskey()
	return a.finishLogin(p.key, p.email, p.password)
}
