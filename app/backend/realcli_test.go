package backend

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/nacl/box"
	"golang.org/x/crypto/nacl/secretbox"
)

// TestRealCLIPasskey は、本物の ente.exe を、このPC内の偽の Ente サーバーにつないで試す。外部には接続しない。
// 例: REAL_CLI='D:\...\ente.exe' go test -run RealCLI -v .
func TestRealCLIPasskey(t *testing.T) {
	exe := os.Getenv("REAL_CLI")
	if exe == "" {
		t.Skip("REAL_CLI がない")
	}
	const email, password = "taro@example.org", "correct パス!"
	b64 := base64.StdEncoding.EncodeToString
	random := func(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
	seal := func(data, key []byte) (string, string) {
		nonce := [24]byte(random(24))
		k := [32]byte(key)
		return b64(secretbox.Seal(nil, data, &nonce, &k)), b64(nonce[:])
	}
	salt, master, recovery := random(16), random(32), random(32)
	public, secret, err := box.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	kek := argon2.IDKey([]byte(password), salt, 2, 64*1024, 1, 32)
	attributes := map[string]any{"kekSalt": b64(salt), "memLimit": 64 << 20, "opsLimit": 2, "publicKey": b64(public[:])}
	put := func(name, nonceName string, data, key []byte) {
		attributes[name], attributes[nonceName] = seal(data, key)
	}
	put("encryptedKey", "keyDecryptionNonce", master, kek)
	put("encryptedSecretKey", "secretKeyDecryptionNonce", secret[:], master)
	put("masterKeyEncryptedWithRecoveryKey", "masterKeyDecryptionNonce", master, recovery)
	put("recoveryKeyEncryptedWithMasterKey", "recoveryKeyDecryptionNonce", recovery, master)
	token, err := box.SealAnonymous(nil, append([]byte("auth-token"), random(32)...), public, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	var verified atomic.Bool
	var mails atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := func(status int, body any) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(body)
		}
		t.Log(r.Method, r.URL.Path)
		switch r.URL.Path {
		case "/ping":
			reply(200, map[string]any{"message": "pong", "id": "test"})
		case "/users/srp/attributes":
			reply(200, map[string]any{"attributes": map[string]any{"srpUserID": "7f0c4a53-6c0a-4b0e-9d4e-2f6a3a1f0b11", "srpSalt": b64(salt),
				"memLimit": 64 << 20, "opsLimit": 2, "kekSalt": b64(salt), "isEmailMFAEnabled": true}})
		case "/users/ott":
			mails.Add(1)
			reply(200, map[string]any{})
		case "/users/verify-email":
			var in struct{ Ott string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in.Ott != "123456" {
				reply(401, map[string]any{})
				return
			}
			reply(200, map[string]any{"id": 77, "passkeySessionID": "session-1", "accountsUrl": "https://accounts.ente.com"})
		case "/users/two-factor/passkeys/get-token":
			if !verified.Load() {
				reply(400, map[string]any{})
				return
			}
			reply(200, map[string]any{"id": 77, "keyAttributes": attributes, "encryptedToken": b64(token)})
		case "/users/details/v2":
			reply(200, map[string]any{"email": email})
		default:
			reply(404, map[string]any{})
		}
	}))
	defer server.Close()

	root := t.TempDir()
	h, opened := passkeyHarness(t, root)
	h.cli.exe, h.cli.loginArgs = exe, []string{"--host", server.URL}
	h.step(email, password, "", stepEmailOTP)
	h.step(email, password, "123456", stepNewOTP)
	h.fails(email, password, "999999", "確認コードが違います", true)
	h.step(email, password, "123456", stepPasskey)
	h.ok(h.OpenPasskeyPage())
	if len(*opened) != 1 || !strings.HasPrefix((*opened)[0], "https://accounts.ente.com/passkeys/verify?clientPackage=io.ente.auth&passkeySessionID=session-1&") {
		t.Fatal(*opened)
	}
	h.check(stepPasskey)
	h.check(stepPasskey)
	verified.Store(true)
	h.check(stepDone)
	h.state(stateOpen)
	if mails.Load() != 2 || !exists(filepath.Join(h.cli.home, "vault.json")) {
		t.Fatal("メールの回数か、保管庫がおかしい")
	}
	if got := h.cli.email(h.key); got != email {
		t.Fatalf("%q", got)
	}
}
