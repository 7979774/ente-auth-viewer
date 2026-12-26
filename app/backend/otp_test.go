package backend

import (
	"encoding/base32"
	"testing"
)

// RFC 6238 付録 B のテスト値
func TestRFC6238(t *testing.T) {
	seeds := map[string]string{
		"SHA1":   "12345678901234567890",
		"SHA256": "12345678901234567890123456789012",
		"SHA512": "1234567890123456789012345678901234567890123456789012345678901234",
	}
	for _, c := range []struct {
		time int64
		alg  string
		want string
	}{
		{59, "SHA1", "94287082"}, {59, "SHA256", "46119246"}, {59, "SHA512", "90693936"},
		{1111111109, "SHA1", "07081804"}, {1111111109, "SHA256", "68084774"}, {1111111109, "SHA512", "25091201"},
		{20000000000, "SHA1", "65353130"}, {20000000000, "SHA256", "77737706"}, {20000000000, "SHA512", "47863826"},
	} {
		secret := base32.StdEncoding.EncodeToString([]byte(seeds[c.alg]))
		for _, prefix := range []string{"", "Algorithm."} {
			e, err := parseEntry("otpauth://totp/a?digits=8&algorithm=" + prefix + c.alg + "&secret=" + secret)
			if err != nil {
				t.Fatal(err)
			}
			if got, _, _ := e.at(c.time); got != c.want {
				t.Errorf("%v: %s", c, got)
			}
		}
	}
}

// 公式 CLI のテスト (crates/auth/src/code.rs) と同じ値
func TestSameAsOfficialCLI(t *testing.T) {
	const secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	for _, c := range []struct {
		uri, issuer, account, code string
		time, until                int64
		trashed                    bool
	}{
		{"otpauth://totp/Work:alice%2B%252C#tag?secret=" + secret + "&digits=8&period=60&algorithm=Algorithm.SHA1", "Work", "alice+%2C#tag", "07081804", 2222222219, 2222222220, false},
		{"otpauth://totp/Work:a?secret=" + secret + `&codeDisplay={"trashed":true}#suffix`, "Work", "a", "287082", 59, 60, true},
		{"otpauth://steam/alice?secret=" + secret, "alice", "alice", "PV9M4", 59, 60, false},
		{"otpauth://totp/alice?issuer=sTeAm&secret=" + secret, "sTeAm", "alice", "PV9M4", 59, 60, false},
		{"otpauth://totp/alice?issuer=Steamperiod=30&secret=" + secret, "Steam", "alice", "PV9M4", 59, 60, false},
		{"otpauth://totp/alice?issuer=Steam%26period=30&secret=" + secret, "Steam", "alice", "PV9M4", 59, 60, false},
		{"otpauth://totp/alice?issuer=Steam%20period=30&secret=" + secret, "Steam period=30", "alice", "287082", 59, 60, false},
		// v0.4.8 以降: 読めない値は標準の値として扱う
		{"otpauth://totp/a:b?algorithm=md5&digits=x&period=oops&secret=" + secret, "a", "b", "287082", 59, 60, false},
	} {
		e, err := parseEntry(c.uri)
		if err != nil {
			t.Fatal(c.uri, err)
		}
		code, until, err := e.at(c.time)
		if err != nil || code != c.code || until != c.until || e.issuer != c.issuer || e.account != c.account || e.trashed != c.trashed {
			t.Errorf("%s: %q %q %s %d %v %v", c.uri, e.issuer, e.account, code, until, e.trashed, err)
		}
	}
	for _, bad := range []string{"", "https://x", "otpauth://totp/a", "otpauth://totp/a?secret=1", "otpauth://totp/a?secret=MY&period=0", "otpauth://totp/a?secret=MY&digits=11", "otpauth://motp/a?secret=MY"} {
		if _, err := parseEntry(bad); err == nil {
			t.Error(bad)
		}
	}
	hotp, err := parseEntry("otpauth://hotp/a?secret=MY&counter=1")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := hotp.at(59); err == nil {
		t.Error("HOTP")
	}
}
