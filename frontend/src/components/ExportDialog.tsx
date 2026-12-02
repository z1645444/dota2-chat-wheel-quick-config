import { useEffect, useRef, useState } from 'react'
import { api } from '../api'
import { formatError } from '../errors'
import { useI18n } from '../i18n'
import type { FallbackExport } from '../types'
import { ModalDialog } from './ModalDialog'

interface Props {
  phrases: number[]
  gameCfgAvailable: boolean
  onClose: () => void
}

export function ExportDialog({ phrases, gameCfgAvailable, onClose }: Props) {
  const { t } = useI18n()
  const [data, setData] = useState<FallbackExport | null>(null)
  const [copied, setCopied] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const copyTimerRef = useRef<number | null>(null)

  useEffect(() => {
    api
      .fallbackExport(phrases)
      .then(setData)
      .catch((e) => setError(formatError(t, e)))
    // Snapshot of the layout when the dialog opened.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(
    () => () => {
      if (copyTimerRef.current !== null) window.clearTimeout(copyTimerRef.current)
    },
    [],
  )

  const copy = async () => {
    if (!data) return
    try {
      await api.copyText(data.singleLine)
      setCopied(true)
      if (copyTimerRef.current !== null) window.clearTimeout(copyTimerRef.current)
      copyTimerRef.current = window.setTimeout(() => {
        copyTimerRef.current = null
        setCopied(false)
      }, 2000)
    } catch (e) {
      setError(formatError(t, e))
    }
  }

  const save = async (toGameDir: boolean) => {
    setError('')
    try {
      const path = await api.saveCfgFile(phrases, toGameDir)
      if (path) setMessage(t('export.saved', { path }))
    } catch (e) {
      setError(formatError(t, e))
    }
  }

  return (
    <ModalDialog
      title={t('export.title')}
      onClose={onClose}
      wide
      footer={(close) => (
        <button type="button" className="btn" data-autofocus onClick={close}>
          {t('action.close')}
        </button>
      )}
    >
      <p>{t('export.intro')}</p>
      {error && <p className="notice notice-danger" role="alert">{error}</p>}
      {data && (
        <>
          <div className="field">
            <div className="field-head">
              <label htmlFor="export-single">{t('export.single')}</label>
              <button type="button" className="btn btn-small" onClick={copy}>
                {copied ? t('action.copied') : t('action.copy')}
              </button>
            </div>
            <textarea id="export-single" className="code" readOnly rows={4} value={data.singleLine} />
          </div>
          <div className="field">
            <label htmlFor="export-cfg">{t('export.cfg')}</label>
            <textarea id="export-cfg" className="code" readOnly rows={8} value={data.cfgContent} />
          </div>
          <div className="row">
            {gameCfgAvailable && (
              <button type="button" className="btn" onClick={() => save(true)}>
                {t('export.saveGame')}
              </button>
            )}
            <button type="button" className="btn" onClick={() => save(false)}>
              {t('export.saveAs')}
            </button>
          </div>
          {message && <p className="notice" aria-live="polite">{message}</p>}
          {gameCfgAvailable && <p className="muted small">{t('export.execHint')}</p>}
        </>
      )}
    </ModalDialog>
  )
}
