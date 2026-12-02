import { useState, type FormEvent } from 'react'
import { useI18n } from '../i18n'
import { ModalDialog } from './ModalDialog'

interface Props {
  initialName: string
  onSave: (name: string) => Promise<string | null> // resolves to an error message, or null on success
  onClose: () => void
}

export function SavePresetDialog({ initialName, onSave, onClose }: Props) {
  const { t } = useI18n()
  const [name, setName] = useState(initialName)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (busy || !name.trim()) return
    setError('')
    setBusy(true)
    const err = await onSave(name.trim())
    setBusy(false)
    if (err) setError(err)
    else onClose()
  }

  return (
    <ModalDialog title={t('preset.save')} onClose={onClose} busy={busy}>
      {(close) => (
        <form onSubmit={submit} className="stack">
          <div className="field">
            <label htmlFor="preset-name">{t('preset.nameLabel')}</label>
            <input
              id="preset-name"
              className="input"
              maxLength={64}
              placeholder={t('preset.namePlaceholder')}
              value={name}
              data-autofocus
              onChange={(e) => setName(e.target.value)}
            />
          </div>
          {error && <p className="notice notice-danger" role="alert">{error}</p>}
          <div className="row row-end">
            <button type="button" className="btn" disabled={busy} onClick={close}>
              {t('action.cancel')}
            </button>
            <button type="submit" className="btn btn-primary" disabled={busy || !name.trim()}>
              {t('action.save')}
            </button>
          </div>
        </form>
      )}
    </ModalDialog>
  )
}
