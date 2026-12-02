import { createContext, useCallback, useContext, useId, useLayoutEffect, useRef, type ReactNode } from 'react'
import { useI18n } from '../i18n'

const DialogCloseContext = createContext<() => void>(() => {})

export function useDialogClose() {
  return useContext(DialogCloseContext)
}

interface Props {
  title: string
  onClose: () => void
  children: ReactNode | ((close: () => void) => ReactNode)
  footer?: ReactNode | ((close: () => void) => ReactNode)
  wide?: boolean
  busy?: boolean
}

// Native modal <dialog>: the browser provides focus containment, inert page,
// Esc dismissal and focus return. Mounting the component opens it.
export function ModalDialog({ title, onClose, children, footer, wide, busy = false }: Props) {
  const { t } = useI18n()
  const ref = useRef<HTMLDialogElement>(null)
  const titleId = useId()
  const onCloseRef = useRef(onClose)
  onCloseRef.current = onClose
  const busyRef = useRef(busy)
  busyRef.current = busy

  const requestClose = useCallback(() => {
    if (!busyRef.current) ref.current?.close()
  }, [])

  useLayoutEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (!dialog.open) dialog.showModal()
    // React's autoFocus runs before showModal(), so focus the marked control here.
    dialog.querySelector<HTMLElement>('[data-autofocus]')?.focus()

    const handleClose = () => {
      // Ignore queued close events (e.g. StrictMode remount) if already re-opened.
      if (dialog.open) return
      dialog.returnValue = '' // Esc sets no value; avoid leaking a stale one
      onCloseRef.current()
    }
    const handleCancel = (e: Event) => {
      if (busyRef.current) e.preventDefault()
    }
    dialog.addEventListener('close', handleClose)
    dialog.addEventListener('cancel', handleCancel)

    // closedby="any" is not supported everywhere (Safari/WKWebView): emulate
    // light dismiss, requiring press and release outside the dialog box.
    const cleanup: Array<() => void> = []
    if (!('closedBy' in HTMLDialogElement.prototype)) {
      const outside = (e: PointerEvent) => {
        const r = dialog.getBoundingClientRect()
        return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom
      }
      let pressedOutside = false
      const down = (e: PointerEvent) => {
        if (e.button !== 0 || busyRef.current) {
          pressedOutside = false
          return
        }
        pressedOutside = outside(e)
      }
      const up = (e: PointerEvent) => {
        const wasPressedOutside = pressedOutside
        pressedOutside = false
        if (wasPressedOutside && !busyRef.current && outside(e)) dialog.close()
      }
      dialog.addEventListener('pointerdown', down)
      dialog.addEventListener('pointerup', up)
      cleanup.push(
        () => dialog.removeEventListener('pointerdown', down),
        () => dialog.removeEventListener('pointerup', up),
      )
    }

    return () => {
      dialog.removeEventListener('close', handleClose)
      dialog.removeEventListener('cancel', handleCancel)
      cleanup.forEach((fn) => fn())
      if (dialog.open) dialog.close()
    }
  }, [])

  return (
    <DialogCloseContext.Provider value={requestClose}>
      <dialog
        ref={ref}
        className={wide ? 'dialog dialog-wide' : 'dialog'}
        aria-labelledby={titleId}
        {...({ closedby: busy ? 'none' : 'any' } as object)}
      >
        <div className="dialog-inner">
          <header className="dialog-head">
            <h1 id={titleId}>{title}</h1>
            <button
              type="button"
              className="btn btn-icon btn-ghost"
              aria-label={t('action.close')}
              disabled={busy}
              onClick={requestClose}
            >
              <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
                <path d="M3 3l10 10M13 3L3 13" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" fill="none" />
              </svg>
            </button>
          </header>
          <div className="dialog-body scroller">{typeof children === 'function' ? children(requestClose) : children}</div>
          {footer && <footer className="dialog-foot">{typeof footer === 'function' ? footer(requestClose) : footer}</footer>}
        </div>
      </dialog>
    </DialogCloseContext.Provider>
  )
}
