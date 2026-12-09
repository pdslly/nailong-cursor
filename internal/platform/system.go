package platform

// SystemInfo contains the full environment and theme detection summary.
type SystemInfo struct {
	OSName            string   `json:"osName"`
	OSBuild           uint32   `json:"osBuild"`
	IsWindows1011     bool     `json:"isWindows1011"`
	Architecture      string   `json:"architecture"`
	HasWriteAccess    bool     `json:"hasWriteAccess"`
	WebView2Available bool     `json:"webView2Available"`
	WebView2Version   string   `json:"webView2Version"`
	ResourcesReady    bool     `json:"resourcesReady"`
	ThemeInstalled    bool     `json:"themeInstalled"`
	ThemeActive       bool     `json:"themeActive"`
	InstallDir        string   `json:"installDir"`
	MissingFiles      []string `json:"missingFiles"`
	ConflictFiles     []string `json:"conflictFiles"`
}

// DetectEnvironment gathers OS, architecture, write permission, and WebView2 info.
func DetectEnvironment(installDir string) SystemInfo {
	osInfo := DetectOSVersion()
	wv2OK, wv2Ver := DetectWebView2()

	writeTarget := installDir
	if writeTarget == "" {
		if d, err := AppDataBaseDir(); err == nil {
			writeTarget = d
		}
	}

	return SystemInfo{
		OSName:            osInfo.DisplayName,
		OSBuild:           osInfo.Build,
		IsWindows1011:     osInfo.IsWindows1011,
		Architecture:      DetectArch(),
		HasWriteAccess:    CheckWritePermission(writeTarget),
		WebView2Available: wv2OK,
		WebView2Version:   wv2Ver,
		InstallDir:        installDir,
		MissingFiles:      []string{},
		ConflictFiles:     []string{},
	}
}
