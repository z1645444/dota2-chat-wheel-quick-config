import { useCallback, useEffect, useState } from 'react'

export type ThemeChoice = 'system' | 'light' | 'dark'

const KEY = 'color-scheme'

function meta(): HTMLMetaElement | null {
  return document.querySelector('meta[name="color-scheme"]')
}

function readStored(): ThemeChoice {
  try {
    const v = localStorage.getItem(KEY)
    if (v === 'light' || v === 'dark') return v
  } catch {
    // storage unavailable: follow the system
  }
  return 'system'
}

function applyChoice(choice: ThemeChoice) {
  const m = meta()
  if (m) m.content = choice === 'system' ? 'light dark' : choice
  if (choice === 'system') delete document.documentElement.dataset.theme
  else document.documentElement.dataset.theme = choice
}

/**
 * Three-state color scheme: system (no stored value), light, dark. The override
 * lives in <meta name="color-scheme"> and html[data-theme] so both light-dark()
 * engines and older WebKitGTK engines reflect it.
 */
export function useTheme() {
  const [choice, setChoice] = useState<ThemeChoice>(readStored)
  const [systemDark, setSystemDark] = useState(() => matchMedia('(prefers-color-scheme: dark)').matches)

  useEffect(() => {
    applyChoice(choice)
  }, [choice])

  useEffect(() => {
    const mq = matchMedia('(prefers-color-scheme: dark)')
    const onChange = (e: MediaQueryListEvent) => setSystemDark(e.matches)
    mq.addEventListener('change', onChange)
    return () => mq.removeEventListener('change', onChange)
  }, [])

  // Keep multiple windows/tabs in sync.
  useEffect(() => {
    const onStorage = (e: StorageEvent) => {
      if (e.key !== KEY && e.key !== null) return
      const next = readStored()
      applyChoice(next)
      setChoice(next)
    }
    addEventListener('storage', onStorage)
    return () => removeEventListener('storage', onStorage)
  }, [])

  const update = useCallback((next: ThemeChoice) => {
    try {
      if (next === 'system') localStorage.removeItem(KEY)
      else localStorage.setItem(KEY, next)
    } catch {
      // not persisted; still applied for this session
    }
    applyChoice(next)
    setChoice(next)
  }, [])

  return { choice, setChoice: update, systemDark }
}
