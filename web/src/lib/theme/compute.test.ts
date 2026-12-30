// The theme editor's worst pair per token (theme-editor D8) with pairs limited to a
// mode (today-habits-cards D1, `pairsFor`): each result is matched with a pair of the
// theme's own kind, so a light theme reads exactly as before the dark-only pairs.
import { describe, expect, it } from 'vitest'
import { GLYPH_PAIRS, PAIRS, pairsFor } from '../../ui/tokens/pairs'
import { resolveDraft } from './compute'
import { pairRatio } from './fix'
import type { ThemeDocument } from './format'

const docs = Object.values(import.meta.glob<ThemeDocument>('./builtin/*.json', { eager: true, import: 'default' }))
const byId = (id: string) => docs.find((d) => d.id === id)!

describe('resolveDraft: each token\'s worst pair', () => {
  it('tokyo-night-light chooses the minimum normalized ratio using only light-mode pairs', () => {
    const { worst, resolved } = resolveDraft(byId('tokyo-night-light'))
    const all = pairsFor([...PAIRS, ...GLYPH_PAIRS], 'light')
    for (const token of ['canvas', 'surface', 'hue-orange-solid', 'hue-orange-text', 'hue-lime-soft', 'hue-green-solid', 'hue-lime-tint', 'hue-slate-solid']) {
      const candidates = all.filter(p => p.fg === token || p.bg === token).map(p => ({
        ratio: pairRatio(resolved, p.fg, p.bg), min: p.min, other: p.fg === token ? p.bg : p.fg,
      })).sort((a,b) => a.ratio / a.min - b.ratio / b.min)
      const expected = candidates[0]
      expect(worst[token].other, token).toBe(expected.other)
      expect(worst[token].min, token).toBe(expected.min)
      expect(worst[token].ratio, token).toBeCloseTo(expected.ratio, 9)
    }
  })

  it('matches every worst pair with a pair of the theme\'s kind, in every built-in theme', () => {
    const all = [...PAIRS, ...GLYPH_PAIRS]
    for (const doc of docs) {
      const r = resolveDraft(doc)
      const own = pairsFor(all, r.resolved.kind)
      for (const [token, w] of Object.entries(r.worst)) {
        const pair = own.find((p) => ((p.fg === token && p.bg === w.other) || (p.bg === token && p.fg === w.other)) && p.min === w.min)
        expect(pair, `${doc.id}: ${token} against ${w.other} at ${w.min}:1`).toBeDefined()
      }
      // A habit's ring on the raised card is measured in dark only.
      const onRaised = Object.entries(r.worst).filter(([t, w]) => /^hue-[a-z]+-solid$/.test(t) && w.other === 'raised')
      if (r.resolved.kind === 'light') expect(onRaised, doc.id).toEqual([])
    }
  })
})
