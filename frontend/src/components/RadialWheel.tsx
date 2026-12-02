import { useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { useI18n, type Key } from '../i18n'
import { slotText, wrapLabel, type Catalog } from '../phrases'

const CX = 200
const CY = 200
const R_OUT = 192
const R_IN = 92
const R_LABEL = 142
const GAP_DEG = 1.4

const DIRECTIONS = ['right', 'lower-right', 'bottom', 'lower-left', 'left', 'upper-left', 'top', 'upper-right']

const pt = (r: number, deg: number) => {
  const rad = (deg * Math.PI) / 180
  return [CX + r * Math.cos(rad), CY + r * Math.sin(rad)] as const
}

// Annular sector for slot k, centred on k*45deg (0 = right, clockwise).
function sectorPath(k: number) {
  const a0 = k * 45 - 22.5 + GAP_DEG
  const a1 = k * 45 + 22.5 - GAP_DEG
  const [x0, y0] = pt(R_OUT, a0)
  const [x1, y1] = pt(R_OUT, a1)
  const [x2, y2] = pt(R_IN, a1)
  const [x3, y3] = pt(R_IN, a0)
  return `M${x0} ${y0}A${R_OUT} ${R_OUT} 0 0 1 ${x1} ${y1}L${x2} ${y2}A${R_IN} ${R_IN} 0 0 0 ${x3} ${y3}Z`
}

interface Props {
  wheel: 0 | 1
  phrases: number[]
  savedPhrases: number[]
  emoticons: number[]
  selected: number // 0..7 within this wheel
  catalog: Catalog
  onSelect: (slot: number) => void
  onSwap: (a: number, b: number) => void
}

export function RadialWheel({ wheel, phrases, savedPhrases, emoticons, selected, catalog, onSelect, onSwap }: Props) {
  const { t, locale } = useI18n()
  const base = wheel * 8
  const svgRef = useRef<SVGSVGElement>(null)
  const drag = useRef<{ from: number; pointerId: number; moved: boolean; startX: number; startY: number } | null>(null)
  const [dragFrom, setDragFrom] = useState<number | null>(null)
  const [dragOver, setDragOver] = useState<number | null>(null)

  const slotAt = (clientX: number, clientY: number): number | null => {
    const svg = svgRef.current
    if (!svg) return null
    const r = svg.getBoundingClientRect()
    if (r.width <= 0 || r.height <= 0) return null
    const sx = ((clientX - r.left) / r.width) * 400
    const sy = ((clientY - r.top) / r.height) * 400
    const dx = sx - CX
    const dy = sy - CY
    const dist = Math.hypot(dx, dy)
    if (dist < R_IN - 8 || dist > R_OUT + 8) return null
    const deg = ((Math.atan2(dy, dx) * 180) / Math.PI + 360 + 22.5) % 360
    return Math.floor(deg / 45) % 8
  }

  const onPointerDown = (e: PointerEvent<SVGGElement>, slot: number) => {
    if (e.button !== 0 || drag.current) return
    drag.current = { from: slot, pointerId: e.pointerId, moved: false, startX: e.clientX, startY: e.clientY }
    svgRef.current?.setPointerCapture(e.pointerId)
  }

  const onPointerMove = (e: PointerEvent<SVGSVGElement>) => {
    const d = drag.current
    if (!d || e.pointerId !== d.pointerId) return
    if (!d.moved && Math.hypot(e.clientX - d.startX, e.clientY - d.startY) > 6) {
      d.moved = true
      setDragFrom(d.from)
    }
    if (d.moved) setDragOver(slotAt(e.clientX, e.clientY))
  }

  const finishDrag = (e: PointerEvent<SVGSVGElement>, cancelled: boolean) => {
    const d = drag.current
    if (!d || e.pointerId !== d.pointerId) return
    drag.current = null
    setDragFrom(null)
    setDragOver(null)
    if (cancelled) return
    if (!d.moved) {
      onSelect(d.from)
      return
    }
    const to = slotAt(e.clientX, e.clientY)
    if (to !== null && to !== d.from) {
      const hadFocus = svgRef.current?.contains(document.activeElement) ?? false
      onSwap(base + d.from, base + to)
      onSelect(to)
      if (hadFocus) {
        svgRef.current?.querySelector<SVGGElement>(`[data-slot="${to}"]`)?.focus()
      }
    }
  }

  const onKeyDown = (e: KeyboardEvent<SVGGElement>, slot: number) => {
    let next: number | null = null
    if (e.key === 'ArrowRight' || e.key === 'ArrowDown') next = (slot + 1) % 8
    else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') next = (slot + 7) % 8
    else if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      onSelect(slot)
      return
    }
    if (next === null) return
    e.preventDefault()
    onSelect(next)
    svgRef.current?.querySelector<SVGGElement>(`[data-slot="${next}"]`)?.focus()
  }

  const selId = phrases[base + selected]
  const dirKey = (k: number) => `dir.${DIRECTIONS[k]}` as Key

  return (
    <div className="wheel-wrap">
      <svg
        ref={svgRef}
        viewBox="0 0 400 400"
        className="wheel"
        role="group"
        aria-label={t('wheel.aria', { n: wheel + 1 })}
        onPointerMove={onPointerMove}
        onPointerUp={(e) => finishDrag(e, false)}
        onPointerCancel={(e) => finishDrag(e, true)}
        onLostPointerCapture={(e) => finishDrag(e, true)}
      >
        {DIRECTIONS.map((_, k) => {
          const idx = base + k
          const id = phrases[idx]
          const modified = id !== savedPhrases[idx]
          const text = slotText(id, catalog, locale, true)
          const lines = wrapLabel(text, 12, 2)
          const [tx, ty] = pt(R_LABEL, k * 45)
          const [dx, dy] = pt(R_OUT - 20, k * 45 + 12)
          const [ex, ey] = pt(R_IN + 14, k * 45 - 14)
          const lineH = 16
          const y0 = ty - ((lines.length - 1) * lineH) / 2
          const cls = [
            'sector',
            selected === k ? 'is-selected' : '',
            dragFrom === k ? 'is-dragging' : '',
            dragOver === k && dragFrom !== k ? 'is-over' : '',
          ].join(' ')
          return (
            <g
              key={k}
              data-slot={k}
              className={cls}
              role="button"
              tabIndex={selected === k ? 0 : -1}
              aria-pressed={selected === k}
              aria-label={t('wheel.slotAria', { dir: t(dirKey(k)), text: slotText(id, catalog, locale, false) })}
              onPointerDown={(e) => onPointerDown(e, k)}
              onKeyDown={(e) => onKeyDown(e, k)}
            >
              <path d={sectorPath(k)} className="sector-shape" />
              <text x={tx} y={y0} textAnchor="middle" dominantBaseline="central" className="sector-label">
                {lines.map((l, i) => (
                  <tspan key={i} x={tx} dy={i === 0 ? 0 : lineH}>
                    {l}
                  </tspan>
                ))}
              </text>
              {modified && <circle cx={dx} cy={dy} r="4" className="sector-dot" />}
              {emoticons[idx] > 0 && (
                <g className="sector-emo">
                  <title>{t('wheel.emoticon')}</title>
                  <circle cx={ex} cy={ey} r="7" />
                  <text x={ex} y={ey} textAnchor="middle" dominantBaseline="central">
                    E
                  </text>
                </g>
              )}
            </g>
          )
        })}
      </svg>
      <div className="hub" aria-live="polite">
        <div className="hub-dir">
          {t(dirKey(selected))} · <span className="mono">chat_wheel_phrase_{base + selected}</span>
        </div>
        <div className="hub-text">{slotText(selId, catalog, locale, false)}</div>
      </div>
    </div>
  )
}
