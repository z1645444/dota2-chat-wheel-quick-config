import { useMemo, useState } from 'react'
import { useI18n, type Key } from '../i18n'
import { categoryName, matches, phraseText, secondaryText, type Catalog } from '../phrases'
import type { AltClickPing } from '../types'

interface Props {
  catalog: Catalog
  phrases: number[] // all 16 slots
  selectedIndex: number // 0..15
  pings: AltClickPing[]
  onPick: (id: number) => void
}

const DIRS = ['right', 'lower-right', 'bottom', 'lower-left', 'left', 'upper-left', 'top', 'upper-right']

export function PhrasePicker({ catalog, phrases, selectedIndex, pings, onPick }: Props) {
  const { t, locale } = useI18n()
  const [query, setQuery] = useState('')
  const [category, setCategory] = useState('all')
  const [showLegacy, setShowLegacy] = useState(false)

  const q = query.trim().toLowerCase()
  const currentId = phrases[selectedIndex]

  const bound = useMemo(() => {
    const m = new Map<number, number[]>()
    phrases.forEach((id, idx) => m.set(id, [...(m.get(id) ?? []), idx]))
    return m
  }, [phrases])

  const groups = useMemo(
    () =>
      catalog.categories
        .filter((c) => category === 'all' || c.id === category)
        .map((c) => ({
          cat: c,
          items: c.items.filter((it) => (showLegacy || !it.legacy) && matches(it, c, q)),
        }))
        .filter((g) => g.items.length > 0),
    [catalog, category, showLegacy, q],
  )

  const slotTag = (idx: number) => `${idx < 8 ? 'W1' : 'W2'}·${t(`dir.${DIRS[idx % 8]}` as Key)}`

  return (
    <section className="picker" aria-label={t('picker.search')}>
      <div className="picker-head">
        <input
          type="search"
          className="input"
          placeholder={t('picker.search')}
          aria-label={t('picker.search')}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <div className="pills" role="group" aria-label={t('picker.categoriesAria')}>
          <button
            type="button"
            className="pill"
            aria-pressed={category === 'all'}
            onClick={() => setCategory('all')}
          >
            {t('picker.all')}
          </button>
          {catalog.categories.map((c) => (
            <button
              key={c.id}
              type="button"
              className="pill"
              aria-pressed={category === c.id}
              onClick={() => setCategory(c.id)}
            >
              {categoryName(c, locale)}
            </button>
          ))}
        </div>
      </div>

      <div className="picker-list scroller">
        {groups.length === 0 && <p className="muted pad">{t('picker.empty')}</p>}
        {groups.map(({ cat, items }) => (
          <div key={cat.id} className="group">
            {category === 'all' && <h2 className="group-title">{categoryName(cat, locale)}</h2>}
            <ul>
              {items.map((it) => {
                const slots = bound.get(it.id) ?? []
                const active = it.id === currentId
                return (
                  <li key={it.id}>
                    <button
                      type="button"
                      className={active ? 'phrase is-active' : 'phrase'}
                      aria-pressed={active}
                      onClick={() => onPick(it.id)}
                    >
                      <span className="phrase-main">
                        <span className="phrase-text">{phraseText(it, locale)}</span>
                        <span className="phrase-sub">{secondaryText(it, locale)}</span>
                      </span>
                      <span className="phrase-meta">
                        {it.legacy && <span className="badge badge-warn">{t('picker.legacyBadge')}</span>}
                        {slots.map((idx) => (
                          <span key={idx} className="badge" title={t('picker.assigned')}>
                            {slotTag(idx)}
                          </span>
                        ))}
                        <span className="phrase-id mono">#{it.id}</span>
                      </span>
                    </button>
                  </li>
                )
              })}
            </ul>
          </div>
        ))}
      </div>

      <div className="picker-foot">
        <label className="check">
          <input type="checkbox" checked={showLegacy} onChange={(e) => setShowLegacy(e.target.checked)} />
          <span>{t('picker.legacy')}</span>
        </label>
        <details className="pings">
          <summary>{t('picker.pings')}</summary>
          <p className="muted">{t('picker.pingsHint')}</p>
          <ul>
            {pings.map((p) => (
              <li key={p.key}>
                <strong>{t(`ping.${p.key}` as Key)}</strong>
                <span className="muted"> — {t(`ping.${p.key}.how` as Key)}</span>
              </li>
            ))}
          </ul>
        </details>
      </div>
    </section>
  )
}
