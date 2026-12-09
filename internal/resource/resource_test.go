package resource_test

import (
	"os"
	"path/filepath"
	"testing"

	"nailong-installer/assets"
	"nailong-installer/internal/cursor"
	"nailong-installer/internal/resource"
)

func TestManagerValidateAndExtract(t *testing.T) {
	mgr, err := resource.NewManager(assets.CursorFS, "cursors", cursor.SlotFileNames())
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	if err := mgr.ValidateEmbedded(); err != nil {
		t.Fatalf("ValidateEmbedded failed: %v", err)
	}
	if mgr.ExpectedCount() != 17 {
		t.Fatalf("expected 17 cursor files, got %d", mgr.ExpectedCount())
	}

	targetDir := filepath.Join(t.TempDir(), "用户测试", "Cursors")

	res, err := mgr.Extract(targetDir, false)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}
	if len(res.ExtractedFiles) != 17 {
		t.Fatalf("expected 17 extracted files, got %d", len(res.ExtractedFiles))
	}
	if len(res.ConflictFiles) != 0 {
		t.Fatalf("expected 0 conflicts, got %v", res.ConflictFiles)
	}

	// Second extract should skip all 17 identical files.
	res2, err := mgr.Extract(targetDir, false)
	if err != nil {
		t.Fatalf("second Extract failed: %v", err)
	}
	if len(res2.ExtractedFiles) != 0 || len(res2.SkippedFiles) != 17 {
		t.Fatalf("expected 0 extracted and 17 skipped, got extracted=%d skipped=%d",
			len(res2.ExtractedFiles), len(res2.SkippedFiles))
	}
}

func TestManagerPreservesUserModifiedFileAndCustomFiles(t *testing.T) {
	mgr, err := resource.NewManager(assets.CursorFS, "cursors", cursor.SlotFileNames())
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	targetDir := t.TempDir()
	if _, err := mgr.Extract(targetDir, false); err != nil {
		t.Fatalf("initial Extract failed: %v", err)
	}

	// Modify Arrow.cur to simulate user customization.
	arrowPath := filepath.Join(targetDir, "Arrow.cur")
	customBytes := []byte("user-custom-arrow-data")
	if err := os.WriteFile(arrowPath, customBytes, 0o644); err != nil {
		t.Fatalf("write custom Arrow.cur: %v", err)
	}

	// Also create a user custom non-managed file.
	customNote := filepath.Join(targetDir, "my-notes.txt")
	if err := os.WriteFile(customNote, []byte("keep me"), 0o644); err != nil {
		t.Fatalf("write custom note: %v", err)
	}

	// Extract without overwrite must NOT overwrite Arrow.cur.
	res, err := mgr.Extract(targetDir, false)
	if err != nil {
		t.Fatalf("Extract with conflict failed: %v", err)
	}
	if len(res.ConflictFiles) != 1 || res.ConflictFiles[0] != "Arrow.cur" {
		t.Fatalf("expected conflict on Arrow.cur, got %v", res.ConflictFiles)
	}
	got, err := os.ReadFile(arrowPath)
	if err != nil || string(got) != string(customBytes) {
		t.Fatalf("user-modified Arrow.cur was overwritten")
	}

	// Extract with overwrite=true restores original Arrow.cur.
	resOverwrite, err := mgr.Extract(targetDir, true)
	if err != nil {
		t.Fatalf("Extract with overwrite=true failed: %v", err)
	}
	if len(resOverwrite.ExtractedFiles) != 1 || resOverwrite.ExtractedFiles[0] != "Arrow.cur" {
		t.Fatalf("expected Arrow.cur to be overwritten, got %v", resOverwrite.ExtractedFiles)
	}

	// RemoveManagedFiles removes the 17 cursor files but preserves my-notes.txt.
	cleanup, err := mgr.RemoveManagedFiles(targetDir)
	if err != nil {
		t.Fatalf("RemoveManagedFiles failed: %v", err)
	}
	if len(cleanup.RemovedFiles) != 17 {
		t.Fatalf("expected 17 removed files, got %d", len(cleanup.RemovedFiles))
	}
	if len(cleanup.PreservedFiles) != 1 || cleanup.PreservedFiles[0] != "my-notes.txt" {
		t.Fatalf("expected my-notes.txt preserved, got %v", cleanup.PreservedFiles)
	}
	if _, err := os.Stat(customNote); err != nil {
		t.Fatalf("custom note should still exist: %v", err)
	}
}

func TestManagerRejectsPathTraversal(t *testing.T) {
	_, err := resource.NewManager(assets.CursorFS, "cursors", []string{"../Arrow.cur"})
	if err == nil {
		t.Fatalf("expected path traversal filename to be rejected")
	}
}
