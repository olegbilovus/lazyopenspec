package spec

import (
	"encoding/binary"
	"io/fs"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

type windowsInventoryEntry struct {
	name string
	stamp
}

func (w inventoryWalk) directoryEntries(path []byte, root bool) error {
	var small [8]windowsInventoryEntry
	entries, ok := readWindowsInventory(path, small[:0])
	if !ok {
		return w.portableDirectoryEntries(path, root)
	}
	prefix := childPrefix(path)
	for _, entry := range entries {
		child := append(prefix, entry.name...)
		if entry.mode.IsDir() {
			_ = w.directory(child, false)
		} else {
			w.visit(child, entry.stamp)
		}
	}
	return nil
}

// Windows directory records are 8-byte aligned. 64 KiB also works on older
// Windows versions that limit directory queries to that buffer size.
const directoryBufferSize = 64 * 1024

var directoryBuffers = sync.Pool{
	New: func() any { return new([directoryBufferSize]byte) },
}

// Query directory metadata in batches. The fingerprint only needs names,
// sizes, types, and modification times, so skip the file ID lookup.
func readWindowsInventory(path []byte, entries []windowsInventoryEntry) ([]windowsInventoryEntry, bool) {
	if len(path) < 3 || len(path) >= windows.MAX_PATH || path[1] != ':' || path[2] != '\\' {
		return nil, false
	}
	name, err := windows.UTF16PtrFromString(string(path))
	if err != nil {
		return nil, false
	}
	handle, err := windows.CreateFile(name, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, false
	}
	defer windows.CloseHandle(handle)
	data := directoryBuffers.Get().(*[directoryBufferSize]byte)
	defer directoryBuffers.Put(data)
	for {
		err := windows.GetFileInformationByHandleEx(handle, windows.FileFullDirectoryInfo, &data[0], directoryBufferSize)
		if err != nil {
			return entries, err == windows.ERROR_NO_MORE_FILES
		}
		var ok bool
		entries, ok = appendWindowsDirectoryEntries(entries, data[:])
		if !ok {
			return nil, false
		}
	}
}

func appendWindowsDirectoryEntries(entries []windowsInventoryEntry, data []byte) ([]windowsInventoryEntry, bool) {
	// Field offsets in FILE_FULL_DIR_INFO. The name is a counted UTF-16 string.
	const lastWriteTime, endOfFile, attributes, nameLength, fileName = 24, 40, 56, 60, 68
	le := binary.LittleEndian
	var name [windows.MAX_PATH]uint16
	for len(data) >= fileName {
		next, size := le.Uint32(data), le.Uint32(data[nameLength:])
		attr := le.Uint32(data[attributes:])
		// Reparse point type semantics are delegated to Go's directory walk.
		if attr&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || size == 0 || size%2 != 0 ||
			size > uint32(len(name)*2) || size > uint32(len(data)-fileName) {
			return nil, false
		}
		units := name[:size/2]
		for i := range units {
			units[i] = le.Uint16(data[fileName+i*2:])
		}
		if name := windows.UTF16ToString(units); name != "." && name != ".." {
			entry := windowsFileStamp(attr, le.Uint64(data[lastWriteTime:]), int64(le.Uint64(data[endOfFile:])))
			entries = append(entries, windowsInventoryEntry{name, entry})
		}
		if next == 0 {
			return entries, true
		}
		if next < fileName+size || next >= uint32(len(data)) || next%8 != 0 {
			return nil, false
		}
		data = data[next:]
	}
	return nil, false
}

func windowsFileStamp(attributes uint32, ticks uint64, size int64) stamp {
	if attributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return stamp{mode: fs.ModeDir}
	}
	mod := windows.Filetime{LowDateTime: uint32(ticks), HighDateTime: uint32(ticks >> 32)}
	return stamp{mod: time.Unix(0, mod.Nanoseconds()), size: size}
}
