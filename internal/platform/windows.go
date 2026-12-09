package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const webView2ClientGUID = "{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"

// OSVersionInfo holds detected Windows version details.
type OSVersionInfo struct {
	Major         uint32 `json:"major"`
	Minor         uint32 `json:"minor"`
	Build         uint32 `json:"build"`
	DisplayName   string `json:"displayName"`
	IsWindows1011 bool   `json:"isWindows1011"`
}

// DetectOSVersion returns the Windows version using RtlGetNtVersionNumbers
// so it is not affected by compatibility manifest shims.
func DetectOSVersion() OSVersionInfo {
	major, minor, build := windows.RtlGetNtVersionNumbers()
	// RtlGetNtVersionNumbers sets high bits in build on some Windows versions; mask lower 16 bits.
	build &= 0xFFFF

	is1011 := major == 10
	name := fmt.Sprintf("Windows %d.%d (Build %d)", major, minor, build)
	if major == 10 {
		if build >= 22000 {
			name = fmt.Sprintf("Windows 11 (Build %d)", build)
		} else {
			name = fmt.Sprintf("Windows 10 (Build %d)", build)
		}
	}

	return OSVersionInfo{
		Major:         major,
		Minor:         minor,
		Build:         build,
		DisplayName:   name,
		IsWindows1011: is1011,
	}
}

// DetectArch returns the normalized CPU architecture (AMD64, ARM64, etc.).
func DetectArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "AMD64"
	case "arm64":
		return "ARM64"
	default:
		return runtime.GOARCH
	}
}

// LocalAppDataDir resolves %LOCALAPPDATA% safely (supporting Unicode / Chinese usernames).
func LocalAppDataDir() (string, error) {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err == nil && dir != "" {
		return dir, nil
	}
	if env := os.Getenv("LOCALAPPDATA"); env != "" {
		return env, nil
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve LocalAppData directory: %w", err)
	}
	return cfgDir, nil
}

// CheckWritePermission verifies the current user can write into the target base directory.
func CheckWritePermission(targetDir string) bool {
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return false
	}
	tmp, err := os.CreateTemp(targetDir, ".write-check-*")
	if err != nil {
		return false
	}
	name := tmp.Name()
	_ = tmp.Close()
	_ = os.Remove(name)
	return true
}

// DetectWebView2 checks whether Microsoft Edge WebView2 Runtime is installed.
func DetectWebView2() (available bool, version string) {
	candidates := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + webView2ClientGUID},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\` + webView2ClientGUID},
		{registry.CURRENT_USER, `Software\Microsoft\EdgeUpdate\Clients\` + webView2ClientGUID},
	}

	for _, c := range candidates {
		k, err := registry.OpenKey(c.root, c.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		pv, _, err := k.GetStringValue("pv")
		_ = k.Close()
		if err == nil && pv != "" && pv != "0.0.0.0" {
			return true, pv
		}
	}
	return false, ""
}

// CursorInstallDir returns %LOCALAPPDATA%\NailongCursor\Cursors.
func CursorInstallDir() (string, error) {
	base, err := LocalAppDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "NailongCursor", "Cursors"), nil
}

// AppDataBaseDir returns %LOCALAPPDATA%\NailongCursor.
func AppDataBaseDir() (string, error) {
	base, err := LocalAppDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "NailongCursor"), nil
}
