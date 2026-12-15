package ui

import (
	"slices"
	"testing"
	"unicode/utf16"
	"unsafe"
)

func TestWindowsClipboardTextPayload(t *testing.T) {
	for _, text := range []string{"Hello → Δ 日本語 🎉\nsecond line", "日", "\ufeffliteral prefix"} {
		t.Run(text, func(t *testing.T) {
			// Inspect the exact memory passed to SetClipboardData without
			// replacing the system clipboard during tests.
			handle := allocClipboardText(text)
			if handle == 0 {
				t.Fatal("could not allocate clipboard text")
			}
			defer globalFree.Call(handle)
			data, _, err := globalLock.Call(handle)
			if data == 0 {
				t.Fatalf("lock clipboard text: %v", err)
			}
			defer globalUnlock.Call(handle)

			want := append(utf16.Encode([]rune(text)), 0)
			size := uintptr(len(want)) * unsafe.Sizeof(want[0])
			if allocated, _, _ := kernel32.NewProc("GlobalSize").Call(handle); allocated < size {
				t.Fatalf("clipboard allocation has %d bytes, need %d", allocated, size)
			}
			got := make([]uint16, len(want))
			moveMemory.Call(uintptr(unsafe.Pointer(&got[0])), data, size)
			if !slices.Equal(got, want) {
				t.Errorf("clipboard UTF-16 = %x, want %x", got, want)
			}
		})
	}
}
