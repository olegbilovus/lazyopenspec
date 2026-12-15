package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowsInventoryMatchesStat(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "résumé-📄.md")
	child := filepath.Join(dir, "empty")
	writeFile(t, file, "content")
	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}
	mod := time.Date(2024, 2, 1, 0, 0, 0, 123456700, time.UTC)
	if err := os.Chtimes(file, mod, mod); err != nil {
		t.Fatal(err)
	}
	entries, ok := readWindowsInventory([]byte(dir), nil)
	if !ok || len(entries) != 2 {
		t.Fatalf("Windows enumeration returned %d entries, ok = %v", len(entries), ok)
	}
	fp := Scan(dir)
	if len(fp) != 3 || !fp[child].mode.IsDir() {
		t.Fatalf("scan missed the empty directory: %v", fp)
	}
	info, err := os.Lstat(file)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fp[file], fileStamp(info); !got.matches(want) {
		t.Fatalf("file stamp = %+v, want %+v", got, want)
	}
}

func TestWindowsInventoryFallsBackForLongDirectories(t *testing.T) {
	dir := filepath.Join(t.TempDir(), strings.Repeat("a", 160), strings.Repeat("b", 160))
	file := filepath.Join(dir, "proposal.md")
	writeFile(t, file, "content")
	if _, ok := readWindowsInventory([]byte(dir), nil); ok {
		t.Fatal("expected long directory to use the portable scan")
	}
	if fp := Scan(dir); fp[file].size != int64(len("content")) {
		t.Fatalf("scan missed the file in a long directory: %v", fp)
	}
}

func TestWindowsInventoryReadsMultipleBatches(t *testing.T) {
	dir := t.TempDir()
	const count = 400
	for i := range count {
		file := filepath.Join(dir, fmt.Sprintf("%s-%03d.md", strings.Repeat("x", 64), i))
		writeFile(t, file, "content")
	}
	entries, ok := readWindowsInventory([]byte(dir), nil)
	if !ok || len(entries) != count {
		t.Fatalf("read %d of %d files, ok = %v", len(entries), count, ok)
	}
	names := make(map[string]bool, count)
	for _, entry := range entries {
		if names[entry.name] || entry.size != int64(len("content")) {
			t.Fatalf("unexpected entry: %+v", entry)
		}
		names[entry.name] = true
	}
}
