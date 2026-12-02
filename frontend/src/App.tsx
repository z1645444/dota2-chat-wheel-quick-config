import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { api, errorMessage } from './api'
import { ApplyDialog } from './components/ApplyDialog'
import { BackupsDialog } from './components/BackupsDialog'
import { ConfirmDialog } from './components/ConfirmDialog'
import { ExportDialog } from './components/ExportDialog'
import { PhrasePicker } from './components/PhrasePicker'
import { PresetBar, presetLabel } from './components/PresetBar'
import { RadialWheel } from './components/RadialWheel'
import { SavePresetDialog } from './components/SavePresetDialog'
import { TopBar } from './components/TopBar'
import { formatError } from './errors'
import { I18nContext, loadLocale, makeT, saveLocale, useI18n, type Locale } from './i18n'
import { buildCatalog } from './phrases'
import { useTheme } from './theme'
import type { BootstrapData, Preset, SteamEnv, WheelConfig } from './types'

type Dialog =
  | { kind: 'apply' }
  | { kind: 'export' }
  | { kind: 'backups' }
  | { kind: 'savePreset'; name: string }
  | { kind: 'deletePreset'; name: string }
  | { kind: 'switchAccount'; id: string }
  | { kind: 'discardEnv'; action: 'pickSteam' | 'rescan' }
  | null

export default function Root() {
  const [locale, setLocale] = useState<Locale>(loadLocale)
  const value = useMemo(() => ({ locale, t: makeT(locale) }), [locale])

  useEffect(() => {
    document.documentElement.lang = locale === 'zh' ? 'zh-CN' : locale
    document.title = value.t('app.title')
  }, [locale, value])

  return (
    <I18nContext.Provider value={value}>
      <App
        onLocale={(l) => {
          saveLocale(l)
          setLocale(l)
        }}
      />
    </I18nContext.Provider>
  )
}

function App({ onLocale }: { onLocale: (l: Locale) => void }) {
  const { t } = useI18n()
  const theme = useTheme()

  const [boot, setBoot] = useState<BootstrapData | null>(null)
  const [bootError, setBootError] = useState('')
  const [env, setEnv] = useState<SteamEnv | null>(null)
  const [presets, setPresets] = useState<Preset[]>([])
  const [accountId, setAccountId] = useState('')
  const [saved, setSaved] = useState<WheelConfig | null>(null)
  const [phrases, setPhrases] = useState<number[]>([])
  const [wheel, setWheel] = useState<0 | 1>(0)
  const [selected, setSelected] = useState(0)
  const [dialog, setDialog] = useState<Dialog>(null)
  const [dotaRunning, setDotaRunning] = useState(false)
  const [toast, setToast] = useState<{ msg: string; seq: number } | null>(null)
  const [lastPreset, setLastPreset] = useState('')

  const loadSeqRef = useRef(0)
  const accountIdRef = useRef(accountId)
  accountIdRef.current = accountId

  const catalog = useMemo(() => (boot ? buildCatalog(boot.categories) : null), [boot])
  const notify = useCallback(
    (msg: string) => setToast((cur) => ({ msg, seq: (cur?.seq ?? 0) + 1 })),
    [],
  )

  useEffect(() => {
    if (!toast) return
    const id = window.setTimeout(() => setToast(null), 5000)
    return () => window.clearTimeout(id)
  }, [toast])

  const loadAccount = useCallback(
    async (id: string) => {
      const seq = ++loadSeqRef.current
      if (!id) {
        setAccountId('')
        setSaved(null)
        setPhrases([])
        return
      }
      try {
        const cfg = await api.loadAccount(id)
        if (seq !== loadSeqRef.current) return
        setAccountId(id)
        setSaved(cfg)
        setPhrases([...cfg.phrases])
        if (cfg.exists) {
          setEnv((cur) =>
            cur
              ? {
                  ...cur,
                  accounts: cur.accounts.map((a) =>
                    a.accountId === id && !a.hasDotaConfig ? { ...a, hasDotaConfig: true } : a,
                  ),
                }
              : cur,
          )
        }
      } catch (e) {
        if (seq !== loadSeqRef.current) return
        notify(formatError(t, e))
      }
    },
    [notify, t],
  )

  const adoptEnv = useCallback(
    async (next: SteamEnv) => {
      const currentId = accountIdRef.current
      const keepCurrent = !!currentId && next.accounts.some((a) => a.accountId === currentId)
      const nextId = keepCurrent ? currentId : (next.accounts[0]?.accountId ?? '')
      setEnv(next)
      if (!keepCurrent) {
        setAccountId('')
        setSaved(null)
        setPhrases([])
      }
      await loadAccount(nextId)
    },
    [loadAccount],
  )

  useEffect(() => {
    api
      .bootstrap()
      .then(async (b) => {
        setBoot(b)
        setPresets(b.presets)
        await adoptEnv(b.steam)
      })
      .catch((e) => setBootError(errorMessage(e)))
    // Runs once on startup.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    let alive = true
    const poll = () =>
      api
        .checkDotaRunning()
        .then((r) => alive && setDotaRunning(r))
        .catch(() => undefined)
    poll()
    const id = setInterval(poll, 4000)
    addEventListener('focus', poll)
    return () => {
      alive = false
      clearInterval(id)
      removeEventListener('focus', poll)
    }
  }, [])

  const changed = useMemo(
    () => (saved ? phrases.reduce((n, id, i) => n + (id !== saved.phrases[i] ? 1 : 0), 0) : 0),
    [phrases, saved],
  )
  const wheelDirty = (w: 0 | 1) =>
    !!saved && phrases.slice(w * 8, w * 8 + 8).some((id, i) => id !== saved.phrases[w * 8 + i])

  const account = env?.accounts.find((a) => a.accountId === accountId)

  const run = useCallback(
    async (fn: () => Promise<void>) => {
      try {
        await fn()
      } catch (e) {
        notify(formatError(t, e))
      }
    },
    [notify, t],
  )

  const requestAccountChange = (id: string) => {
    if (id === accountId) return
    if (changed > 0) setDialog({ kind: 'switchAccount', id })
    else void loadAccount(id)
  }

  const pickSteam = useCallback(
    () =>
      run(async () => {
        const next = await api.selectSteamDirectory()
        if (next) await adoptEnv(next)
      }),
    [adoptEnv, run],
  )

  const rescan = useCallback(
    () =>
      run(async () => {
        const next = await api.rescanSteam(env?.steamRoot ?? '')
        await adoptEnv(next)
      }),
    [adoptEnv, env?.steamRoot, run],
  )

  const requestPickSteam = () => {
    if (changed > 0) setDialog({ kind: 'discardEnv', action: 'pickSteam' })
    else void pickSteam()
  }

  const requestRescan = () => {
    if (changed > 0) setDialog({ kind: 'discardEnv', action: 'rescan' })
    else void rescan()
  }

  const assign = (idx: number, id: number) =>
    setPhrases((cur) => {
      if (cur.length !== 16 || idx < 0 || idx >= 16) return cur
      const next = [...cur]
      next[idx] = id
      return next
    })

  const swap = (a: number, b: number) =>
    setPhrases((cur) => {
      if (cur.length !== 16 || a < 0 || a >= 16 || b < 0 || b >= 16) return cur
      const next = [...cur]
      ;[next[a], next[b]] = [next[b], next[a]]
      return next
    })

  const loadPreset = (name: string) => {
    if (phrases.length !== 16) return
    const p = presets.find((x) => x.name === name)
    if (!p) return
    setPhrases([...p.phrases])
    setLastPreset(p.builtIn ? '' : p.name)
    notify(t('preset.loaded', { name: presetLabel(p, t) }))
  }

  const savePreset = async (name: string): Promise<string | null> => {
    if (phrases.length !== 16) return null
    try {
      setPresets(await api.saveUserPreset({ name, phrases, builtIn: false }))
      setLastPreset(name)
      notify(t('preset.saved', { name }))
      return null
    } catch (e) {
      return errorMessage(e).includes('reserved') ? t('preset.reserved') : formatError(t, e)
    }
  }

  const importPreset = () =>
    run(async () => {
      if (phrases.length !== 16) return
      const p = await api.importPreset()
      if (!p) return
      setPhrases([...p.phrases])
      notify(t('preset.imported', { name: p.name }))
      setDialog({ kind: 'savePreset', name: p.name })
    })

  const exportPreset = () =>
    run(async () => {
      if (phrases.length !== 16) return
      const path = await api.exportPreset({ name: t('preset.exportedName'), phrases, builtIn: false })
      if (path) notify(t('preset.exported', { path }))
    })

  if (bootError) {
    return (
      <main className="center">
        <h1>{t('app.error')}</h1>
        <p className="notice notice-danger">{bootError}</p>
      </main>
    )
  }
  if (!boot || !env || !catalog) {
    return (
      <main className="center">
        <p className="muted">{t('app.loading')}</p>
      </main>
    )
  }

  const hasAccount = !!account && !!saved
  const ready = hasAccount && phrases.length === 16
  const kb = saved?.keybinds
  const selIdx = wheel * 8 + selected
  const selId = phrases[selIdx]
  const selItem = ready ? catalog.byId.get(selId) : undefined
  const noteText = !ready
    ? t('wheel.hint')
    : selItem
      ? selItem.note || t('wheel.hint')
      : `${t('wheel.custom', { id: selId })} · ${t('wheel.customHint')}`

  return (
    <div className="app">
      <TopBar
        accounts={env.accounts}
        accountId={accountId}
        steamRoot={env.steamRoot}
        changedCount={changed}
        applyDisabled={!ready || changed === 0}
        theme={theme.choice}
        systemDark={theme.systemDark}
        onAccountChange={requestAccountChange}
        onPickSteam={requestPickSteam}
        onRescan={requestRescan}
        onTheme={theme.setChoice}
        onLocale={onLocale}
        onApply={() => setDialog({ kind: 'apply' })}
      />

      {dotaRunning && (
        <div className="banner banner-warn" role="status">
          {t('dota.running')}
        </div>
      )}

      {!env.steamRoot || env.accounts.length === 0 ? (
        <main className="center">
          <h1>{t('steam.notFoundTitle')}</h1>
          <p className="muted">{env.steamRoot ? t('steam.noAccountsBody') : t('steam.notFoundBody')}</p>
          <button type="button" className="btn btn-primary" onClick={() => void pickSteam()}>
            {t('steam.pick')}
          </button>
        </main>
      ) : (
        <main className="main">
          <section className="panel wheel-panel">
            <div className="panel-head">
              <div className="segmented" role="group" aria-label={t('wheel.switchAria')}>
                {([0, 1] as const).map((w) => (
                  <button key={w} type="button" aria-pressed={wheel === w} onClick={() => setWheel(w)}>
                    {t(w === 0 ? 'wheel.1' : 'wheel.2')}
                    {wheelDirty(w) && <span className="dot" role="img" aria-label={t('wheel.unsaved')} />}
                  </button>
                ))}
              </div>
              <PresetBar
                presets={presets}
                disabled={!ready}
                canDelete={!!lastPreset && presets.some((p) => !p.builtIn && p.name === lastPreset)}
                onLoad={loadPreset}
                onSave={() => setDialog({ kind: 'savePreset', name: lastPreset })}
                onImport={importPreset}
                onExport={exportPreset}
                onDelete={() => setDialog({ kind: 'deletePreset', name: lastPreset })}
              />
            </div>

            {saved && !saved.exists && <p className="notice">{t('steam.noConfigNotice')}</p>}

            <div className="wheel-stage">
              {ready && saved && (
                <RadialWheel
                  wheel={wheel}
                  phrases={phrases}
                  savedPhrases={saved.phrases}
                  emoticons={saved.emoticons}
                  selected={selected}
                  catalog={catalog}
                  onSelect={setSelected}
                  onSwap={swap}
                />
              )}
            </div>
            <p className="wheel-note muted small" title={noteText}>
              {noteText}
            </p>

            <div className="wheel-foot">
              <div className="keys" title={t('keys.readonly')}>
                <span className="key-pill">
                  {t('keys.wheel1')}: <b>{kb?.chatWheel || t('keys.default')}</b>
                </span>
                <span className={kb?.chatWheel2 ? 'key-pill' : 'key-pill key-pill-warn'} title={kb?.chatWheel2 ? undefined : t('keys.unsetHint')}>
                  {t('keys.wheel2')}: <b>{kb?.chatWheel2 || t('keys.unset')}</b>
                </span>
              </div>
              <div className="row">
                <button type="button" className="btn btn-small" disabled={!ready || changed === 0} onClick={() => saved && setPhrases([...saved.phrases])}>
                  {t('action.revert')}
                </button>
                <button type="button" className="btn btn-small" disabled={!hasAccount} onClick={() => setDialog({ kind: 'backups' })}>
                  {t('action.backups')}
                </button>
                <button type="button" className="btn btn-small" disabled={!ready} onClick={() => setDialog({ kind: 'export' })}>
                  {t('action.export')}
                </button>
                <button type="button" className="btn btn-small" disabled={!hasAccount} onClick={() => run(() => api.openConfigFolder(accountId))}>
                  {t('action.folder')}
                </button>
              </div>
            </div>
          </section>

          <PhrasePicker
            catalog={catalog}
            phrases={phrases}
            selectedIndex={selIdx}
            pings={boot.altClickPings}
            onPick={(id) => assign(selIdx, id)}
          />
        </main>
      )}

      <footer className="footer">
        <span className="muted small" aria-live="polite">
          {toast?.msg || t('footer.trust')}
        </span>
        <span className="muted small mono">v{boot.version}</span>
      </footer>

      {dialog?.kind === 'apply' && (
        <ApplyDialog
          accountId={accountId}
          phrases={phrases}
          catalog={catalog}
          dotaRunning={dotaRunning}
          onClose={() => setDialog(null)}
          onApplied={() => void loadAccount(accountId)}
        />
      )}
      {dialog?.kind === 'export' && (
        <ExportDialog phrases={phrases} gameCfgAvailable={env.gameCfgAvailable} onClose={() => setDialog(null)} />
      )}
      {dialog?.kind === 'backups' && (
        <BackupsDialog
          accountId={accountId}
          backupDir={boot.backupDir}
          onClose={() => setDialog(null)}
          onRestored={() => void loadAccount(accountId)}
        />
      )}
      {dialog?.kind === 'savePreset' && (
        <SavePresetDialog initialName={dialog.name} onSave={savePreset} onClose={() => setDialog(null)} />
      )}
      {dialog?.kind === 'deletePreset' && (
        <ConfirmDialog
          title={t('preset.delete')}
          body={t('preset.deleteConfirm', { name: dialog.name })}
          confirmLabel={t('action.delete')}
          danger
          onConfirm={() =>
            run(async () => {
              setPresets(await api.deleteUserPreset(dialog.name))
              setLastPreset('')
              notify(t('preset.deleted', { name: dialog.name }))
            })
          }
          onClose={() => setDialog(null)}
        />
      )}
      {dialog?.kind === 'switchAccount' && (
        <ConfirmDialog
          title={t('confirm.discardTitle')}
          body={t('confirm.discardBody')}
          confirmLabel={t('confirm.discard')}
          onConfirm={() => void loadAccount(dialog.id)}
          onClose={() => setDialog(null)}
        />
      )}
      {dialog?.kind === 'discardEnv' && (
        <ConfirmDialog
          title={t('confirm.discardTitle')}
          body={t('confirm.discardEnvBody')}
          confirmLabel={t('confirm.discardContinue')}
          onConfirm={() => void (dialog.action === 'pickSteam' ? pickSteam() : rescan())}
          onClose={() => setDialog(null)}
        />
      )}
    </div>
  )
}
