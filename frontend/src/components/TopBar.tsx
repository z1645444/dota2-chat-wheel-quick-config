import { useI18n, type Locale } from '../i18n'
import type { ThemeChoice } from '../theme'
import type { Account } from '../types'

interface Props {
  accounts: Account[]
  accountId: string
  steamRoot: string
  changedCount: number
  applyDisabled: boolean
  theme: ThemeChoice
  systemDark: boolean
  onAccountChange: (id: string) => void
  onPickSteam: () => void
  onRescan: () => void
  onTheme: (t: ThemeChoice) => void
  onLocale: (l: Locale) => void
  onApply: () => void
}

export function TopBar(p: Props) {
  const { t, locale } = useI18n()
  const scheme = p.systemDark ? t('theme.schemeDark') : t('theme.schemeLight')

  return (
    <header className="topbar">
      <div className="brand">
        <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
          <circle cx="12" cy="12" r="10" fill="none" stroke="currentColor" strokeWidth="2.4" strokeDasharray="5.2 2.4" />
          <circle cx="12" cy="12" r="3" fill="currentColor" />
        </svg>
        <span className="brand-name">{t('app.title')}</span>
      </div>

      <div className="topbar-group">
        <label className="visually-hidden" htmlFor="account">
          {t('account.label')}
        </label>
        <select
          id="account"
          className="select"
          value={p.accountId}
          disabled={p.accounts.length === 0}
          onChange={(e) => p.onAccountChange(e.target.value)}
        >
          {p.accounts.length === 0 && <option value="">{t('account.none')}</option>}
          {p.accounts.map((a) => (
            <option key={a.accountId} value={a.accountId}>
              {a.personaName} ({a.accountId}){a.hasDotaConfig ? '' : ` ${t('account.noConfig')}`}
            </option>
          ))}
        </select>
        <button type="button" className="btn" onClick={p.onPickSteam} title={p.steamRoot}>
          {t('steam.pick')}
        </button>
        <button type="button" className="btn btn-icon" onClick={p.onRescan} title={t('steam.rescan')} aria-label={t('steam.rescan')}>
          <svg viewBox="0 0 16 16" width="15" height="15" aria-hidden="true">
            <path
              d="M13.5 8a5.5 5.5 0 1 1-1.8-4.07M13.5 2.5v3h-3"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.6"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        </button>
      </div>

      <div className="spacer" />

      <div className="topbar-group">
        <div className="segmented" role="group" aria-label={t('lang.label')}>
          <button type="button" aria-pressed={locale === 'zh'} onClick={() => p.onLocale('zh')}>
            中文
          </button>
          <button type="button" aria-pressed={locale === 'en'} onClick={() => p.onLocale('en')}>
            EN
          </button>
        </div>
        <label className="visually-hidden" htmlFor="theme">
          {t('theme.label')}
        </label>
        <select id="theme" className="select select-compact" value={p.theme} onChange={(e) => p.onTheme(e.target.value as ThemeChoice)}>
          <option value="system">{t('theme.system', { scheme })}</option>
          <option value="light">{t('theme.light')}</option>
          <option value="dark">{t('theme.dark')}</option>
        </select>
        <button type="button" className="btn btn-primary" disabled={p.applyDisabled} onClick={p.onApply}>
          {p.changedCount > 0 ? t('action.applyN', { n: p.changedCount }) : t('action.apply')}
        </button>
      </div>
    </header>
  )
}
