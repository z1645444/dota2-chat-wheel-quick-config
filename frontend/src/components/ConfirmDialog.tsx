import { useI18n } from '../i18n'
import { ModalDialog } from './ModalDialog'

interface Props {
  title: string
  body: string
  confirmLabel: string
  danger?: boolean
  onConfirm: () => void
  onClose: () => void
}

// The safe action (Cancel) gets initial focus, as for any destructive confirmation.
export function ConfirmDialog({ title, body, confirmLabel, danger, onConfirm, onClose }: Props) {
  const { t } = useI18n()
  return (
    <ModalDialog
      title={title}
      onClose={onClose}
      footer={(close) => (
        <>
          <button type="button" className="btn" data-autofocus onClick={close}>
            {t('action.cancel')}
          </button>
          <button
            type="button"
            className={danger ? 'btn btn-danger' : 'btn btn-primary'}
            onClick={() => {
              onConfirm()
              close()
            }}
          >
            {confirmLabel}
          </button>
        </>
      )}
    >
      <p>{body}</p>
    </ModalDialog>
  )
}
