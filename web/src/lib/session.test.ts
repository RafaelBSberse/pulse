import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import type { Pack } from '@/types'
import { buildSession, interleaveSeconds, routineFor, totalMinutes, type Labels } from './session'

const pack: Pack = JSON.parse(readFileSync(new URL('../../../internal/pack/data/rhythm-guitar-voice.json', import.meta.url), 'utf8'))
const L: Labels = { hands: 'H', voice: 'V', focusToday: 'F', voiceToday: 'VT', weekPillars: 'WP', ladderRule: 'LR', dissociation: 'D', songMethod: 'SM', weekGoal: 'G', weekExtras: 'E' }

describe('session builder', () => {
  it('uses the standard routine before the set phase and the set routine from week 9', () => {
    expect(routineFor(pack, 1)).toBe(pack.routine.standard)
    expect(routineFor(pack, 8)).toBe(pack.routine.standard)
    expect(routineFor(pack, 9)).toBe(pack.routine.setPhase)
    expect(routineFor(pack, 30)).toBe(pack.routine.setPhase)
  })
  it('totals 75 minutes for the standard day', () => {
    const blocks = buildSession(pack, 2, 3, pack.weeks[1], 'pt-BR', L)
    expect(blocks.map((b) => b.id)).toEqual(['b0', 'b1', 'b2', 'b3', 'b4', 'log'])
    expect(totalMinutes(blocks)).toBe(75)
    expect(blocks.at(-1)!.logForm).toBe(true)
  })
  it('the short day keeps the warm-up and drops the repertoire', () => {
    const blocks = buildSession(pack, 2, 3, pack.weeks[1], 'pt-BR', L, true)
    expect(blocks.map((b) => b.id)).toEqual(['b0', 'b1', 'b3', 'log'])
    expect(totalMinutes(blocks)).toBeLessThanOrEqual(50)
  })
  it('puts the day focus and the week pillars into the technique block', () => {
    const b1 = buildSession(pack, 1, 1, pack.weeks[0], 'en', L).find((b) => b.id === 'b1')!
    expect(b1.sections[0].heading).toBe('F')
    expect(b1.sections[0].items[0]).toMatch(/tempo/i)
    expect(b1.sections[1].items.length).toBe(pack.weeks[0].pillars.length)
    expect(b1.metronome).toBe(true)
  })
  it('warm-up has the hands and voice lists and no metronome', () => {
    const b0 = buildSession(pack, 1, 1, pack.weeks[0], 'pt-BR', L)[0]
    expect(b0.sections.map((s) => s.heading)).toEqual(['H', 'V'])
    expect(b0.metronome).toBe(false)
  })
  it('set-phase weeks show the week goal on the set block', () => {
    const blocks = buildSession(pack, 9, 2, pack.weeks[8], 'pt-BR', L)
    const set = blocks.find((b) => b.id === 'set')!
    expect(set.sections[0].items[0]).toContain('5 músicas')
  })
  it('interleave interval stays inside 3-5 minutes', () => {
    expect(interleaveSeconds(pack, () => 0)).toBe(180)
    expect(interleaveSeconds(pack, () => 1)).toBe(300)
  })
})
