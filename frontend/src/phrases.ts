import type { Locale } from './i18n'
import type { Category, PhraseItem } from './types'

export type Catalog = {
  categories: Category[]
  byId: Map<number, PhraseItem>
}

export function buildCatalog(categories: Category[]): Catalog {
  const byId = new Map<number, PhraseItem>()
  for (const c of categories) for (const it of c.items) byId.set(it.id, it)
  return { categories, byId }
}

/** Full phrase text, as shown in the game's settings list and in chat. */
export function phraseText(it: PhraseItem, locale: Locale): string {
  if (locale === 'zh') return it.phraseZh
  if (locale === 'ru') return it.phraseRu || it.phrase
  return it.phrase
}

/** Short text shown on the radial wheel. */
export function labelText(it: PhraseItem, locale: Locale): string {
  if (locale === 'zh') return it.labelZh
  if (locale === 'ru') return it.labelRu || it.phrase
  return it.phrase
}

/** The other language, shown as secondary text. */
export function secondaryText(it: PhraseItem, locale: Locale): string {
  return locale === 'en' ? it.phraseZh : it.phrase
}

export function categoryName(c: Category, locale: Locale): string {
  if (locale === 'zh') return c.nameZh
  if (locale === 'ru') return c.nameRu || c.name
  return c.name
}

/** Text for a slot whose phrase may be missing from the free catalog. */
export function slotText(id: number, catalog: Catalog, locale: Locale, short: boolean): string {
  const it = catalog.byId.get(id)
  if (!it) return `#${id}`
  return short ? labelText(it, locale) : phraseText(it, locale)
}

const isWide = (ch: string) => /[\u2e80-\u9fff\uff00-\uffef\u3000-\u303f]/.test(ch)
const width = (s: string) => [...s].reduce((n, ch) => n + (isWide(ch) ? 2 : 1), 0)
const isOrphanPunct = (s: string) => /^[？?！!。.,，、：:；;）)」』”’…]+$/.test(s)

/** Greedy wrap into at most maxLines lines of maxUnits width (CJK = 2 units). */
export function wrapLabel(text: string, maxUnits = 14, maxLines = 2): string[] {
  const rawTokens =
    text.match(/[\u2e80-\u9fff\uff00-\uffef\u3000-\u303f]|[^\s\u2e80-\u9fff\uff00-\uffef\u3000-\u303f]+|\s+/g) ?? []
  const tokens: string[] = []
  for (const tok of rawTokens) {
    if (/^\s+$/.test(tok) || width(tok) <= maxUnits) {
      tokens.push(tok)
      continue
    }
    let chunk = ''
    for (const ch of tok) {
      if (width(chunk) + width(ch) > maxUnits && chunk) {
        tokens.push(chunk)
        chunk = ch
      } else {
        chunk += ch
      }
    }
    if (chunk) tokens.push(chunk)
  }

  const lines: string[] = []
  let cur = ''
  let pendingSpace = false
  const push = () => {
    if (cur) lines.push(cur.trimEnd())
    cur = ''
    pendingSpace = false
  }
  for (const tok of tokens) {
    if (/^\s+$/.test(tok)) {
      if (cur) pendingSpace = true
      continue
    }
    const sep = cur && pendingSpace ? ' ' : ''
    if (cur && width(cur) + width(sep) + width(tok) > maxUnits) {
      push()
      cur = tok
    } else {
      cur += sep + tok
    }
    pendingSpace = false
  }
  push()

  for (let i = 1; i < lines.length; i++) {
    if (!isOrphanPunct(lines[i])) continue
    const prevChars = [...lines[i - 1]]
    if (prevChars.length <= 1) continue
    const pull = prevChars.pop()!
    const combined = pull + lines[i]
    if (width(combined) <= maxUnits) {
      lines[i - 1] = prevChars.join('').trimEnd()
      lines[i] = combined
    }
  }

  if (lines.length > maxLines) {
    const kept = lines.slice(0, maxLines)
    const chars = [...kept[maxLines - 1].trimEnd()]
    while (chars.length > 0 && width(chars.join('')) + 1 > maxUnits) {
      chars.pop()
    }
    kept[maxLines - 1] = chars.join('').trimEnd() + '…'
    return kept
  }
  return lines.map((l) => l.trimEnd())
}

export function matches(it: PhraseItem, cat: Category, q: string): boolean {
  const needle = q.trim().toLowerCase()
  if (!needle) return true
  const hay = [
    it.phrase,
    it.phraseZh,
    it.labelZh,
    it.phraseRu ?? '',
    it.labelRu ?? '',
    `#${it.id}`,
    cat.name,
    cat.nameZh,
    cat.nameRu ?? '',
  ]
    .join('\n')
    .toLowerCase()
  return hay.includes(needle)
}
