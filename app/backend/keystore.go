package backend

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"runtime/debug"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/nacl/secretbox"
)

var (
	errWrongPassword = message{"パスワードが違います。最近変更した場合は、変更前のパスワードを入力してください。", "The password is incorrect. If you changed it recently, enter the previous one."}
	errKeyFile       = message{"保存データ (userdata\\key.json) を読み取れません。", "Could not read the saved data (userdata\\key.json)."}
)

type kdf struct {
	MemoryKiB uint32 `json:"memoryKiB"`
	Passes    uint32 `json:"passes"`
	Threads   uint8  `json:"threads"`
}

// このファイルが盗まれると Ente のパスワード自体を推測されうるので、
// Ente がアカウントに使う上限 (1GiB・4回) と同じ重さにする。
var defaultKDF = kdf{MemoryKiB: 1024 * 1024, Passes: 4, Threads: 4}

type keyFile struct {
	Version int    `json:"version"`
	KDF     kdf    `json:"kdf"`
	Salt    []byte `json:"salt"`
	Box     []byte `json:"box"`
}

func (k kdf) derive(password string, salt []byte) *[32]byte {
	out := (*[32]byte)(argon2.IDKey([]byte(password), salt, k.Passes, k.MemoryKiB, k.Threads, 32))
	debug.FreeOSMemory() // 1GiB をすぐ OS に返す
	return out
}

func seal(plain []byte, key *[32]byte) []byte {
	var nonce [24]byte
	rand.Read(nonce[:])
	return secretbox.Seal(nonce[:], plain, &nonce, key)
}

func unseal(box []byte, key *[32]byte) ([]byte, bool) {
	if len(box) < 24 {
		return nil, false
	}
	return secretbox.Open(nil, box[24:], (*[24]byte)(box[:24]), key)
}

func saveKey(path, password string, key *[32]byte, params kdf) error {
	salt := make([]byte, 16)
	rand.Read(salt)
	file := keyFile{Version: 1, KDF: params, Salt: salt}
	file.Box = seal(key[:], params.derive(password, salt))
	return writeJSON(path, file)
}

// openKey は何が起きてもファイルを変更しない。
func openKey(path, password string) (*[32]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file keyFile
	if json.Unmarshal(raw, &file) != nil || file.Version != 1 || len(file.Salt) < 16 ||
		file.KDF.MemoryKiB == 0 || file.KDF.MemoryKiB > 2*1024*1024 ||
		file.KDF.Passes == 0 || file.KDF.Passes > 64 || file.KDF.Threads == 0 {
		return nil, errKeyFile
	}
	plain, ok := unseal(file.Box, file.KDF.derive(password, file.Salt))
	if !ok {
		return nil, errWrongPassword
	}
	if len(plain) != 32 {
		return nil, errKeyFile
	}
	return (*[32]byte)(plain), nil
}
