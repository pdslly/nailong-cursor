package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"path/filepath"

	"nailong-installer/assets"
	"nailong-installer/internal/cursor"
	"nailong-installer/internal/platform"
	"nailong-installer/internal/resource"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// APIResponse is the unified response envelope for all Go -> Vue bindings.
type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// App is the main Wails application struct exposing backend APIs to Vue.
type App struct {
	ctx        context.Context
	resMgr     *resource.Manager
	cursorSvc  *cursor.Service
	targetDir  string
	initErr    error
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	targetDir, err := platform.CursorInstallDir()
	if err != nil {
		a.initErr = fmt.Errorf("解析安装目录失败: %w", err)
		return
	}
	a.targetDir = targetDir

	baseDir, err := platform.AppDataBaseDir()
	if err != nil {
		a.initErr = fmt.Errorf("解析应用数据目录失败: %w", err)
		return
	}

	resMgr, err := resource.NewManager(assets.CursorFS, "cursors", cursor.SlotFileNames())
	if err != nil {
		a.initErr = fmt.Errorf("初始化内置指针资源失败: %w", err)
		return
	}
	a.resMgr = resMgr

	backupStore := cursor.NewBackupStore(filepath.Join(baseDir, cursor.BackupFileName))
	regSvc := cursor.NewWindowsRegistryService()
	refresher := cursor.WindowsRefresher{}

	emitter := func(eventName string, data any) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, eventName, data)
		}
	}

	a.cursorSvc = cursor.NewService(resMgr, regSvc, backupStore, refresher, targetDir, emitter)

	// Extract cursor resources on startup without overwriting user-modified files.
	_, _ = a.cursorSvc.EnsureStartupResources()
}

func okResp[T any](msg string, data T) APIResponse[T] {
	return APIResponse[T]{
		Success: true,
		Message: msg,
		Data:    data,
	}
}

func errResp[T any](err error, data T) APIResponse[T] {
	return APIResponse[T]{
		Success: false,
		Message: err.Error(),
		Data:    data,
	}
}

// GetSystemInfo returns Windows environment, WebView2, resource, and theme state.
func (a *App) GetSystemInfo() APIResponse[platform.SystemInfo] {
	if a.initErr != nil {
		return errResp(a.initErr, platform.SystemInfo{})
	}
	info := platform.DetectEnvironment(a.targetDir)
	if status, err := a.cursorSvc.GetInstallStatus(); err == nil {
		info.ResourcesReady = status.ResourcesReady
		info.ThemeInstalled = status.SchemeRegistered
		info.ThemeActive = status.IsActive
		info.MissingFiles = status.MissingFiles
		info.ConflictFiles = status.ConflictFiles
	}
	return okResp("系统环境检测完成", info)
}

// GetThemeInfo returns metadata, the 17 standard cursor slots, and the preview image.
func (a *App) GetThemeInfo() APIResponse[cursor.ThemeInfo] {
	previewData := ""
	if len(assets.PreviewPNG) > 0 {
		previewData = "data:image/png;base64," + base64.StdEncoding.EncodeToString(assets.PreviewPNG)
	}
	info := cursor.ThemeInfo{
		Name:        cursor.ThemeDisplayName,
		SchemeName:  cursor.SchemeName,
		Author:      "waverlose / NAIWA-cursors",
		SourceRepo:  "https://github.com/waverlose/NAIWA-cursors",
		License:     "MIT",
		TotalSlots:  len(cursor.StandardSlots),
		Slots:       cursor.StandardSlots,
		InstallDir:  a.targetDir,
		PreviewData: previewData,
	}
	return okResp("获取主题信息成功", info)
}

// CheckInstallation inspects current installation and activation status.
func (a *App) CheckInstallation() APIResponse[cursor.InstallStatus] {
	if a.initErr != nil {
		return errResp(a.initErr, cursor.InstallStatus{})
	}
	status, err := a.cursorSvc.GetInstallStatus()
	if err != nil {
		return errResp(err, status)
	}
	return okResp("安装状态检查完成", status)
}

// GetInstallStatus returns the current installation status (alias matching spec API).
func (a *App) GetInstallStatus() APIResponse[cursor.InstallStatus] {
	return a.CheckInstallation()
}

// ApplyCursorTheme installs and activates the Nailong cursor theme without overwriting user-modified files.
func (a *App) ApplyCursorTheme() APIResponse[cursor.ApplyResult] {
	return a.ApplyCursorThemeWithOptions(false)
}

// ApplyCursorThemeWithOptions installs and activates the theme with optional conflict overwrite.
func (a *App) ApplyCursorThemeWithOptions(overwriteConflicts bool) APIResponse[cursor.ApplyResult] {
	if a.initErr != nil {
		return errResp(a.initErr, cursor.ApplyResult{})
	}
	res, err := a.cursorSvc.ApplyCursorTheme(overwriteConflicts)
	if err != nil {
		return errResp(err, cursor.ApplyResult{})
	}
	msg := "奶龙鼠标主题应用成功"
	if len(res.ConflictFiles) > 0 {
		msg = fmt.Sprintf("奶龙鼠标主题已应用（已保留 %d 个用户自定义指针文件）", len(res.ConflictFiles))
	}
	return okResp(msg, *res)
}

// RestoreDefaultCursor restores the pre-install backup or Windows default cursors.
func (a *App) RestoreDefaultCursor() APIResponse[cursor.RestoreResult] {
	if a.initErr != nil {
		return errResp(a.initErr, cursor.RestoreResult{})
	}
	res, err := a.cursorSvc.RestoreDefaultCursor()
	if err != nil {
		if res != nil {
			return errResp(err, *res)
		}
		return errResp(err, cursor.RestoreResult{})
	}
	return okResp("已恢复鼠标指针设置", *res)
}

// UninstallCursorTheme restores default cursors if active, removes the scheme, and deletes managed files.
func (a *App) UninstallCursorTheme() APIResponse[cursor.UninstallResult] {
	if a.initErr != nil {
		return errResp(a.initErr, cursor.UninstallResult{})
	}
	res, err := a.cursorSvc.UninstallCursorTheme()
	if err != nil {
		if res != nil {
			return errResp(err, *res)
		}
		return errResp(err, cursor.UninstallResult{})
	}
	return okResp("奶龙鼠标主题已卸载", *res)
}

// SetCursorSize adjusts Windows CursorBaseSize (32..128) and applies it immediately.
func (a *App) SetCursorSize(size uint32) APIResponse[cursor.CursorSizeResult] {
	if a.initErr != nil {
		return errResp(a.initErr, cursor.CursorSizeResult{})
	}
	res, err := a.cursorSvc.SetCursorSize(size)
	if err != nil {
		return errResp(err, cursor.CursorSizeResult{})
	}
	return okResp(fmt.Sprintf("鼠标大小已调整为 %d px", res.Size), *res)
}
