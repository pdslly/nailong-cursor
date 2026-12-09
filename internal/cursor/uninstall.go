package cursor

import (
	"fmt"
	"os"
	"path/filepath"
)

// RestoreDefaultCursor restores the pre-install backup if available,
// or falls back to the clean Windows default cursor configuration.
func (s *Service) RestoreDefaultCursor() (*RestoreResult, error) {
	result := &RestoreResult{
		Warnings: []string{},
	}

	var targetCfg *CursorConfig
	if s.backup.Exists() {
		loaded, err := s.backup.Load()
		if err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("读取备份文件失败（已保留备份）: %v，将尝试恢复 Windows 默认方案。", err))
			targetCfg = DefaultWindowsCursorConfig()
		} else {
			targetCfg = loaded
			result.UsedBackup = true
		}
	} else {
		targetCfg = DefaultWindowsCursorConfig()
		result.Warnings = append(result.Warnings, "未找到安装前备份，已恢复为 Windows 默认鼠标方案。")
	}

	if err := s.registry.RestoreConfig(targetCfg); err != nil {
		return result, fmt.Errorf("恢复注册表鼠标配置失败（已保留备份）: %w", err)
	}

	restoreSize := targetCfg.CursorBaseSize
	if restoreSize < MinCursorBaseSize {
		restoreSize = DefaultCursorBaseSize
	}
	if err := s.refresher.SetCursorSize(restoreSize); err != nil {
		return result, fmt.Errorf("刷新系统鼠标指针失败（已保留备份）: %w", err)
	}
	result.Refreshed = true

	verifiedCfg, err := s.registry.ReadCurrentConfig()
	if err != nil {
		return result, fmt.Errorf("验证恢复结果失败: %w", err)
	}

	result.SchemeName = verifiedCfg.DefaultScheme
	if result.SchemeName == "" {
		result.SchemeName = "Windows 默认"
	}
	result.Verified = verifiedCfg.DefaultScheme != SchemeName
	result.Restored = result.Verified

	if !result.Verified {
		return result, fmt.Errorf("恢复后验证失败，当前方案仍为 %q", verifiedCfg.DefaultScheme)
	}

	s.emit(EventRestoreDone, result)
	return result, nil
}

// UninstallCursorTheme restores the default/backup cursor if Nailong is active,
// removes the Nailong Cursor scheme from the registry, and removes only managed files.
func (s *Service) UninstallCursorTheme() (*UninstallResult, error) {
	result := &UninstallResult{
		RemovedFiles:   []string{},
		PreservedFiles: []string{},
		Warnings:       []string{},
	}

	status, err := s.GetInstallStatus()
	if err != nil {
		return result, fmt.Errorf("检查当前安装状态失败: %w", err)
	}

	// If currently active (or default scheme is Nailong Cursor), restore first.
	if status.IsActive || status.CurrentSchemeName == SchemeName {
		if _, err := s.RestoreDefaultCursor(); err != nil {
			return result, fmt.Errorf("卸载前恢复默认指针失败: %w", err)
		}
		result.RestoredFirst = true
	}

	// Remove only Nailong Cursor from HKCU\Control Panel\Cursors\Schemes.
	removed, err := s.registry.DeleteScheme(SchemeName)
	if err != nil {
		return result, fmt.Errorf("删除注册表方案失败: %w", err)
	}
	result.SchemeRemoved = removed

	// Remove only managed cursor files; preserve any user-created files.
	cleanupRes, err := s.resources.RemoveManagedFiles(s.targetDir)
	if err != nil {
		return result, fmt.Errorf("清理指针资源目录失败: %w", err)
	}
	result.RemovedFiles = cleanupRes.RemovedFiles
	result.PreservedFiles = cleanupRes.PreservedFiles

	if len(cleanupRes.PreservedFiles) > 0 {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("已保留 %d 个非本程序创建的自定义文件。", len(cleanupRes.PreservedFiles)),
		)
	} else {
		// Remove backup & empty parent NailongCursor directory when no user files remain.
		_ = s.backup.Remove()
		parentDir := filepath.Dir(s.targetDir)
		if entries, err := os.ReadDir(parentDir); err == nil && len(entries) == 0 {
			_ = os.Remove(parentDir)
		}
	}

	result.Uninstalled = true
	s.emit(EventUninstallDone, result)
	return result, nil
}
