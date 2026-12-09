package cursor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// BackupStore manages persisting and loading the user's pre-install cursor configuration.
type BackupStore struct {
	filePath string
}

// NewBackupStore creates a BackupStore targeting the given JSON file path.
func NewBackupStore(filePath string) *BackupStore {
	return &BackupStore{filePath: filePath}
}

// Path returns the backup JSON file path.
func (b *BackupStore) Path() string {
	return b.filePath
}

// Exists reports whether a backup file currently exists on disk.
func (b *BackupStore) Exists() bool {
	info, err := os.Stat(b.filePath)
	return err == nil && !info.IsDir()
}

// Save atomically writes cfg to the backup file.
func (b *BackupStore) Save(cfg *CursorConfig) error {
	if cfg == nil {
		return fmt.Errorf("cannot save nil backup config")
	}

	dir := filepath.Dir(b.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create backup directory %q: %w", dir, err)
	}

	copyCfg := *cfg
	if copyCfg.BackedUpAt.IsZero() {
		copyCfg.BackedUpAt = time.Now()
	}

	data, err := json.MarshalIndent(&copyCfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal backup config: %w", err)
	}

	tmpPath := b.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return fmt.Errorf("write temp backup %q: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, b.filePath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("commit backup %q: %w", b.filePath, err)
	}
	return nil
}

// Load reads and parses the saved cursor configuration backup.
func (b *BackupStore) Load() (*CursorConfig, error) {
	data, err := os.ReadFile(b.filePath)
	if err != nil {
		return nil, fmt.Errorf("read backup %q: %w", b.filePath, err)
	}
	var cfg CursorConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse backup %q: %w", b.filePath, err)
	}
	if cfg.Slots == nil {
		cfg.Slots = make(map[string]string)
	}
	return &cfg, nil
}

// Remove deletes the backup file if it exists.
func (b *BackupStore) Remove() error {
	if err := os.Remove(b.filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove backup %q: %w", b.filePath, err)
	}
	return nil
}

// DefaultWindowsCursorConfig returns a clean Windows default cursor configuration
// (empty slot overrides + Scheme Source 0) for fallback when no backup exists.
func DefaultWindowsCursorConfig() *CursorConfig {
	slots := make(map[string]string, len(StandardSlots))
	for _, slot := range StandardSlots {
		slots[slot.Key] = ""
	}
	return &CursorConfig{
		DefaultScheme:  "",
		SchemeSource:   0,
		HasSource:      true,
		CursorBaseSize: DefaultCursorBaseSize,
		HasCursorSize:  true,
		Slots:          slots,
	}
}
