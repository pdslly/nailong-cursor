package cursor

import (
	"fmt"

	"golang.org/x/sys/windows"
)

const (
	spiSetCursors     uint32 = 0x0057
	spiSetCursorSize  uint32 = 0x2029
	spifUpdateIniFile uint32 = 0x0001
	spifSendChange    uint32 = 0x0002
)

var (
	user32                   = windows.NewLazySystemDLL("user32.dll")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
)

// Refresher triggers Windows to reload cursor settings and cursor size from the registry.
type Refresher interface {
	RefreshCursors() error
	SetCursorSize(size uint32) error
}

// WindowsRefresher calls user32.dll SystemParametersInfoW.
type WindowsRefresher struct{}

// RefreshCursors invokes SystemParametersInfoW(SPI_SETCURSORS, 0, nil, SPIF_SENDCHANGE)
// and verifies the Win32 BOOL return value.
// Note: SPI_SETCURSORS reloads cursors from the registry; passing SPIF_UPDATEINIFILE
// causes SystemParametersInfoW to return FALSE on Windows.
func (WindowsRefresher) RefreshCursors() error {
	r1, _, callErr := procSystemParametersInfo.Call(
		uintptr(spiSetCursors),
		0,
		0,
		uintptr(spifSendChange),
	)
	if r1 == 0 {
		if callErr != nil && callErr != windows.ERROR_SUCCESS {
			return fmt.Errorf("SystemParametersInfoW(SPI_SETCURSORS) failed: %w", callErr)
		}
		return fmt.Errorf("SystemParametersInfoW(SPI_SETCURSORS) returned FALSE")
	}
	return nil
}

// SetCursorSize invokes Windows live cursor scaling (0x2029) and reloads system cursors.
func (w WindowsRefresher) SetCursorSize(size uint32) error {
	r1, _, callErr := procSystemParametersInfo.Call(
		uintptr(spiSetCursorSize),
		0,
		uintptr(size),
		uintptr(spifUpdateIniFile|spifSendChange),
	)
	if r1 == 0 {
		if callErr != nil && callErr != windows.ERROR_SUCCESS {
			return fmt.Errorf("SystemParametersInfoW(0x2029, %d) failed: %w", size, callErr)
		}
		return fmt.Errorf("SystemParametersInfoW(0x2029, %d) returned FALSE", size)
	}
	return w.RefreshCursors()
}
