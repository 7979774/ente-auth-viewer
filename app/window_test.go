package main

import (
	"testing"

	"golang.org/x/sys/windows"
)

var deepCallback = windows.NewCallback(func(window windows.HWND, _ uintptr) uintptr {
	deep(200)
	found = window
	return 0
})

//go:noinline
func deep(n int) byte {
	var fill [512]byte
	if n > 0 {
		fill[n] = deep(n - 1)
	}
	return fill[0]
}

// 調べている途中でスタックが移っても、見つけた結果が消えない。
func TestSearchSurvivesStackMove(t *testing.T) {
	for range 20 {
		got := make(chan windows.HWND)
		go func() { got <- search(deepCallback) }()
		if <-got == 0 {
			t.Fatal("見つけた結果が消えた")
		}
	}
}
