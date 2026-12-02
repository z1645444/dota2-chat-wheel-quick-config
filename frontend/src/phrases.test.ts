// @ts-expect-error -- @types/node is not installed in frontend
import test from 'node:test'
// @ts-expect-error -- @types/node is not installed in frontend
import assert from 'node:assert/strict'
import type { Category, PhraseItem } from './types'
// @ts-expect-error -- Node ESM requires explicit .ts extension while tsconfig omits allowImportingTsExtensions
import { matches, secondaryText, wrapLabel } from './phrases.ts'

const wideUnit = (ch: string) => (/[\u2e80-\u9fff\uff00-\uffef\u3000-\u303f]/.test(ch) ? 2 : 1)
const measureUnits = (s: string) => [...s].reduce((sum, ch) => sum + wideUnit(ch), 0)

const sampleCategory: Category = {
  id: 'positioning',
  name: 'Positioning',
  nameZh: '走位',
  nameRu: 'Позиционирование',
  items: [],
}

const sampleItem: PhraseItem = {
  id: 21,
  categoryId: 'positioning',
  phrase: 'All enemy heroes missing!',
  phraseZh: '敌方英雄全部不见！',
  labelZh: '全图不见',
  phraseRu: 'Все вражеские герои пропали!',
  labelRu: 'Все пропали!',
  legacy: false,
}

test('wrapLabel: truncated English phrases have no trailing spaces and fit maxUnits', () => {
  const cases = [
    'All enemy heroes missing!',
    'Destroy the tower, then get back',
    'I immediately regret my decision',
  ]
  for (const text of cases) {
    const lines = wrapLabel(text, 14, 2)
    assert.ok(lines.length >= 1 && lines.length <= 2, `${text} -> ${JSON.stringify(lines)}`)
    for (const line of lines) {
      assert.equal(line, line.trimEnd(), `trailing space in ${JSON.stringify(line)} for ${text}`)
      assert.ok(
        measureUnits(line) <= 14,
        `line ${JSON.stringify(line)} width ${measureUnits(line)} exceeds 14 for ${text}`,
      )
    }
    assert.ok(lines[lines.length - 1].endsWith('…'), `expected ellipsis for ${text}: ${JSON.stringify(lines)}`)
  }
})

test('wrapLabel: single oversized word splits cleanly without exceeding maxUnits', () => {
  for (const word of ['Приветствуемвас', 'Supercalifragilistic']) {
    const lines = wrapLabel(word, 12, 2)
    assert.ok(lines.length >= 1 && lines.length <= 2)
    for (const line of lines) {
      assert.equal(line, line.trimEnd())
      assert.ok(
        measureUnits(line) <= 12,
        `line ${JSON.stringify(line)} width ${measureUnits(line)} exceeds 12 for ${word}`,
      )
    }
  }
})

test('wrapLabel: CJK punctuation never lands alone as an orphan on line 2', () => {
  const lines = wrapLabel('我该出什么装备？', 14, 2)
  assert.ok(lines.length >= 1 && lines.length <= 2)
  if (lines.length === 2) {
    assert.notEqual(lines[1], '？', `orphan punctuation on line 2: ${JSON.stringify(lines)}`)
  }
  for (const line of lines) {
    assert.equal(line, line.trimEnd())
  }
})

test('matches: supports #id, id, English, Chinese phrase/label, and category name', () => {
  assert.equal(matches(sampleItem, sampleCategory, '#21'), true)
  assert.equal(matches(sampleItem, sampleCategory, '21'), true)
  assert.equal(matches(sampleItem, sampleCategory, 'missing'), true)
  assert.equal(matches(sampleItem, sampleCategory, '敌方英雄全部不见'), true)
  assert.equal(matches(sampleItem, sampleCategory, '全图不见'), true)
  assert.equal(matches(sampleItem, sampleCategory, 'positioning'), true)
  assert.equal(matches(sampleItem, sampleCategory, '走位'), true)
  assert.equal(matches(sampleItem, sampleCategory, 'nonexistent-query'), false)
})

test('secondaryText: returns English for zh/ru and Chinese for en', () => {
  assert.equal(secondaryText(sampleItem, 'zh'), sampleItem.phrase)
  assert.equal(secondaryText(sampleItem, 'en'), sampleItem.phraseZh)
  assert.equal(secondaryText(sampleItem, 'ru'), sampleItem.phrase)
})
