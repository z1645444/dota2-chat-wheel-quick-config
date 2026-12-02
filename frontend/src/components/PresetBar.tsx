import { useI18n } from '../i18n'
import type { Preset } from '../types'

interface Props {
  presets: Preset[]
  disabled?: boolean
  canDelete: boolean
  onLoad: (name: string) => void
  onSave: () => void
  onImport: () => void
  onExport: () => void
  onDelete: () => void
}

export function presetLabel(p: Preset, t: ReturnType<typeof useI18n>['t']): string {
  if (!p.builtIn) return p.name
  return p.name === 'recommended' ? t('preset.recommended') : t('preset.default')
}

export function PresetBar({ presets, disabled = false, canDelete, onLoad, onSave, onImport, onExport, onDelete }: Props) {
  const { t } = useI18n()
  const builtIn = presets.filter((p) => p.builtIn)
  const user = presets.filter((p) => !p.builtIn)

  return (
    <div className="presetbar">
      <label className="visually-hidden" htmlFor="preset">
        {t('preset.load')}
      </label>
      <select
        id="preset"
        className="select select-compact"
        disabled={disabled}
        value=""
        onChange={(e) => e.target.value && onLoad(e.target.value)}
      >
        <option value="">{t('preset.load')}</option>
        <optgroup label={t('preset.groupBuiltIn')}>
          {builtIn.map((p) => (
            <option key={p.name} value={p.name}>
              {presetLabel(p, t)}
            </option>
          ))}
        </optgroup>
        {user.length > 0 && (
          <optgroup label={t('preset.groupUser')}>
            {user.map((p) => (
              <option key={p.name} value={p.name}>
                {p.name}
              </option>
            ))}
          </optgroup>
        )}
      </select>
      <button type="button" className="btn btn-small" disabled={disabled} onClick={onSave}>
        {t('preset.save')}
      </button>
      <button type="button" className="btn btn-small" disabled={disabled} onClick={onImport}>
        {t('preset.import')}
      </button>
      <button type="button" className="btn btn-small" disabled={disabled} onClick={onExport}>
        {t('preset.export')}
      </button>
      {canDelete && (
        <button type="button" className="btn btn-small btn-danger-ghost" disabled={disabled} onClick={onDelete}>
          {t('preset.delete')}
        </button>
      )}
    </div>
  )
}
