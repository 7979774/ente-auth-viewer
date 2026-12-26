package backend

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"
)

var errTimeout = message{"時間内に終わりませんでした。ネットワークとファイアウォールを確認してください。", "Timed out. Check your network and firewall."}

// program は、画面に出さずに動かして、終わるまで待つプログラム。
type program struct {
	exe, dir string
	env      []string
	stdin    io.Reader
	timeout  time.Duration
}

func (p program) run(args ...string) (stdout, stderr []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.exe, args...)
	cmd.Dir, cmd.Env, cmd.Stdin = p.dir, p.env, p.stdin
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	var out, problem bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &problem
	err = cmd.Run()
	if ctx.Err() != nil {
		err = errTimeout
	}
	return out.Bytes(), problem.Bytes(), err
}

// childEnv は、このアプリの環境変数から drop に当たるものを除き、一時ファイルの置き場所を temp にして add を足す。
func childEnv(temp string, drop func(name string) bool, add ...string) []string {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		name = strings.ToUpper(name)
		return name == "TEMP" || name == "TMP" || drop(name)
	})
	return append(append(env, "TEMP="+temp, "TMP="+temp), add...)
}
