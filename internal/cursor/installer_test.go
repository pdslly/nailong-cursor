package cursor_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nailong-installer/assets"
	"nailong-installer/internal/cursor"
	"nailong-installer/internal/resource"
)

type mockRegistry struct {
	current *cursor.CursorConfig
	schemes map[string]string
}

func newMockRegistry() *mockRegistry {
	return &mockRegistry{
		current: &cursor.CursorConfig{
			DefaultScheme:  "Windows 默认",
			SchemeSource:   1,
			HasSource:      true,
			CursorBaseSize: 32,
			HasCursorSize:  true,
			Slots: map[string]string{
				"Arrow": `%SystemRoot%\cursors\aero_arrow.cur`,
			},
		},
		schemes: map[string]string{
			"Windows 默认": "existing-scheme-value",
		},
	}
}

func (m *mockRegistry) ReadCurrentConfig() (*cursor.CursorConfig, error) {
	slots := make(map[string]string, len(m.current.Slots))
	for k, v := range m.current.Slots {
		slots[k] = v
	}
	return &cursor.CursorConfig{
		DefaultScheme:  m.current.DefaultScheme,
		SchemeSource:   m.current.SchemeSource,
		HasSource:      m.current.HasSource,
		CursorBaseSize: m.current.CursorBaseSize,
		HasCursorSize:  m.current.HasCursorSize,
		Slots:          slots,
		SchemeValue:    m.schemes[m.current.DefaultScheme],
	}, nil
}

func (m *mockRegistry) IsSchemeRegistered(schemeName string) (bool, error) {
	val, ok := m.schemes[schemeName]
	return ok && val != "", nil
}

func (m *mockRegistry) RegisterAndApplyScheme(schemeName, cursorDir string, previous *cursor.CursorConfig) error {
	absDir, _ := filepath.Abs(cursorDir)
	paths := make([]string, 0, len(cursor.StandardSlots))
	slots := make(map[string]string, len(cursor.StandardSlots))
	for _, s := range cursor.StandardSlots {
		p := filepath.Join(absDir, s.FileName)
		paths = append(paths, p)
		slots[s.Key] = p
	}
	m.schemes[schemeName] = strings.Join(paths, ",")
	m.current = &cursor.CursorConfig{
		DefaultScheme:  schemeName,
		SchemeSource:   2,
		HasSource:      true,
		CursorBaseSize: m.current.CursorBaseSize,
		HasCursorSize:  m.current.HasCursorSize,
		Slots:          slots,
	}
	return nil
}

func (m *mockRegistry) WriteCursorSize(size uint32) error {
	m.current.CursorBaseSize = size
	m.current.HasCursorSize = true
	return nil
}

func (m *mockRegistry) RestoreConfig(cfg *cursor.CursorConfig) error {
	slots := make(map[string]string, len(cfg.Slots))
	for k, v := range cfg.Slots {
		slots[k] = v
	}
	m.current = &cursor.CursorConfig{
		DefaultScheme:  cfg.DefaultScheme,
		SchemeSource:   cfg.SchemeSource,
		HasSource:      cfg.HasSource,
		CursorBaseSize: cfg.CursorBaseSize,
		HasCursorSize:  cfg.HasCursorSize,
		Slots:          slots,
	}
	return nil
}

func (m *mockRegistry) DeleteScheme(schemeName string) (bool, error) {
	if _, ok := m.schemes[schemeName]; !ok {
		return false, nil
	}
	delete(m.schemes, schemeName)
	return true, nil
}

func (m *mockRegistry) VerifySchemeApplied(schemeName, cursorDir string) (int, bool, error) {
	absDir, _ := filepath.Abs(cursorDir)
	verified := 0
	for _, s := range cursor.StandardSlots {
		expected := filepath.Join(absDir, s.FileName)
		if strings.EqualFold(m.current.Slots[s.Key], expected) {
			verified++
		}
	}
	_, reg := m.schemes[schemeName]
	return verified, reg && m.current.DefaultScheme == schemeName && verified == len(cursor.StandardSlots), nil
}

type mockRefresher struct {
	err       error
	calls     int
	lastSize  uint32
	sizeCalls int
}

func (r *mockRefresher) RefreshCursors() error {
	r.calls++
	return r.err
}

func (r *mockRefresher) SetCursorSize(size uint32) error {
	r.sizeCalls++
	r.lastSize = size
	return r.err
}

func TestStandardSlotsMatchInstallInf(t *testing.T) {
	if len(cursor.StandardSlots) != 17 {
		t.Fatalf("expected 17 standard slots, got %d", len(cursor.StandardSlots))
	}
	if cursor.StandardSlots[0].Key != "Arrow" || cursor.StandardSlots[2].FileName != "AppStarting.ani" || cursor.StandardSlots[16].Key != "Person" {
		t.Fatalf("slot order mismatch: %+v", cursor.StandardSlots)
	}
}

func TestApplyRestoreAndUninstallLifecycle(t *testing.T) {
	baseDir := t.TempDir()
	targetDir := filepath.Join(baseDir, "Cursors")
	backupFile := filepath.Join(baseDir, "backup.json")

	resMgr, err := resource.NewManager(assets.CursorFS, "cursors", cursor.SlotFileNames())
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	reg := newMockRegistry()
	backup := cursor.NewBackupStore(backupFile)
	refresher := &mockRefresher{}

	var events []string
	svc := cursor.NewService(resMgr, reg, backup, refresher, targetDir, func(name string, _ any) {
		events = append(events, name)
	})

	// 1. Apply theme
	applyRes, err := svc.ApplyCursorTheme(false)
	if err != nil {
		t.Fatalf("ApplyCursorTheme failed: %v", err)
	}
	if !applyRes.Applied || applyRes.VerifiedSlots != 17 || !applyRes.BackupCreated || !applyRes.Refreshed {
		t.Fatalf("unexpected apply result: %+v", applyRes)
	}
	if refresher.calls != 1 {
		t.Fatalf("expected 1 refresh call, got %d", refresher.calls)
	}
	if !backup.Exists() {
		t.Fatalf("expected backup.json to exist")
	}

	// Verify events emitted
	if len(events) < 3 || events[0] != cursor.EventInstallStarted || events[len(events)-1] != cursor.EventInstallCompleted {
		t.Fatalf("unexpected events sequence: %v", events)
	}

	// 2. Restore default cursor (from backup)
	restoreRes, err := svc.RestoreDefaultCursor()
	if err != nil {
		t.Fatalf("RestoreDefaultCursor failed: %v", err)
	}
	if !restoreRes.Restored || !restoreRes.UsedBackup || restoreRes.SchemeName != "Windows 默认" {
		t.Fatalf("unexpected restore result: %+v", restoreRes)
	}

	// 3. Re-apply and then Uninstall while active
	if _, err := svc.ApplyCursorTheme(false); err != nil {
		t.Fatalf("re-apply failed: %v", err)
	}
	// Place a user custom file in targetDir to ensure Uninstall preserves it
	userFile := filepath.Join(targetDir, "user-keep.cur")
	if err := os.WriteFile(userFile, []byte("keep"), 0o644); err != nil {
		t.Fatalf("write user file: %v", err)
	}

	uninstRes, err := svc.UninstallCursorTheme()
	if err != nil {
		t.Fatalf("UninstallCursorTheme failed: %v", err)
	}
	if !uninstRes.Uninstalled || !uninstRes.RestoredFirst || !uninstRes.SchemeRemoved {
		t.Fatalf("unexpected uninstall result: %+v", uninstRes)
	}
	if _, ok := reg.schemes["Windows 默认"]; !ok {
		t.Fatalf("existing Windows 默认 scheme should be preserved")
	}
	if _, err := os.Stat(userFile); err != nil {
		t.Fatalf("user custom file should be preserved: %v", err)
	}
}

func TestApplyRollsBackOnRefreshFailure(t *testing.T) {
	baseDir := t.TempDir()
	targetDir := filepath.Join(baseDir, "Cursors")
	backupFile := filepath.Join(baseDir, "backup.json")

	resMgr, err := resource.NewManager(assets.CursorFS, "cursors", cursor.SlotFileNames())
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	reg := newMockRegistry()
	backup := cursor.NewBackupStore(backupFile)
	refresher := &mockRefresher{err: errors.New("win32 error")}

	svc := cursor.NewService(resMgr, reg, backup, refresher, targetDir, nil)
	if _, err := svc.ApplyCursorTheme(false); err == nil {
		t.Fatalf("expected error when RefreshCursors fails")
	}

	cfg, err := reg.ReadCurrentConfig()
	if err != nil {
		t.Fatalf("ReadCurrentConfig: %v", err)
	}
	if cfg.DefaultScheme != "Windows 默认" {
		t.Fatalf("expected registry to roll back to Windows 默认, got %q", cfg.DefaultScheme)
	}
}

func TestSetCursorSizeAndRestore(t *testing.T) {
	baseDir := t.TempDir()
	targetDir := filepath.Join(baseDir, "Cursors")
	backupFile := filepath.Join(baseDir, "backup.json")

	resMgr, err := resource.NewManager(assets.CursorFS, "cursors", cursor.SlotFileNames())
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	reg := newMockRegistry()
	backup := cursor.NewBackupStore(backupFile)
	refresher := &mockRefresher{}

	svc := cursor.NewService(resMgr, reg, backup, refresher, targetDir, nil)

	// Out-of-range sizes must be rejected.
	if _, err := svc.SetCursorSize(16); err == nil {
		t.Fatalf("expected error for size < 32")
	}
	if _, err := svc.SetCursorSize(256); err == nil {
		t.Fatalf("expected error for size > 128")
	}

	// Valid size update creates backup of original 32px and updates to 64px.
	res, err := svc.SetCursorSize(64)
	if err != nil {
		t.Fatalf("SetCursorSize(64) failed: %v", err)
	}
	if !res.Applied || res.Size != 64 || !res.BackupCreated {
		t.Fatalf("unexpected SetCursorSize result: %+v", res)
	}
	if refresher.lastSize != 64 {
		t.Fatalf("expected refresher lastSize=64, got %d", refresher.lastSize)
	}

	// RestoreDefaultCursor should revert CursorBaseSize back to 32px.
	if _, err := svc.RestoreDefaultCursor(); err != nil {
		t.Fatalf("RestoreDefaultCursor failed: %v", err)
	}
	cfg, err := reg.ReadCurrentConfig()
	if err != nil {
		t.Fatalf("ReadCurrentConfig: %v", err)
	}
	if cfg.CursorBaseSize != 32 || refresher.lastSize != 32 {
		t.Fatalf("expected restored CursorBaseSize=32, got reg=%d refresher=%d", cfg.CursorBaseSize, refresher.lastSize)
	}
}
