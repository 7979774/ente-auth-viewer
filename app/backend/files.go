package backend

import (
	"encoding/json"
	"errors"
	"os"
)

// writeJSON は一度に置き換える。書き込み中に USB を抜かれても、壊れたファイルを残さない。
func writeJSON(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return message{"保存できませんでした", "Could not save"}.wrap(err)
	}
	_, err = f.Write(raw)
	err = errors.Join(err, f.Sync(), f.Close())
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		return message{"保存できませんでした", "Could not save"}.wrap(err)
	}
	return nil
}

// readJSON は、読めたかを返す。ファイルがないか壊れていれば false。
func readJSON(path string, value any) bool {
	raw, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(raw, value) == nil
}

// removeFile は、もともとなければ何もしない。
func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}
