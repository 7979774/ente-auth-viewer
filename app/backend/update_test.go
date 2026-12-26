package backend

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 通信せず、手元に作った偽のリリースで、確認から差し替えまでを通す。
func TestUpdateFromApp(t *testing.T) {
	h := start(t, filepath.Join(t.TempDir(), "userdata"))
	if _, err := h.CheckUpdate(); err == nil {
		t.Fatal("ロック中に動いた")
	}
	if _, err := h.InstallUpdate(); err != errLocked {
		t.Fatal("ente.exe があるのに、ロック中に差し替えようとした", err)
	}
	h.login("correct")

	app, release := filepath.Join(t.TempDir(), "app 日本語"), t.TempDir()
	h.ok(os.Mkdir(app, 0o700))
	write := func(path, text string) { t.Helper(); h.ok(os.WriteFile(path, []byte(text), 0o600)) }
	h.cli.exe = filepath.Join(app, "ente.exe")
	write(h.cli.exe, "old")
	write(filepath.Join(app, "ente-version.txt"), "0.4.9\r\n")

	const name = "ente-cli-v0.4.10-windows-amd64.zip"
	write(filepath.Join(release, "release.json"), `[{"tag_name":"ente-cli-v0.4.10","prerelease":false,"draft":false,"assets":[{"name":"`+name+`","size":1},{"name":"SHA256SUMS","size":1}]}]`)
	signed := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	raw, err := os.ReadFile(signed)
	h.ok(err)
	h.ok(os.WriteFile(filepath.Join(release, "ente.exe"), raw, 0o600))
	zip := filepath.Join(release, name)
	tar := filepath.Join(os.Getenv("SystemRoot"), "System32", "tar.exe")
	if out, err := exec.Command(tar, "-a", "-cf", zip, "-C", release, "ente.exe").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	packed, err := os.ReadFile(zip)
	h.ok(err)
	write(filepath.Join(release, "SHA256SUMS"), fmt.Sprintf("%x  %s\n", sha256.Sum256(packed), name))

	h.cli.updateArgs = []string{"-LocalRelease", release}
	info, err := h.CheckUpdate()
	if err != nil || info.Current != "0.4.9" || info.Latest != "0.4.10" || info.Updated {
		t.Fatalf("%+v %v", info, err)
	}
	// 署名した人が違えば差し替えない。日本語のエラーも化けない
	if _, err := h.InstallUpdate(); err == nil || !strings.Contains(err.Error(), "署名した人が Ente ではありません") {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(h.cli.exe); string(got) != "old" {
		t.Fatal("旧版が変わった")
	}
	h.cli.updateArgs = append(h.cli.updateArgs, "-Signer", "Microsoft")
	info, err = h.InstallUpdate()
	if err != nil || !info.Updated {
		t.Fatalf("%+v %v", info, err)
	}
	if got, _ := os.ReadFile(h.cli.exe); string(got) != string(raw) {
		t.Fatal("差し替わっていない")
	}
	if info, err = h.CheckUpdate(); err != nil || info.Current != info.Latest {
		t.Fatalf("%+v %v", info, err)
	}
	if left, _ := filepath.Glob(filepath.Join(h.cli.temp, "update-cli-*")); len(left) != 0 {
		t.Fatal("書き出したファイルが残った", left)
	}

	// ente.exe がないときは、ロック中でも取得できる
	h.Lock()
	h.ok(os.Remove(h.cli.exe))
	if !h.GetStatus().NoCLI {
		t.Fatal("ないことが分からない")
	}
	if _, err := h.CheckUpdate(); err != errLocked {
		t.Fatal(err)
	}
	info, err = h.InstallUpdate()
	if err != nil || !info.Updated || h.GetStatus().NoCLI {
		t.Fatalf("%+v %v", info, err)
	}
	if got, _ := os.ReadFile(h.cli.exe); !bytes.Equal(got, raw) {
		t.Fatal("取得したものが違う")
	}
}
