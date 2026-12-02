import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import { formatError } from '../errors'
import { useI18n } from '../i18n'
import type { BackupEntry } from '../types'
import { ModalDialog } from './ModalDialog'

interface Props {
  accountId: string
  backupDir: string
  onClose: () => void
  onRestored: () => void
}

export function BackupsDialog({ accountId, backupDir, onClose, onRestored }: Props) {
  const { t, locale } = useI18n()
  const [items, setItems] = useState<BackupEntry[] | null>(null)
  const [confirming, setConfirming] = useState('')
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    api
      .listBackups(accountId)
      .then(setItems)
      .catch((e) => setError(formatError(t, e)))
  }, [accountId, t])

  useEffect(load, [load])

  const restore = async (id: string) => {
    if (busy) return
    setBusy(true)
    setError('')
    try {
      await api.restoreBackup(accountId, id)
      setMessage(t('backup.restored'))
      setConfirming('')
      onRestored()
      load()
    } catch (e) {
      setError(formatError(t, e))
    } finally {
      setBusy(false)
    }
  }

  const fmt = (iso: string) =>
    new Date(iso).toLocaleString(locale === 'zh' ? 'zh-CN' : locale === 'ru' ? 'ru-RU' : 'en-US')

  return (
    <ModalDialog
      title={t('backup.title')}
      onClose={onClose}
      busy={busy}
      footer={(close) => (
        <button type="button" className="btn" data-autofocus disabled={busy} onClick={close}>
          {t('action.close')}
        </button>
      )}
    >
      <p className="muted small break">{t('backup.dir', { dir: backupDir })}</p>
      <p className="muted small">{t('backup.restoreNote')}</p>
      {error && <p className="notice notice-danger" role="alert">{error}</p>}
      {message && <p className="notice" aria-live="polite">{message}</p>}
      {items && items.length === 0 && <p>{t('backup.empty')}</p>}
      {items && items.length > 0 && (
        <ul className="backup-list">
          {items.map((b) => (
            <li key={b.id}>
              <span>
                {fmt(b.time)}
                <span className="muted mono small block">{b.id}</span>
              </span>
              {confirming === b.id ? (
                <button type="button" className="btn btn-small btn-primary" disabled={busy} onClick={() => restore(b.id)}>
                  {t('action.confirmRestore')}
                </button>
              ) : (
                <button type="button" className="btn btn-small" disabled={busy} onClick={() => setConfirming(b.id)}>
                  {t('action.restore')}
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </ModalDialog>
  )
}
