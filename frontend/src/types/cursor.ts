export interface APIResponse<T> {
  success: boolean
  message: string
  data: T
}

export interface SystemInfo {
  osName: string
  osBuild: number
  isWindows1011: boolean
  architecture: string
  hasWriteAccess: boolean
  webView2Available: boolean
  webView2Version: string
  resourcesReady: boolean
  themeInstalled: boolean
  themeActive: boolean
  installDir: string
  missingFiles: string[]
  conflictFiles: string[]
}

export interface CursorSlot {
  key: string
  displayName: string
  description: string
  fileName: string
  isAnimated: boolean
}

export interface ThemeInfo {
  name: string
  schemeName: string
  author: string
  sourceRepo: string
  license: string
  totalSlots: number
  slots: CursorSlot[]
  installDir: string
  previewData?: string
}

export interface InstallStatus {
  schemeRegistered: boolean
  isActive: boolean
  currentSchemeName: string
  cursorBaseSize: number
  resourcesReady: boolean
  hasBackup: boolean
  targetDir: string
  missingFiles: string[]
  conflictFiles: string[]
  verifiedSlots: number
  totalSlots: number
}

export interface CursorSizeResult {
  size: number
  applied: boolean
  backupCreated: boolean
}

export interface ProgressEvent {
  step: number
  totalSteps: number
  percent: number
  stage: string
  message: string
  isError?: boolean
}

export interface ApplyResult {
  applied: boolean
  schemeName: string
  targetDir: string
  verifiedSlots: number
  totalSlots: number
  conflictFiles: string[]
  skippedFiles: string[]
  backupCreated: boolean
  refreshed: boolean
  warnings: string[]
}

export interface RestoreResult {
  restored: boolean
  usedBackup: boolean
  schemeName: string
  refreshed: boolean
  verified: boolean
  warnings: string[]
}

export interface UninstallResult {
  uninstalled: boolean
  restoredFirst: boolean
  schemeRemoved: boolean
  removedFiles: string[]
  preservedFiles: string[]
  warnings: string[]
}
