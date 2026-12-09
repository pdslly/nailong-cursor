package cursor

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	cursorsRegPath        = `Control Panel\Cursors`
	cursorsSchemesRegPath = `Control Panel\Cursors\Schemes`
)

// RegistryService abstracts Windows cursor registry operations for testability.
type RegistryService interface {
	ReadCurrentConfig() (*CursorConfig, error)
	IsSchemeRegistered(schemeName string) (bool, error)
	RegisterAndApplyScheme(schemeName string, cursorDir string, previous *CursorConfig) error
	WriteCursorSize(size uint32) error
	RestoreConfig(cfg *CursorConfig) error
	DeleteScheme(schemeName string) (bool, error)
	VerifySchemeApplied(schemeName string, cursorDir string) (verifiedSlots int, active bool, err error)
}

// WindowsRegistryService implements RegistryService using golang.org/x/sys/windows/registry.
type WindowsRegistryService struct{}

// NewWindowsRegistryService creates a WindowsRegistryService.
func NewWindowsRegistryService() *WindowsRegistryService {
	return &WindowsRegistryService{}
}

// ReadCurrentConfig reads HKCU\Control Panel\Cursors and the matching scheme entry if present.
func (s *WindowsRegistryService) ReadCurrentConfig() (*CursorConfig, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, cursorsRegPath, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return &CursorConfig{Slots: make(map[string]string)}, nil
		}
		return nil, fmt.Errorf("open %s: %w", cursorsRegPath, err)
	}
	defer k.Close()

	cfg := &CursorConfig{
		CursorBaseSize: DefaultCursorBaseSize,
		Slots:          make(map[string]string, len(StandardSlots)),
	}

	if defVal, _, err := k.GetStringValue(""); err == nil {
		cfg.DefaultScheme = defVal
	}
	if srcVal, _, err := k.GetIntegerValue("Scheme Source"); err == nil {
		cfg.SchemeSource = uint32(srcVal)
		cfg.HasSource = true
	}
	if sizeVal, _, err := k.GetIntegerValue("CursorBaseSize"); err == nil && sizeVal > 0 {
		cfg.CursorBaseSize = uint32(sizeVal)
		cfg.HasCursorSize = true
	}

	for _, slot := range StandardSlots {
		if val, _, err := k.GetStringValue(slot.Key); err == nil {
			cfg.Slots[slot.Key] = val
		} else {
			cfg.Slots[slot.Key] = ""
		}
	}

	if cfg.DefaultScheme != "" {
		if sk, err := registry.OpenKey(registry.CURRENT_USER, cursorsSchemesRegPath, registry.QUERY_VALUE); err == nil {
			if sv, _, err := sk.GetStringValue(cfg.DefaultScheme); err == nil {
				cfg.SchemeValue = sv
			}
			_ = sk.Close()
		}
	}

	return cfg, nil
}

// IsSchemeRegistered checks whether schemeName exists under HKCU\Control Panel\Cursors\Schemes.
func (s *WindowsRegistryService) IsSchemeRegistered(schemeName string) (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, cursorsSchemesRegPath, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("open %s: %w", cursorsSchemesRegPath, err)
	}
	defer k.Close()

	val, _, err := k.GetStringValue(schemeName)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("read scheme %q: %w", schemeName, err)
	}
	return val != "", nil
}

// RegisterAndApplyScheme registers the scheme in Schemes (preserving existing schemes)
// and sets all 17 slots + (Default) + Scheme Source under HKCU\Control Panel\Cursors.
// If any write fails, it rolls back to previous.
func (s *WindowsRegistryService) RegisterAndApplyScheme(schemeName string, cursorDir string, previous *CursorConfig) error {
	absDir, err := filepath.Abs(filepath.Clean(cursorDir))
	if err != nil {
		return fmt.Errorf("resolve absolute cursor dir: %w", err)
	}

	schemePaths := make([]string, 0, len(StandardSlots))
	slotMap := make(map[string]string, len(StandardSlots))
	for _, slot := range StandardSlots {
		p := filepath.Join(absDir, slot.FileName)
		schemePaths = append(schemePaths, p)
		slotMap[slot.Key] = p
	}
	schemeValue := strings.Join(schemePaths, ",")

	sk, _, err := registry.CreateKey(registry.CURRENT_USER, cursorsSchemesRegPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("create/open %s: %w", cursorsSchemesRegPath, err)
	}
	prevSchemeVal, _, prevSchemeErr := sk.GetStringValue(schemeName)
	if err := sk.SetStringValue(schemeName, schemeValue); err != nil {
		_ = sk.Close()
		return fmt.Errorf("write scheme %q: %w", schemeName, err)
	}
	_ = sk.Close()

	rollback := func() {
		if previous != nil {
			_ = s.RestoreConfig(previous)
		}
		if skRollback, err := registry.OpenKey(registry.CURRENT_USER, cursorsSchemesRegPath, registry.SET_VALUE); err == nil {
			if prevSchemeErr == nil {
				_ = skRollback.SetStringValue(schemeName, prevSchemeVal)
			} else {
				_ = skRollback.DeleteValue(schemeName)
			}
			_ = skRollback.Close()
		}
	}

	target := &CursorConfig{
		DefaultScheme:  schemeName,
		SchemeSource:   2,
		HasSource:      true,
		CursorBaseSize: DefaultCursorBaseSize,
		Slots:          slotMap,
	}
	if previous != nil && previous.CursorBaseSize >= MinCursorBaseSize {
		target.CursorBaseSize = previous.CursorBaseSize
		target.HasCursorSize = previous.HasCursorSize
	}
	if err := s.writeCursorConfig(target); err != nil {
		rollback()
		return err
	}

	return nil
}

// WriteCursorSize writes CursorBaseSize (REG_DWORD) under HKCU\Control Panel\Cursors.
func (s *WindowsRegistryService) WriteCursorSize(size uint32) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, cursorsRegPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create/open %s: %w", cursorsRegPath, err)
	}
	defer k.Close()

	if err := k.SetDWordValue("CursorBaseSize", size); err != nil {
		return fmt.Errorf("set CursorBaseSize: %w", err)
	}
	return nil
}

// RestoreConfig writes cfg back to HKCU\Control Panel\Cursors.
func (s *WindowsRegistryService) RestoreConfig(cfg *CursorConfig) error {
	if cfg == nil {
		return fmt.Errorf("cannot restore nil cursor config")
	}
	return s.writeCursorConfig(cfg)
}

func (s *WindowsRegistryService) writeCursorConfig(cfg *CursorConfig) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, cursorsRegPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create/open %s: %w", cursorsRegPath, err)
	}
	defer k.Close()

	for _, slot := range StandardSlots {
		val := ""
		if cfg.Slots != nil {
			val = cfg.Slots[slot.Key]
		}
		if err := k.SetExpandStringValue(slot.Key, val); err != nil {
			return fmt.Errorf("set cursor slot %q: %w", slot.Key, err)
		}
	}

	if err := k.SetStringValue("", cfg.DefaultScheme); err != nil {
		return fmt.Errorf("set default scheme name: %w", err)
	}

	if cfg.HasSource {
		if err := k.SetDWordValue("Scheme Source", cfg.SchemeSource); err != nil {
			return fmt.Errorf("set Scheme Source: %w", err)
		}
	} else {
		if err := k.SetDWordValue("Scheme Source", 0); err != nil {
			return fmt.Errorf("reset Scheme Source: %w", err)
		}
	}

	if cfg.HasCursorSize && cfg.CursorBaseSize >= MinCursorBaseSize {
		if err := k.SetDWordValue("CursorBaseSize", cfg.CursorBaseSize); err != nil {
			return fmt.Errorf("set CursorBaseSize: %w", err)
		}
	} else if cfg.CursorBaseSize == 0 {
		if err := k.SetDWordValue("CursorBaseSize", DefaultCursorBaseSize); err != nil {
			return fmt.Errorf("reset CursorBaseSize: %w", err)
		}
	}

	return nil
}

// DeleteScheme removes only schemeName from HKCU\Control Panel\Cursors\Schemes,
// leaving all other schemes intact.
func (s *WindowsRegistryService) DeleteScheme(schemeName string) (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, cursorsSchemesRegPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("open %s: %w", cursorsSchemesRegPath, err)
	}
	defer k.Close()

	if _, _, err := k.GetStringValue(schemeName); err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("query scheme %q: %w", schemeName, err)
	}

	if err := k.DeleteValue(schemeName); err != nil {
		return false, fmt.Errorf("delete scheme %q: %w", schemeName, err)
	}
	return true, nil
}

// VerifySchemeApplied re-reads HKCU\Control Panel\Cursors and verifies that schemeName
// is active and all 17 slots point to the expected files inside cursorDir.
func (s *WindowsRegistryService) VerifySchemeApplied(schemeName string, cursorDir string) (int, bool, error) {
	cfg, err := s.ReadCurrentConfig()
	if err != nil {
		return 0, false, err
	}
	registered, err := s.IsSchemeRegistered(schemeName)
	if err != nil {
		return 0, false, err
	}

	absDir, err := filepath.Abs(filepath.Clean(cursorDir))
	if err != nil {
		return 0, false, err
	}

	verified := 0
	for _, slot := range StandardSlots {
		expected := filepath.Join(absDir, slot.FileName)
		actual := cfg.Slots[slot.Key]
		if strings.EqualFold(filepath.Clean(actual), filepath.Clean(expected)) {
			verified++
		}
	}

	active := registered && cfg.DefaultScheme == schemeName && verified == len(StandardSlots)
	return verified, active, nil
}
