import { errorMessage } from './api'
import type { TFunction } from './i18n'

export function formatError(t: TFunction, err: unknown): string {
  const msg = errorMessage(err)
  if (msg === 'DOTA_RUNNING') return t('error.DOTA_RUNNING')
  return t('error.generic', { msg })
}
