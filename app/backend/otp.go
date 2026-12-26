package backend

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type entry struct {
	issuer, account, note string
	tags                  []string
	pinned, trashed       bool
	icon                  Icon
	kind                  string // totp, steam, hotp
	secret                []byte
	hash                  func() hash.Hash
	digits                int
	period                int64
}

var errNotCode = message{"otpauth の形式ではありません", "not an otpauth entry"}

// 古い Ente Auth が発行元の末尾に付けてしまった period を取り除く。
var issuerPeriod = regexp.MustCompile(`^(.*\S)&?period=\d+$`)

// parseEntry は公式 CLI (rust/crates/auth/src/code.rs) と同じ解釈をする。
// ラベルに不正な % や # が入った古いデータもあるため net/url には任せない。
func parseEntry(line string) (entry, error) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), "otpauth://")
	if !ok {
		return entry{}, errNotCode
	}
	rest, rawQuery, _ := strings.Cut(rest, "?")
	kind, rawLabel, _ := strings.Cut(rest, "/")
	label := unescape(rawLabel)
	query := map[string]string{}
	for _, pair := range strings.Split(rawQuery, "&") {
		name, value, _ := strings.Cut(pair, "=")
		query[unescape(strings.ReplaceAll(name, "+", " "))] = unescape(strings.ReplaceAll(value, "+", " "))
	}

	e := entry{kind: strings.ToLower(kind), hash: sha1.New, digits: 6, period: 30}
	issuer, hasIssuer := query["issuer"]
	before, after, hasColon := strings.Cut(label, ":")
	if !hasIssuer {
		issuer = before
	} else if m := issuerPeriod.FindStringSubmatch(issuer); m != nil {
		issuer = strings.TrimSuffix(m[1], "&")
	}
	e.issuer = issuer
	if account, ok := strings.CutPrefix(label, issuer+":"); ok {
		e.account = account
	} else if hasColon {
		e.account = after
	} else {
		e.account = label
	}

	chosen := ""
	if raw := query["codeDisplay"]; raw != "" {
		var display struct {
			Pinned  bool     `json:"pinned"`
			Trashed bool     `json:"trashed"`
			Note    string   `json:"note"`
			Tags    []string `json:"tags"`
			IconID  string   `json:"iconID"`
		}
		// 末尾に余分な文字が付くことがあるので、最初の値だけを読む。
		if err := json.NewDecoder(strings.NewReader(raw)).Decode(&display); err != nil {
			return entry{}, message{"表示情報を読めません", "unreadable display data"}.wrap(err)
		}
		e.pinned, e.trashed, e.note, e.tags = display.Pinned, display.Trashed, display.Note, display.Tags
		chosen = display.IconID
	}
	e.icon = findIcon(chosen, issuer)

	switch e.kind {
	case "totp":
		if strings.EqualFold(issuer, "steam") {
			e.kind = "steam"
		}
	case "steam", "hotp":
	default:
		return entry{}, errNotCode
	}
	switch strings.TrimPrefix(strings.ToLower(query["algorithm"]), "algorithm.") {
	case "sha256":
		e.hash = sha256.New
	case "sha512":
		e.hash = sha512.New
	}
	if n, err := strconv.Atoi(query["digits"]); err == nil {
		e.digits = n
	}
	if n, err := strconv.ParseInt(query["period"], 10, 64); err == nil {
		e.period = n
	}
	if e.kind == "steam" {
		e.hash, e.digits, e.period = sha1.New, 5, 30
	}
	if e.digits < 1 || e.digits > 10 || e.period < 1 {
		return entry{}, message{"桁数または更新間隔が不正です", "invalid digits or period"}
	}

	decoded := decodeBase32(query["secret"])
	if len(decoded) == 0 {
		return entry{}, message{"秘密の鍵を読めません", "unreadable secret"}
	}
	e.secret = decoded
	return e, nil
}

// decodeBase32 は半端な長さの鍵も受け付ける (標準ライブラリはエラーにする)。
func decodeBase32(s string) []byte {
	var out []byte
	var buffer uint32
	bits := 0
	for _, c := range strings.ToUpper(s) {
		var v int
		switch {
		case c >= 'A' && c <= 'Z':
			v = int(c - 'A')
		case c >= '2' && c <= '7':
			v = int(c-'2') + 26
		case c == ' ' || c == '-' || c == '=':
			continue
		default:
			return nil
		}
		buffer = buffer<<5 | uint32(v)
		if bits += 5; bits >= 8 {
			bits -= 8
			out = append(out, byte(buffer>>bits))
		}
	}
	return out
}

// unescape は不正な % をそのまま残す。
func unescape(s string) string {
	if out, err := url.PathUnescape(s); err == nil {
		return out
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				b.WriteByte(byte(n))
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

const steamAlphabet = "23456789BCDFGHJKMNPQRTVWXY"

// at は時刻 unix (秒) のコードと、その有効期限を返す。
func (e entry) at(unix int64) (code string, validUntil int64, err error) {
	if e.kind == "hotp" {
		return "", 0, message{"回数式のコードには対応していません", "Counter-based codes are not supported"}
	}
	step := unix / e.period
	mac := hmac.New(e.hash, e.secret)
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0xf
	value := uint64(binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff)
	validUntil = (step + 1) * e.period

	if e.kind == "steam" {
		out := make([]byte, 5)
		for i := range out {
			out[i] = steamAlphabet[value%uint64(len(steamAlphabet))]
			value /= uint64(len(steamAlphabet))
		}
		return string(out), validUntil, nil
	}
	mod := uint64(1)
	for range e.digits {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", e.digits, value%mod), validUntil, nil
}
