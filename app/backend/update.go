package backend

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed update-cli.ps1
var updateScript []byte

// UpdateInfo は update-cli.ps1 が -Json で返す内容。
type UpdateInfo struct {
	Current string `json:"current"` // 空なら不明
	Latest  string `json:"latest"`
	Updated bool   `json:"updated"`
	Error   string `json:"error"`
}

// update は update-cli.ps1 に任せる。exe の中から userdata/temp に書き出し、終わったら消す。
func (c *cli) update(checkOnly bool) (UpdateInfo, error) {
	dir := filepath.Dir(c.exe)
	if err := os.MkdirAll(c.temp, 0o700); err != nil {
		return UpdateInfo{}, err
	}
	script, err := os.CreateTemp(c.temp, "update-cli-*.ps1")
	if err != nil {
		return UpdateInfo{}, err
	}
	defer os.Remove(script.Name())
	_, err = script.Write(updateScript)
	if err := errors.Join(err, script.Close()); err != nil {
		return UpdateInfo{}, err
	}
	args := []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script.Name(), "-AppDir", dir, "-Json", "-Lang", language()}
	timeout := 15 * time.Minute // 途中で止めると差し替えが半端になりうるので、長めにする
	if checkOnly {
		args = append(args, "-Check")
		timeout = 2 * time.Minute
	} else {
		// 差し替えの間に ente.exe を動かさない。
		c.mu.Lock()
		defer c.mu.Unlock()
	}
	p := program{
		exe:     filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
		timeout: timeout,
		// PSModulePath は、PowerShell 7 から起動されたときに 5.1 の部品を読めなくする。
		env: childEnv(c.temp, func(name string) bool { return name == "PSMODULEPATH" },
			"PSModuleAnalysisCachePath="+filepath.Join(c.temp, "ps-modules")), // AppData に書かせない
	}
	stdout, stderr, runErr := p.run(append(args, c.updateArgs...)...)
	if runErr == errTimeout {
		return UpdateInfo{}, runErr
	}
	var info UpdateInfo
	if json.Unmarshal(bytes.TrimPrefix(bytes.TrimSpace(stdout), []byte("\ufeff")), &info) != nil {
		return UpdateInfo{}, errors.New(T("更新中のエラー: ", "Update error: ") + strings.TrimSpace(string(stdout)+string(stderr)))
	}
	if info.Error != "" {
		return UpdateInfo{}, errors.New(info.Error)
	}
	return info, runErr
}
