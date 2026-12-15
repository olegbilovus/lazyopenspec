package ui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func BenchmarkIdlePolling(b *testing.B) {
	root := os.Getenv("LAZYOPENSPEC_BENCH_FIXTURE")
	if root == "" {
		root = filepath.Join("..", "..", "testdata", "fixture")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		b.Fatal(err)
	}
	snapshot, err := spec.Load(root)
	if err != nil || !snapshot.Exists {
		b.Fatalf("load benchmark fixture %q: %v", root, err)
	}
	m := New(Options{Root: root})
	model, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	model, _ = model.Update(loadedMsg{sessionID: m.id, snap: snapshot})
	b.Run("scan", func(b *testing.B) {
		for b.Loop() {
			next, err := spec.Refresh(root, snapshot)
			if err != nil || next != snapshot {
				b.Fatalf("benchmark fixture changed: %v", err)
			}
		}
	})
	b.Run("redraw", func(b *testing.B) {
		for b.Loop() {
			_ = model.View()
		}
	})
}
