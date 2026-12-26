package backend

import (
	"sort"
	"strings"
	"time"
)

func parseAll(raw []byte) (entries []entry, skipped int) {
	for line := range strings.Lines(string(raw)) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		e, err := parseEntry(line)
		if err != nil {
			skipped++
		} else if !e.trashed {
			entries = append(entries, e)
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		x, y := entries[i], entries[j]
		if x.pinned != y.pinned {
			return x.pinned
		}
		if c := strings.Compare(strings.ToLower(x.issuer), strings.ToLower(y.issuer)); c != 0 {
			return c < 0
		}
		return strings.ToLower(x.account) < strings.ToLower(y.account)
	})
	return entries, skipped
}

type Item struct {
	ID         int      `json:"id"`
	Issuer     string   `json:"issuer"`
	Account    string   `json:"account"`
	Note       string   `json:"note"`
	Tags       []string `json:"tags"`
	Pinned     bool     `json:"pinned"`
	Icon       Icon     `json:"icon"`
	Code       string   `json:"code"`
	Next       string   `json:"next"`
	Period     int64    `json:"period"`
	ValidUntil int64    `json:"validUntil"`
	Error      string   `json:"error"`
}

type Listing struct {
	Session int    `json:"session"`
	Items   []Item `json:"items"`
	Skipped int    `json:"skipped"`
}

func (a *App) Codes() (Listing, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.open {
		return Listing{}, errLocked
	}
	now := a.now().Unix()
	out := Listing{Session: a.session, Items: make([]Item, 0, len(a.entries)), Skipped: a.skipped}
	for i, e := range a.entries {
		item := Item{ID: i, Issuer: e.issuer, Account: e.account, Note: e.note, Tags: e.tags, Pinned: e.pinned, Icon: e.icon, Period: e.period}
		code, until, err := e.at(now)
		if err != nil {
			item.Error = err.Error()
		} else {
			item.Code, item.ValidUntil = code, until
			item.Next, _, _ = e.at(until)
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

// Copy は、画面に出ているコードそのものを受け取ってコピーする。
// 番号で選ぶと、同期で並びが変わった直後に別のコードをコピーしうるため。
func (a *App) Copy(code string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.open {
		return errLocked
	}
	if code == "" || len(code) > 10 {
		return message{"コピーできませんでした。", "Could not copy."}
	}
	seq, err := a.copy(code)
	if err != nil {
		return message{"コピーできませんでした", "Could not copy"}.wrap(err)
	}
	a.copied, a.lastActivity = seq, a.now()
	a.copyID++
	if id, after := a.copyID, a.settings.ClipboardSeconds; after > 0 {
		time.AfterFunc(time.Duration(after)*time.Second, func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.copyID == id {
				a.clearCopied()
			}
		})
	}
	return nil
}

func (a *App) clearCopied() {
	if a.copied != 0 {
		_ = a.wipe(a.copied) // 失敗しても、できることはない
		a.copied = 0
	}
}
