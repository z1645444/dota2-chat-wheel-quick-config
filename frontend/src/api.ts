// Typed facade over the generated Wails bindings. The bindings type fixed-size
// arrays as `any`, so every call is narrowed to the plain shapes in ./types.
import * as App from '../wailsjs/go/main/App'
import type {
  ApplyPreview,
  ApplyResult,
  BackupEntry,
  BootstrapData,
  FallbackExport,
  Preset,
  SteamEnv,
  WheelConfig,
} from './types'

const cast = <T>(p: Promise<unknown>) => p as Promise<T>

export const api = {
  bootstrap: () => cast<BootstrapData>(App.Bootstrap()),
  selectSteamDirectory: () => cast<SteamEnv | null>(App.SelectSteamDirectory()),
  rescanSteam: (root = '') => cast<SteamEnv>(App.RescanSteam(root)),
  loadAccount: (id: string) => cast<WheelConfig>(App.LoadAccount(id)),
  checkDotaRunning: () => App.CheckDotaRunning(),
  previewApply: (id: string, phrases: number[], clear: boolean) =>
    cast<ApplyPreview>(App.PreviewApply(id, phrases, clear)),
  applyConfig: (id: string, phrases: number[], clear: boolean) =>
    cast<ApplyResult>(App.ApplyConfig(id, phrases, clear)),
  listBackups: (id: string) => cast<BackupEntry[]>(App.ListBackups(id)),
  restoreBackup: (id: string, backupId: string) => cast<WheelConfig>(App.RestoreBackup(id, backupId)),
  fallbackExport: (phrases: number[]) => cast<FallbackExport>(App.GetFallbackExport(phrases)),
  saveCfgFile: (phrases: number[], toGameDir: boolean) => App.SaveCfgFile(phrases, toGameDir),
  copyText: (text: string) => App.CopyText(text),
  saveUserPreset: (p: Preset) => cast<Preset[]>(App.SaveUserPreset(p as never)),
  deleteUserPreset: (name: string) => cast<Preset[]>(App.DeleteUserPreset(name)),
  exportPreset: (p: Preset) => App.ExportPresetToFile(p as never),
  importPreset: () => cast<Preset | null>(App.ImportPresetFromFile()),
  openConfigFolder: (id: string) => App.OpenConfigFolder(id),
}

// Wails rejects with the Go error message as a plain string.
export function errorMessage(err: unknown): string {
  if (typeof err === 'string') return err
  if (err instanceof Error) return err.message
  return String(err)
}
