export interface PhraseItem {
  id: number
  categoryId: string
  phrase: string
  phraseZh: string
  labelZh: string
  phraseRu?: string | null
  labelRu?: string | null
  note?: string
  legacy: boolean
}

export interface Category {
  id: string
  name: string
  nameZh: string
  nameRu?: string | null
  items: PhraseItem[]
}

export interface AltClickPing {
  key: string
  label: string
  how: string
}

export interface Preset {
  name: string
  phrases: number[]
  builtIn: boolean
}

export interface Account {
  accountId: string
  steamId64: string
  personaName: string
  accountName: string
  mostRecent: boolean
  timestamp: number
  hasDotaConfig: boolean
  localConvarsPath: string
  remoteConvarsPath: string
  keybindsPath: string
  configDir: string
}

export interface SteamEnv {
  steamRoot: string
  detectedRoots: string[]
  accounts: Account[]
  gameCfgDir: string
  gameCfgAvailable: boolean
}

export interface BootstrapData {
  version: string
  categories: Category[]
  directions: string[]
  altClickPings: AltClickPing[]
  presets: Preset[]
  steam: SteamEnv
  backupDir: string
}

export interface Keybinds {
  chatWheel: string
  chatWheel2: string
  heroChatWheel: string
}

export interface WheelConfig {
  phrases: number[]
  emoticons: number[]
  keybinds: Keybinds
  exists: boolean
}

export interface SlotDiff {
  slot: number
  old: number
  new: number
  oldEmoticon: number
  clearEmoticon: boolean
}

export interface ApplyPreview {
  diffs: SlotDiff[]
  dotaRunning: boolean
  targetPath: string
}

export interface ApplyResult {
  skipped: boolean
  changed: SlotDiff[]
  backupId: string
  targetPath: string
}

export interface BackupEntry {
  id: string
  time: string
  size: number
}

export interface FallbackExport {
  singleLine: string
  multiLine: string
  cfgContent: string
}
