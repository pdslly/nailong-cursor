import {
  ApplyCursorTheme,
  ApplyCursorThemeWithOptions,
  CheckInstallation,
  GetInstallStatus,
  GetSystemInfo,
  GetThemeInfo,
  RestoreDefaultCursor,
  SetCursorSize,
  UninstallCursorTheme,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import type {
  APIResponse,
  ApplyResult,
  CursorSizeResult,
  InstallStatus,
  ProgressEvent,
  RestoreResult,
  SystemInfo,
  ThemeInfo,
  UninstallResult,
} from '../types/cursor'

export const cursorApi = {
  getSystemInfo: () => GetSystemInfo() as Promise<APIResponse<SystemInfo>>,
  getThemeInfo: () => GetThemeInfo() as Promise<APIResponse<ThemeInfo>>,
  checkInstallation: () => CheckInstallation() as Promise<APIResponse<InstallStatus>>,
  getInstallStatus: () => GetInstallStatus() as Promise<APIResponse<InstallStatus>>,
  applyCursorTheme: () => ApplyCursorTheme() as Promise<APIResponse<ApplyResult>>,
  applyWithOverwrite: (overwrite: boolean) =>
    ApplyCursorThemeWithOptions(overwrite) as Promise<APIResponse<ApplyResult>>,
  restoreDefaultCursor: () => RestoreDefaultCursor() as Promise<APIResponse<RestoreResult>>,
  uninstallCursorTheme: () => UninstallCursorTheme() as Promise<APIResponse<UninstallResult>>,
  setCursorSize: (size: number) => SetCursorSize(size) as Promise<APIResponse<CursorSizeResult>>,
}

export function subscribeInstallerEvents(handlers: {
  onStarted?: (ev: ProgressEvent) => void
  onProgress?: (ev: ProgressEvent) => void
  onCompleted?: (res: ApplyResult) => void
  onFailed?: (ev: ProgressEvent) => void
  onRestoreCompleted?: (res: RestoreResult) => void
  onUninstallCompleted?: (res: UninstallResult) => void
}): () => void {
  const unsubs: Array<() => void> = []
  if (handlers.onStarted) unsubs.push(EventsOn('install:started', handlers.onStarted))
  if (handlers.onProgress) unsubs.push(EventsOn('install:progress', handlers.onProgress))
  if (handlers.onCompleted) unsubs.push(EventsOn('install:completed', handlers.onCompleted))
  if (handlers.onFailed) unsubs.push(EventsOn('install:failed', handlers.onFailed))
  if (handlers.onRestoreCompleted) unsubs.push(EventsOn('restore:completed', handlers.onRestoreCompleted))
  if (handlers.onUninstallCompleted) unsubs.push(EventsOn('uninstall:completed', handlers.onUninstallCompleted))

  return () => {
    for (const off of unsubs) off()
  }
}
