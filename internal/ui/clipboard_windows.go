package ui

import (
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
	hwndMessage   = ^uintptr(2) // HWND(-3)
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	createWindowEx   = user32.NewProc("CreateWindowExW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")

	kernel32     = windows.NewLazySystemDLL("kernel32.dll")
	globalAlloc  = kernel32.NewProc("GlobalAlloc")
	globalFree   = kernel32.NewProc("GlobalFree")
	globalLock   = kernel32.NewProc("GlobalLock")
	globalUnlock = kernel32.NewProc("GlobalUnlock")
	moveMemory   = kernel32.NewProc("RtlMoveMemory")
)

func writeNativeClipboard(text string) {
	handle := allocClipboardText(text)
	// A successful SetClipboardData transfers ownership of the handle to Windows.
	if handle != 0 && !publishClipboardText(handle) {
		globalFree.Call(handle)
	}
}

func allocClipboardText(text string) uintptr {
	// CF_UNICODETEXT takes a NUL-terminated UTF-16 string with no encoding marker.
	units, err := windows.UTF16FromString(text)
	if err != nil {
		return 0
	}
	size := uintptr(len(units)) * unsafe.Sizeof(units[0])
	handle, _, _ := globalAlloc.Call(gmemMoveable, size)
	if handle == 0 {
		return 0
	}
	data, _, _ := globalLock.Call(handle)
	if data == 0 {
		globalFree.Call(handle)
		return 0
	}
	moveMemory.Call(data, uintptr(unsafe.Pointer(&units[0])), size)
	globalUnlock.Call(handle)

	return handle
}

func publishClipboardText(handle uintptr) bool {
	// The owner window and clipboard must be opened and closed on the same thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class := windows.StringToUTF16Ptr("STATIC")
	owner, _, _ := createWindowEx.Call(0, uintptr(unsafe.Pointer(class)), 0, 0,
		0, 0, 0, 0, hwndMessage, 0, 0, 0)
	if owner == 0 {
		return false
	}
	defer destroyWindow.Call(owner)

	deadline := time.Now().Add(clipboardTimeout)
	for {
		if opened, _, _ := openClipboard.Call(owner); opened != 0 {
			break
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	defer closeClipboard.Call()
	if emptied, _, _ := emptyClipboard.Call(); emptied == 0 {
		return false
	}
	written, _, _ := setClipboardData.Call(cfUnicodeText, handle)
	return written != 0
}
