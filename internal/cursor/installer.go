package cursor

import (
	"fmt"
	"os"
	"path/filepath"

	"nailong-installer/internal/platform"
	"nailong-installer/internal/resource"
)

// EventEmitter publishes progress and lifecycle events to the UI.
type EventEmitter func(eventName string, data any)

// Service orchestrates cursor theme inspection, installation, restoration, and uninstallation.
type Service struct {
	resources *resource.Manager
	registry  RegistryService
	backup    *BackupStore
	refresher Refresher
	targetDir string
	emit      EventEmitter
}

// NewService creates a cursor Service with all dependencies injected.
func NewService(
	resources *resource.Manager,
	reg RegistryService,
	backup *BackupStore,
	refresher Refresher,
	targetDir string,
	emit EventEmitter,
) *Service {
	if emit == nil {
		emit = func(string, any) {}
	}
	return &Service{
		resources: resources,
		registry:  reg,
		backup:    backup,
		refresher: refresher,
		targetDir: targetDir,
		emit:      emit,
	}
}

// SlotFileNames returns the ordered list of 17 standard cursor filenames.
func SlotFileNames() []string {
	names := make([]string, 0, len(StandardSlots))
	for _, s := range StandardSlots {
		names = append(names, s.FileName)
	}
	return names
}

// EnsureStartupResources extracts missing cursor files on startup without overwriting user modifications.
func (s *Service) EnsureStartupResources() (*resource.ExtractResult, error) {
	return s.resources.Extract(s.targetDir, false)
}

// GetInstallStatus inspects the registry, backup, and cursor directory to report full status.
func (s *Service) GetInstallStatus() (InstallStatus, error) {
	status := InstallStatus{
		TargetDir:     s.targetDir,
		MissingFiles:  []string{},
		ConflictFiles: []string{},
		TotalSlots:    len(StandardSlots),
		HasBackup:     s.backup.Exists(),
	}

	insp, err := s.resources.InspectTarget(s.targetDir)
	if err == nil {
		status.ResourcesReady = insp.AllReady
		status.MissingFiles = insp.MissingFiles
		status.ConflictFiles = insp.ConflictFiles
	}

	registered, err := s.registry.IsSchemeRegistered(SchemeName)
	if err != nil {
		return status, err
	}
	status.SchemeRegistered = registered

	cfg, err := s.registry.ReadCurrentConfig()
	if err != nil {
		return status, err
	}
	status.CurrentSchemeName = cfg.DefaultScheme
	status.CursorBaseSize = cfg.CursorBaseSize
	if status.CursorBaseSize < MinCursorBaseSize {
		status.CursorBaseSize = DefaultCursorBaseSize
	}

	verified, active, err := s.registry.VerifySchemeApplied(SchemeName, s.targetDir)
	if err != nil {
		return status, err
	}
	status.VerifiedSlots = verified
	status.IsActive = active

	return status, nil
}

// ApplyCursorTheme executes the 11-step installation, registration, refresh, and verification flow.
func (s *Service) ApplyCursorTheme(overwriteConflicts bool) (*ApplyResult, error) {
	const totalSteps = 8
	emitProgress := func(step int, stage, msg string) {
		pct := (step * 100) / totalSteps
		s.emit(EventInstallProgress, ProgressEvent{
			Step:       step,
			TotalSteps: totalSteps,
			Percent:    pct,
			Stage:      stage,
			Message:    msg,
		})
	}
	failWith := func(step int, stage string, err error) (*ApplyResult, error) {
		s.emit(EventInstallFailed, ProgressEvent{
			Step:       step,
			TotalSteps: totalSteps,
			Percent:    (step * 100) / totalSteps,
			Stage:      stage,
			Message:    err.Error(),
			IsError:    true,
		})
		return nil, err
	}

	s.emit(EventInstallStarted, ProgressEvent{
		Step:       0,
		TotalSteps: totalSteps,
		Percent:    0,
		Stage:      "started",
		Message:    "开始安装奶龙鼠标主题...",
	})

	// 1. Check system environment
	emitProgress(1, "system_check", "正在检测 Windows 系统环境与写入权限...")
	env := platform.DetectEnvironment(s.targetDir)
	if !env.IsWindows1011 {
		return failWith(1, "system_check", fmt.Errorf("当前系统 (%s) 不是受支持的 Windows 10/11", env.OSName))
	}
	if !env.HasWriteAccess {
		return failWith(1, "system_check", fmt.Errorf("当前用户对目标目录 %s 没有写入权限", s.targetDir))
	}

	// 2. Validate embedded resources
	emitProgress(2, "validate_resources", "正在校验内置鼠标指针资源完整性...")
	if err := s.resources.ValidateEmbedded(); err != nil {
		return failWith(2, "validate_resources", fmt.Errorf("内置资源校验失败: %w", err))
	}

	// 3. Read & backup current cursor config
	emitProgress(3, "backup_config", "正在备份当前系统鼠标指针配置...")
	prevCfg, err := s.registry.ReadCurrentConfig()
	if err != nil {
		return failWith(3, "backup_config", fmt.Errorf("读取当前鼠标配置失败: %w", err))
	}
	backupCreated := false
	if !s.backup.Exists() || prevCfg.DefaultScheme != SchemeName {
		if err := s.backup.Save(prevCfg); err != nil {
			return failWith(3, "backup_config", fmt.Errorf("保存鼠标配置备份失败: %w", err))
		}
		backupCreated = true
	}

	// 4. Extract cursor files
	emitProgress(4, "extract_resources", "正在释放指针文件到用户目录...")
	extractRes, err := s.resources.Extract(s.targetDir, overwriteConflicts)
	if err != nil {
		return failWith(4, "extract_resources", fmt.Errorf("释放指针资源失败: %w", err))
	}

	result := &ApplyResult{
		SchemeName:    SchemeName,
		TargetDir:     s.targetDir,
		TotalSlots:    len(StandardSlots),
		ConflictFiles: extractRes.ConflictFiles,
		SkippedFiles:  extractRes.SkippedFiles,
		BackupCreated: backupCreated,
		Warnings:      []string{},
	}
	if len(extractRes.ConflictFiles) > 0 {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("检测到 %d 个指针文件与内置原版不一致，已保留您的自定义文件（如需恢复原版请点击“覆盖并重新应用”）。", len(extractRes.ConflictFiles)),
		)
	}

	// Verify all 17 target files exist before writing registry
	for _, slot := range StandardSlots {
		p := filepath.Join(s.targetDir, slot.FileName)
		if _, err := os.Stat(p); err != nil {
			return failWith(4, "extract_resources", fmt.Errorf("目标指针文件缺失 %s: %w", p, err))
		}
	}

	// 5-7. Register scheme, write 17 cursor slots, set active scheme
	emitProgress(5, "register_registry", "正在注册 Nailong Cursor 鼠标方案并写入 17 个系统指针槽位...")
	if err := s.registry.RegisterAndApplyScheme(SchemeName, s.targetDir, prevCfg); err != nil {
		return failWith(5, "register_registry", fmt.Errorf("写入注册表失败（已回滚）: %w", err))
	}

	// 8-9. Call SystemParametersInfoW and check return value
	emitProgress(6, "refresh_system", "正在调用 Windows API 刷新系统鼠标指针...")
	if err := s.refresher.RefreshCursors(); err != nil {
		_ = s.registry.RestoreConfig(prevCfg)
		return failWith(6, "refresh_system", fmt.Errorf("刷新系统指针失败（已回滚注册表）: %w", err))
	}
	result.Refreshed = true

	// 10. Re-read registry to verify
	emitProgress(7, "verify_registry", "正在重新读取注册表验证方案状态...")
	verified, active, err := s.registry.VerifySchemeApplied(SchemeName, s.targetDir)
	if err != nil {
		return failWith(7, "verify_registry", fmt.Errorf("验证注册表状态失败: %w", err))
	}
	result.VerifiedSlots = verified
	result.Applied = active
	if !active {
		return failWith(7, "verify_registry", fmt.Errorf("注册表验证未通过：仅验证 %d/%d 个槽位", verified, len(StandardSlots)))
	}

	// 11. Complete
	emitProgress(8, "completed", "奶龙鼠标主题已成功应用！")
	s.emit(EventInstallCompleted, result)
	return result, nil
}

// SetCursorSize updates Windows CursorBaseSize (32..128) and refreshes the live cursor immediately.
// If no backup exists yet, the current configuration (including original CursorBaseSize) is backed up first.
func (s *Service) SetCursorSize(size uint32) (*CursorSizeResult, error) {
	if size < MinCursorBaseSize || size > MaxCursorBaseSize {
		return nil, fmt.Errorf("鼠标大小 %d 超出允许范围 (%d-%d)", size, MinCursorBaseSize, MaxCursorBaseSize)
	}

	prevCfg, err := s.registry.ReadCurrentConfig()
	if err != nil {
		return nil, fmt.Errorf("读取当前鼠标配置失败: %w", err)
	}

	backupCreated := false
	if !s.backup.Exists() {
		if err := s.backup.Save(prevCfg); err != nil {
			return nil, fmt.Errorf("保存鼠标大小备份失败: %w", err)
		}
		backupCreated = true
	}

	if err := s.registry.WriteCursorSize(size); err != nil {
		return nil, fmt.Errorf("写入鼠标大小失败: %w", err)
	}

	if err := s.refresher.SetCursorSize(size); err != nil {
		// Roll back CursorBaseSize on refresh failure
		prevSize := prevCfg.CursorBaseSize
		if prevSize < MinCursorBaseSize {
			prevSize = DefaultCursorBaseSize
		}
		_ = s.registry.WriteCursorSize(prevSize)
		return nil, fmt.Errorf("刷新鼠标大小失败（已回滚）: %w", err)
	}

	return &CursorSizeResult{
		Size:          size,
		Applied:       true,
		BackupCreated: backupCreated,
	}, nil
}
