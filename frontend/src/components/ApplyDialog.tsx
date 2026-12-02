import { useEffect, useState } from 'react'
import { api } from '../api'
import { formatError } from '../errors'
import { useI18n, type Key } from '../i18n'
import { slotText, type Catalog } from '../phrases'
import type { ApplyPreview, ApplyResult } from '../types'
import { ModalDialog } from './ModalDialog'

const DIRS = ['right', 'lower-right', 'bottom', 'lower-left', 'left', 'upper-left', 'top', 'upper-right']

interface Props {
  accountId: string
  phrases: number[]
  catalog: Catalog
  dotaRunning: boolean
  onClose: () => void
  onApplied: () => void
}

export function ApplyDialog({ accountId, phrases, catalog, dotaRunning, onClose, onApplied }: Props) {
  const { t, locale } = useI18n()
  const [preview, setPreview] = useState<ApplyPreview | null>(null)
  const [clear, setClear] = useState(true)
  const [result, setResult] = useState<ApplyResult | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api
      .previewApply(accountId, phrases, false)
      .then(setPreview)
      .catch((e) => setError(formatError(t, e)))
    // The preview is computed once for the layout that was on screen when the dialog opened.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const hasEmoticons = preview?.diffs.some((d) => d.oldEmoticon !== 0) ?? false
  const running = dotaRunning

  const confirm = async () => {
    setBusy(true)
    setError('')
    try {
      const res = await api.applyConfig(accountId, phrases, clear && hasEmoticons)
      setResult(res)
      onApplied()
    } catch (e) {
      setError(formatError(t, e))
    } finally {
      setBusy(false)
    }
  }

  const slotLabel = (idx: number) => `${idx < 8 ? t('wheel.1') : t('wheel.2')} · ${t(`dir.${DIRS[idx % 8]}` as Key)}`

  if (result) {
    return (
      <ModalDialog
        key="done"
        title={result.skipped ? t('apply.skippedTitle') : t('apply.done')}
        onClose={onClose}
        footer={(close) => (
          <button type="button" className="btn btn-primary" data-autofocus onClick={close}>
            {t('action.close')}
          </button>
        )}
      >
        <p>{result.skipped ? t('apply.skipped') : t('apply.doneBody')}</p>
        {result.backupId && <p className="muted mono small">{t('apply.backupId', { id: result.backupId })}</p>}
        {!result.skipped && <p className="notice">{t('apply.cloudTip')}</p>}
      </ModalDialog>
    )
  }

  return (
    <ModalDialog
      title={t('apply.title')}
      onClose={onClose}
      wide
      busy={busy}
      footer={(close) => (
        <>
          <button type="button" className="btn" data-autofocus disabled={busy} onClick={close}>
            {t('action.cancel')}
          </button>
          <button
            type="button"
            className="btn btn-primary"
            disabled={busy || !preview || preview.diffs.length === 0 || running}
            onClick={confirm}
          >
            {t('apply.confirm')}
          </button>
        </>
      )}
    >
      {preview && <p className="muted mono small break">{t('apply.intro', { path: preview.targetPath })}</p>}
      {running && <p className="notice notice-warn">{t('apply.running')}</p>}
      {error && <p className="notice notice-danger" role="alert">{error}</p>}
      {preview && preview.diffs.length === 0 && <p>{t('apply.noChanges')}</p>}
      {preview && preview.diffs.length > 0 && (
        <table className="diff">
          <thead>
            <tr>
              <th>{t('apply.slot')}</th>
              <th>{t('apply.before')}</th>
              <th aria-hidden="true" />
              <th>{t('apply.after')}</th>
            </tr>
          </thead>
          <tbody>
            {preview.diffs.map((d) => (
              <tr key={d.slot}>
                <td>
                  {slotLabel(d.slot)}
                  <div className="muted mono small">chat_wheel_phrase_{d.slot}</div>
                </td>
                <td>{slotText(d.old, catalog, locale, false)}</td>
                <td aria-hidden="true">→</td>
                <td>
                  <strong>{slotText(d.new, catalog, locale, false)}</strong>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {hasEmoticons && (
        <label className="check block">
          <input type="checkbox" checked={clear} onChange={(e) => setClear(e.target.checked)} />
          <span>
            {t('apply.clearEmoticons')}
            <span className="muted small block">{t('apply.clearEmoticonsHint')}</span>
          </span>
        </label>
      )}
      <p className="muted small">{t('apply.backupNote')}</p>
    </ModalDialog>
  )
}
