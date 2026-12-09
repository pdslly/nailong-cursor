package cursor

import "time"

const (
	// SchemeName is the Windows cursor scheme name registered in HKCU\Control Panel\Cursors\Schemes.
	SchemeName = "Nailong Cursor"
	// ThemeDisplayName is the localized display name of the theme.
	ThemeDisplayName = "奶龙鼠标主题 (Nailong Cursor)"
	// AppDataFolderName is the folder under %LOCALAPPDATA% managed by this installer.
	AppDataFolderName = "NailongCursor"
	// CursorsSubDir is the subdirectory under AppDataFolderName where cursor files are extracted.
	CursorsSubDir = "Cursors"
	// BackupFileName is the file storing the pre-install cursor configuration backup.
	BackupFileName = "backup.json"

	// DefaultCursorBaseSize is the standard Windows 10/11 default cursor size in pixels.
	DefaultCursorBaseSize uint32 = 32
	// MinCursorBaseSize is the minimum supported cursor size in pixels.
	MinCursorBaseSize uint32 = 32
	// MaxCursorBaseSize is the maximum supported cursor size in pixels.
	MaxCursorBaseSize uint32 = 128
)

// Event names emitted via Wails runtime events.
const (
	EventInstallStarted   = "install:started"
	EventInstallProgress  = "install:progress"
	EventInstallCompleted = "install:completed"
	EventInstallFailed    = "install:failed"
	EventUninstallDone    = "uninstall:completed"
	EventRestoreDone      = "restore:completed"
)

// CursorSlot describes one of the 17 standard Windows cursor registry slots.
type CursorSlot struct {
	Key         string `json:"key"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	FileName    string `json:"fileName"`
	IsAnimated  bool   `json:"isAnimated"`
}

// StandardSlots defines the exact 17 Windows cursor slots in the fixed order
// required by HKCU\Control Panel\Cursors\Schemes, verified against install.inf.
var StandardSlots = []CursorSlot{
	{Key: "Arrow", DisplayName: "正常选择", Description: "标准箭头指针", FileName: "Arrow.cur", IsAnimated: false},
	{Key: "Help", DisplayName: "帮助选择", Description: "带问号的帮助指针", FileName: "Help.cur", IsAnimated: false},
	{Key: "AppStarting", DisplayName: "后台运行", Description: "应用程序启动动态指针", FileName: "AppStarting.ani", IsAnimated: true},
	{Key: "Wait", DisplayName: "忙", Description: "等待动态指针", FileName: "Wait.ani", IsAnimated: true},
	{Key: "Crosshair", DisplayName: "精确选择", Description: "十字准星指针", FileName: "Crosshair.cur", IsAnimated: false},
	{Key: "IBeam", DisplayName: "文本选择", Description: "工字型文本输入指针", FileName: "IBeam.cur", IsAnimated: false},
	{Key: "NWPen", DisplayName: "手写", Description: "手写笔指针", FileName: "NWPen.cur", IsAnimated: false},
	{Key: "No", DisplayName: "不可用", Description: "禁止操作指针", FileName: "No.cur", IsAnimated: false},
	{Key: "SizeNS", DisplayName: "垂直调整大小", Description: "上下双向调整指针", FileName: "SizeNS.cur", IsAnimated: false},
	{Key: "SizeWE", DisplayName: "水平调整大小", Description: "左右双向调整指针", FileName: "SizeWE.cur", IsAnimated: false},
	{Key: "SizeNWSE", DisplayName: "沿对角线调整大小 1", Description: "左上-右下对角线调整", FileName: "SizeNWSE.cur", IsAnimated: false},
	{Key: "SizeNESW", DisplayName: "沿对角线调整大小 2", Description: "右上-左下对角线调整", FileName: "SizeNESW.cur", IsAnimated: false},
	{Key: "SizeAll", DisplayName: "移动", Description: "四向移动指针", FileName: "SizeAll.cur", IsAnimated: false},
	{Key: "UpArrow", DisplayName: "候选", Description: "向上箭头指针", FileName: "UpArrow.cur", IsAnimated: false},
	{Key: "Hand", DisplayName: "链接选择", Description: "手型超链接指针", FileName: "Hand.cur", IsAnimated: false},
	{Key: "Pin", DisplayName: "位置选择", Description: "定位图钉指针", FileName: "Pin.cur", IsAnimated: false},
	{Key: "Person", DisplayName: "个人选择", Description: "人物选择指针", FileName: "Person.cur", IsAnimated: false},
}

// CursorConfig represents a full snapshot of HKCU\Control Panel\Cursors.
type CursorConfig struct {
	DefaultScheme  string            `json:"defaultScheme"`
	SchemeSource   uint32            `json:"schemeSource"`
	HasSource      bool              `json:"hasSource"`
	CursorBaseSize uint32            `json:"cursorBaseSize"`
	HasCursorSize  bool              `json:"hasCursorSize"`
	Slots          map[string]string `json:"slots"`
	SchemeValue    string            `json:"schemeValue,omitempty"`
	BackedUpAt     time.Time         `json:"backedUpAt,omitempty"`
}

// ThemeInfo describes the bundled Nailong cursor theme metadata.
type ThemeInfo struct {
	Name        string       `json:"name"`
	SchemeName  string       `json:"schemeName"`
	Author      string       `json:"author"`
	SourceRepo  string       `json:"sourceRepo"`
	License     string       `json:"license"`
	TotalSlots  int          `json:"totalSlots"`
	Slots       []CursorSlot `json:"slots"`
	InstallDir  string       `json:"installDir"`
	PreviewData string       `json:"previewData,omitempty"`
}

// InstallStatus summarizes the current installation and activation state.
type InstallStatus struct {
	SchemeRegistered  bool     `json:"schemeRegistered"`
	IsActive          bool     `json:"isActive"`
	CurrentSchemeName string   `json:"currentSchemeName"`
	CursorBaseSize    uint32   `json:"cursorBaseSize"`
	ResourcesReady    bool     `json:"resourcesReady"`
	HasBackup         bool     `json:"hasBackup"`
	TargetDir         string   `json:"targetDir"`
	MissingFiles      []string `json:"missingFiles"`
	ConflictFiles     []string `json:"conflictFiles"`
	VerifiedSlots     int      `json:"verifiedSlots"`
	TotalSlots        int      `json:"totalSlots"`
}

// CursorSizeResult is returned by SetCursorSize.
type CursorSizeResult struct {
	Size          uint32 `json:"size"`
	Applied       bool   `json:"applied"`
	BackupCreated bool   `json:"backupCreated"`
}

// ProgressEvent is emitted to the frontend during multi-step operations.
type ProgressEvent struct {
	Step        int    `json:"step"`
	TotalSteps  int    `json:"totalSteps"`
	Percent     int    `json:"percent"`
	Stage       string `json:"stage"`
	Message     string `json:"message"`
	IsError     bool   `json:"isError,omitempty"`
}

// ApplyResult is returned by ApplyCursorTheme.
type ApplyResult struct {
	Applied       bool     `json:"applied"`
	SchemeName    string   `json:"schemeName"`
	TargetDir     string   `json:"targetDir"`
	VerifiedSlots int      `json:"verifiedSlots"`
	TotalSlots    int      `json:"totalSlots"`
	ConflictFiles []string `json:"conflictFiles"`
	SkippedFiles  []string `json:"skippedFiles"`
	BackupCreated bool     `json:"backupCreated"`
	Refreshed     bool     `json:"refreshed"`
	Warnings      []string `json:"warnings"`
}

// RestoreResult is returned by RestoreDefaultCursor.
type RestoreResult struct {
	Restored      bool     `json:"restored"`
	UsedBackup    bool     `json:"usedBackup"`
	SchemeName    string   `json:"schemeName"`
	Refreshed     bool     `json:"refreshed"`
	Verified      bool     `json:"verified"`
	Warnings      []string `json:"warnings"`
}

// UninstallResult is returned by UninstallCursorTheme.
type UninstallResult struct {
	Uninstalled    bool     `json:"uninstalled"`
	RestoredFirst  bool     `json:"restoredFirst"`
	SchemeRemoved  bool     `json:"schemeRemoved"`
	RemovedFiles   []string `json:"removedFiles"`
	PreservedFiles []string `json:"preservedFiles"`
	Warnings       []string `json:"warnings"`
}
