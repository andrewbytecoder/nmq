package files

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestUnzipWithProgressReportsBytes(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "package.zip")
	writeProgressTestZip(t, archive, map[string][]byte{
		"MCS/servPkg/a.zip": bytes.Repeat([]byte("a"), 128*1024),
		"MCS/servPkg/b.zip": bytes.Repeat([]byte("b"), 64*1024),
	})

	type update struct{ completed, total uint64 }
	updates := make([]update, 0)
	topDir, err := UnzipWithProgress(archive, t.TempDir(), func(completed, total uint64) {
		updates = append(updates, update{completed: completed, total: total})
	})
	if err != nil {
		t.Fatal(err)
	}
	if topDir != "MCS" {
		t.Fatalf("topDir = %q, want MCS", topDir)
	}
	if len(updates) < 3 {
		t.Fatalf("progress updates = %d, want intermediate updates", len(updates))
	}
	if updates[0].completed != 0 || updates[0].total == 0 {
		t.Fatalf("first update = %#v", updates[0])
	}
	for index := 1; index < len(updates); index++ {
		if updates[index].completed < updates[index-1].completed {
			t.Fatalf("progress moved backwards at %d: %#v", index, updates)
		}
		if updates[index].total != updates[0].total {
			t.Fatalf("total changed at %d: %#v", index, updates)
		}
	}
	last := updates[len(updates)-1]
	if last.completed != last.total {
		t.Fatalf("last update = %#v, want completion", last)
	}
}

func writeProgressTestZip(t *testing.T, path string, entries map[string][]byte) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for name, content := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
