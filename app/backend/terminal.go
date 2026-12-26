package backend

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// terminal は、見えない端末 (Windows の疑似コンソール) でプログラムを動かす。
// 公式 CLI のパスキー確認は、人が端末で操作しているときにしか動かないため。
type terminal struct {
	in      *os.File
	changed chan struct{} // 出力が増えたときの合図
	done    chan struct{} // 終わって、出力もすべて読んだ

	mu      sync.Mutex
	raw     []byte
	mark    int // 最後に入力した時点の raw の長さ
	process windows.Handle
	code    uint32
}

// CLI が、鍵の入った環境変数ごとブラウザを起動しないよう、子プロセスを作らせない。
// (PROC_THREAD_ATTRIBUTE_CHILD_PROCESS_POLICY / PROCESS_CREATION_CHILD_PROCESS_RESTRICTED)
const (
	attributeChildProcessPolicy = 0x0002000E
	childProcessRestricted      = uint32(1)
)

func startTerminal(exe, dir string, env []string, args ...string) (_ *terminal, err error) {
	var inRead, inWrite, outRead, outWrite, console windows.Handle
	if err = windows.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		return nil, err
	}
	if err = windows.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		windows.CloseHandle(inRead)
		windows.CloseHandle(inWrite)
		return nil, err
	}
	in, out := os.NewFile(uintptr(inWrite), "terminal-in"), os.NewFile(uintptr(outRead), "terminal-out")
	// 幅を広く取り、長い URL が折り返されないようにする
	err = windows.CreatePseudoConsole(windows.Coord{X: 2000, Y: 50}, inRead, outWrite, 0, &console)
	windows.CloseHandle(inRead)
	windows.CloseHandle(outWrite)
	if err != nil {
		in.Close()
		out.Close()
		return nil, err
	}
	t := &terminal{in: in, changed: make(chan struct{}, 1), done: make(chan struct{})}
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		defer out.Close()
		buffer := make([]byte, 4096)
		for {
			n, err := out.Read(buffer)
			if n > 0 {
				t.mu.Lock()
				t.raw = append(t.raw, buffer[:n]...)
				t.mu.Unlock()
				select {
				case t.changed <- struct{}{}:
				default:
				}
			}
			if err != nil {
				return
			}
		}
	}()
	process, err := createInConsole(console, exe, dir, env, args)
	if err != nil {
		windows.ClosePseudoConsole(console)
		in.Close()
		return nil, err
	}
	t.process = process
	go func() {
		_, _ = windows.WaitForSingleObject(process, windows.INFINITE)
		windows.ClosePseudoConsole(console) // 残りの出力がすべて流れてから、読み取りが終わる
		<-readDone
		t.mu.Lock()
		if err := windows.GetExitCodeProcess(process, &t.code); err != nil {
			t.code = 1
		}
		windows.CloseHandle(process)
		t.process = 0
		t.mu.Unlock()
		t.in.Close()
		close(t.done)
	}()
	return t, nil
}

func createInConsole(console windows.Handle, exe, dir string, env, args []string) (windows.Handle, error) {
	attributes, err := windows.NewProcThreadAttributeList(2)
	if err != nil {
		return 0, err
	}
	defer attributes.Delete()
	// 疑似コンソールは、ポインターではなくハンドルの値そのものを渡す決まり
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
		*(*unsafe.Pointer)(unsafe.Pointer(&console)), unsafe.Sizeof(console)); err != nil {
		return 0, err
	}
	policy := childProcessRestricted
	if err := attributes.Update(attributeChildProcessPolicy, unsafe.Pointer(&policy), unsafe.Sizeof(policy)); err != nil {
		return 0, err
	}
	exePtr, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return 0, err
	}
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{exe}, args...)))
	if err != nil {
		return 0, err
	}
	dirPtr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	block := utf16.Encode([]rune(strings.Join(env, "\x00") + "\x00\x00"))
	startup := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List()}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	// 標準入出力を空と明示する。省くと、親の入出力が引き継がれて端末につながらないことがある
	startup.Flags = windows.STARTF_USESTDHANDLES
	var info windows.ProcessInformation
	if err := windows.CreateProcess(exePtr, line, nil, nil, false,
		windows.CREATE_UNICODE_ENVIRONMENT|windows.EXTENDED_STARTUPINFO_PRESENT,
		&block[0], dirPtr, &startup.StartupInfo, &info); err != nil {
		return 0, err
	}
	windows.CloseHandle(info.Thread)
	return info.Process, nil
}

// send は1行を入力する。これより前の出力は、次の wait では見ない。
func (t *terminal) send(line string) error {
	if strings.ContainsFunc(line, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return message{"使えない文字が含まれています。", "The input contains characters that cannot be used."}
	}
	t.mu.Lock()
	t.mark = len(t.raw)
	t.mu.Unlock()
	if _, err := t.in.WriteString(line + "\r"); err != nil {
		select {
		case <-t.done: // もう終わっている。理由は wait が返す
			return nil
		default:
			return err
		}
	}
	return nil
}

// wait は、wants のどれかが出るまで待ち、その文と、最後の入力から後の出力を返す。
// プログラムが終わったときは空の文を返す。空白は端末の都合で変わるので、比べない。
func (t *terminal) wait(timeout time.Duration, wants ...string) (string, string, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		finished := false
		select {
		case <-t.done:
			finished = true
		default:
		}
		t.mu.Lock()
		text := plainText(t.raw[t.mark:])
		t.mu.Unlock()
		if finished {
			return "", text, nil
		}
		squeezed := squeeze(text)
		for _, want := range wants {
			if strings.Contains(squeezed, squeeze(want)) {
				return want, text, nil
			}
		}
		select {
		case <-t.changed:
		case <-t.done:
		case <-timer.C:
			return "", text, errTimeout
		}
	}
}

func (t *terminal) kill() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.process != 0 {
		_ = windows.TerminateProcess(t.process, 1)
	}
}

func squeeze(s string) string { return strings.Join(strings.Fields(s), "") }

var escapes = regexp.MustCompile(`\x1b\[([0-9;?<=>]*)[ -/]*([@-~])|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[^\[\]]`)

// plainText は、端末の制御記号を取り除く。カーソルの移動は、空白や改行に直す。
func plainText(raw []byte) string {
	return strings.ReplaceAll(escapes.ReplaceAllStringFunc(string(raw), func(s string) string {
		m := escapes.FindStringSubmatch(s)
		switch m[2] {
		case "C":
			n, err := strconv.Atoi(m[1])
			if err != nil || n < 1 {
				n = 1
			}
			return strings.Repeat(" ", min(n, 2000))
		case "H", "E":
			return "\n"
		}
		return ""
	}), "\r", "")
}
