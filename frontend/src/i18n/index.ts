import { createContext, useContext } from 'react'
import { en } from './en'
import { ru } from './ru'
import { zh, type Dict, type Key } from './zh'

export type Locale = 'zh' | 'en' | 'ru'
export type { Key }

const dicts: Record<Locale, Dict> = {
  zh: zh as Dict,
  en,
  ru: { ...en, ...ru },
}

export type TFunction = (key: Key, vars?: Record<string, string | number>) => string

export function makeT(locale: Locale): TFunction {
  const dict = dicts[locale]
  return (key, vars) => {
    let s: string = dict[key]
    if (vars) {
      for (const [k, v] of Object.entries(vars)) s = s.replaceAll(`{${k}}`, String(v))
    }
    return s
  }
}

const STORAGE_KEY = 'locale'

export function loadLocale(): Locale {
  try {
    const v = localStorage.getItem(STORAGE_KEY)
    if (v === 'zh' || v === 'en' || v === 'ru') return v
  } catch {
    // storage unavailable: fall through to default
  }
  return 'zh'
}

export function saveLocale(locale: Locale) {
  try {
    localStorage.setItem(STORAGE_KEY, locale)
  } catch {
    // not persisted; still applied for this session
  }
}

export const I18nContext = createContext<{ locale: Locale; t: TFunction }>({
  locale: 'zh',
  t: makeT('zh'),
})

export function useI18n() {
  return useContext(I18nContext)
}
