package main

import (
	"path/filepath"
	"testing"

	"enteauthviewer/backend"
)

// 起動しきる前は、トレイにしまうと戻せないので普通に閉じる。
func TestCloseBeforeTrayIsReady(t *testing.T) {
	root := t.TempDir()
	host, err := backend.New(root, filepath.Join(root, "ente.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if !host.ClosesToTray() {
		t.Fatal("トレイにしまう設定になっていない")
	}
	if newTray(host).beforeClose(t.Context()) {
		t.Fatal("アイコンがないのにしまった")
	}
}
