package backend

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
)

// サービスのアイコン。scripts/make-service-icons.py が公式 Ente Auth のソースから作る。
// 使っているサービス名を外に知らせないよう、すべて exe に入れておき、通信では取らない。
//
//go:embed icons.zip
var iconsZip []byte

type Icon struct {
	File  string `json:"file"`
	Color string `json:"color"` // 単色の絵を塗る色。空なら絵の色のまま
}

var loadIcons = sync.OnceValues(func() (*zip.Reader, map[string]Icon) {
	archive, err := zip.NewReader(bytes.NewReader(iconsZip), int64(len(iconsZip)))
	if err != nil {
		panic(err) // exe に入れたものなので、壊れていれば作り間違い
	}
	raw, err := readIcon(archive, "index.json")
	if err != nil {
		panic(err)
	}
	var index map[string]Icon
	if err := json.Unmarshal(raw, &index); err != nil {
		panic(err)
	}
	return archive, index
})

func readIcon(archive *zip.Reader, name string) ([]byte, error) {
	f, err := archive.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// findIcon は、公式アプリと同じ決まりでアイコンを選ぶ。chosen は公式アプリで手動で選んだ絵の名前。
func findIcon(chosen, issuer string) Icon {
	_, index := loadIcons()
	for _, name := range []string{chosen, issuer} {
		name = strings.ToLower(strings.ReplaceAll(name, " ", ""))
		beforeParen, _, _ := strings.Cut(name, "(")
		beforeDot, _, _ := strings.Cut(name, ".")
		for _, key := range []string{name, beforeParen, beforeDot} {
			if found, ok := index[key]; ok && key != "" {
				return found
			}
		}
	}
	return Icon{}
}

func IconHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		archive, _ := loadIcons()
		name, ok := strings.CutPrefix(r.URL.Path, "/icons/")
		if !ok || !strings.HasSuffix(name, ".svg") {
			http.NotFound(w, r)
			return
		}
		raw, err := readIcon(archive, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(raw)
	})
}
