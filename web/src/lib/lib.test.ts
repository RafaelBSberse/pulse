import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { loc, slug } from './loc'
import { addDays, cycleOfWeek, diffDays, isoWeekday, mondayOnOrBefore, positionOf, streak, todayIn } from './plan'
import { begin, rep, roundTo, startBpm, type Rules } from './progression'
import { TapTempo } from './tap'
import { stepFor } from './click'
import type { Pack } from '@/types'

const pack: Pack = JSON.parse(readFileSync(new URL('../../../internal/pack/data/rhythm-guitar-voice.json', import.meta.url), 'utf8'))
const rules: Rules = pack.metronome

describe('loc', () => {
  it('falls back to pt-BR then to anything', () => {
    expect(loc({ 'pt-BR': 'olá', en: 'hi' }, 'en')).toBe('hi')
    expect(loc({ 'pt-BR': 'olá' }, 'en')).toBe('olá')
    expect(loc(undefined, 'en')).toBe('')
    expect(loc('plain', 'en')).toBe('plain')
  })
  it('slugs accents', () => expect(slug('Subdivisões & tercinas!')).toBe('subdivisoes-tercinas'))
})

describe('dates', () => {
  it('computes weekdays and Mondays', () => {
    expect(isoWeekday('2026-03-02')).toBe(1) // Monday
    expect(isoWeekday('2026-03-08')).toBe(7) // Sunday
    expect(mondayOnOrBefore('2026-03-05')).toBe('2026-03-02')
    expect(mondayOnOrBefore('2026-03-02')).toBe('2026-03-02')
  })
  it('does date math across month ends and leap days', () => {
    expect(addDays('2028-02-28', 2)).toBe('2028-03-01')
    expect(diffDays('2026-12-30', '2027-01-02')).toBe(3)
  })
  it('uses the given time zone for "today"', () => {
    const t = new Date('2026-03-05T01:30:00Z')
    expect(todayIn('America/Sao_Paulo', t)).toBe('2026-03-04')
    expect(todayIn('Asia/Tokyo', t)).toBe('2026-03-05')
  })
  it('streak counts back from today, or from yesterday when today is open', () => {
    expect(streak(['2026-03-04', '2026-03-03', '2026-03-02', '2026-02-28'], '2026-03-04')).toBe(3)
    expect(streak(['2026-03-03', '2026-03-02'], '2026-03-04')).toBe(2)
    expect(streak(['2026-03-01'], '2026-03-04')).toBe(0)
  })
})

describe('plan position', () => {
  const start = '2026-03-02'
  it('handles unset and future starts', () => {
    expect(positionOf(pack, '', '2026-03-04').kind).toBe('unset')
    expect(positionOf(pack, start, '2026-02-27')).toEqual({ kind: 'before', daysUntil: 3 })
  })
  it('maps days to weeks 1..12', () => {
    const p1 = positionOf(pack, start, '2026-03-04')
    expect(p1).toMatchObject({ kind: 'week', week: 1, day: 3, cycle: 1 })
    const p5 = positionOf(pack, start, addDays(start, 28))
    expect(p5).toMatchObject({ kind: 'week', week: 5, cycle: 2 })
    const p12 = positionOf(pack, start, addDays(start, 12 * 7 - 1))
    expect(p12).toMatchObject({ kind: 'week', week: 12, day: 7, cycle: 3 })
  })
  it('continues into thematic blocks of 4 weeks and sticks to the last one', () => {
    const w13 = positionOf(pack, start, addDays(start, 12 * 7))
    expect(w13).toMatchObject({ kind: 'thematic', week: 13, weekInBlock: 1, cycle: pack.thematicCycles[0].id })
    const w17 = positionOf(pack, start, addDays(start, 16 * 7))
    expect(w17).toMatchObject({ kind: 'thematic', weekInBlock: 1, cycle: pack.thematicCycles[1].id })
    const far = positionOf(pack, start, addDays(start, 500 * 7))
    expect(far).toMatchObject({ kind: 'thematic', cycle: pack.thematicCycles[pack.thematicCycles.length - 1].id })
    expect(cycleOfWeek(pack, 3)).toBe(1)
    expect(cycleOfWeek(pack, 6)).toBe(2)
    expect(cycleOfWeek(pack, 9)).toBe(3)
  })
})

describe('3 of 3 progression', () => {
  it('starts at 70% rounded to a multiple of 5, never above target', () => {
    expect(startBpm(120, rules)).toBe(85) // 84 -> 85
    expect(startBpm(200, rules)).toBe(140)
    expect(startBpm(30, rules)).toBe(30)
    expect(roundTo(3, 5)).toBe(30)
  })
  it('advances 5 BPM after 3 clean reps in a row', () => {
    let p = begin(120, rules)
    expect(p.bpm).toBe(85)
    for (let i = 0; i < 2; i++) p = rep(p, true, rules).next
    expect(p.bpm).toBe(85)
    const r = rep(p, true, rules)
    expect(r.outcome).toBe('advanced')
    expect(r.next).toMatchObject({ bpm: 90, clean: 0, best: 85 })
  })
  it('drops 10 BPM after 2 errors in a row, and a clean rep resets the error count', () => {
    let p = { ...begin(120, rules), bpm: 100 }
    p = rep(p, false, rules).next
    p = rep(p, true, rules).next // resets errors, clean = 1
    p = rep(p, false, rules).next
    expect(p.bpm).toBe(100)
    const r = rep(p, false, rules)
    expect(r.outcome).toBe('dropped')
    expect(r.next.bpm).toBe(90)
    expect(r.next.errors).toBe(0)
  })
  it('an error breaks a clean streak', () => {
    let p = begin(120, rules)
    p = rep(rep(p, true, rules).next, true, rules).next
    p = rep(p, false, rules).next
    expect(p.clean).toBe(0)
    expect(p.bpm).toBe(85)
  })
  it('stops at the target and reports it', () => {
    let p = { ...begin(100, rules), bpm: 100 }
    let last
    for (let i = 0; i < 3; i++) {
      last = rep(p, true, rules)
      p = last.next
    }
    expect(last!.outcome).toBe('target')
    expect(p.bpm).toBe(100)
    expect(p.best).toBe(100)
  })
  it('never goes below the floor', () => {
    let p = { ...begin(40, rules), bpm: 32 }
    p = rep(rep(p, false, rules).next, false, rules).next
    expect(p.bpm).toBe(30)
  })
  it('a step never overshoots the target', () => {
    let p = { ...begin(100, rules), bpm: 98 }
    for (let i = 0; i < 3; i++) p = rep(p, true, rules).next
    expect(p.bpm).toBe(100)
  })
})

describe('tap tempo', () => {
  it('averages the intervals', () => {
    const t = new TapTempo()
    expect(t.tap(0)).toBeNull()
    expect(t.tap(500)).toBe(120)
    expect(t.tap(1000)).toBe(120)
    expect(t.tap(1520)).toBe(118) // mean interval ~506.7 ms
  })
  it('restarts after a long pause', () => {
    const t = new TapTempo()
    t.tap(0)
    t.tap(500)
    expect(t.tap(10_000)).toBeNull()
    expect(t.tap(10_600)).toBe(100)
  })
})

describe('click modes', () => {
  it('all: every beat, accent on one, subdivisions are ticks', () => {
    expect(stepFor(0, 0, 'all')).toEqual({ play: true, accent: true, subdivision: false })
    expect(stepFor(2, 0, 'all')).toEqual({ play: true, accent: false, subdivision: false })
    expect(stepFor(2, 1, 'all')).toMatchObject({ play: true, subdivision: true })
  })
  it('one: only beat 1', () => {
    const plays = [0, 1, 2, 3].map((b) => stepFor(b, 0, 'one').play)
    expect(plays).toEqual([true, false, false, false])
    expect(stepFor(0, 1, 'one').play).toBe(false)
  })
  it('twoFour: beats 2 and 4', () => {
    const plays = [0, 1, 2, 3].map((b) => stepFor(b, 0, 'twoFour').play)
    expect(plays).toEqual([false, true, false, true])
  })
})

import { formatDuration, parseDuration } from './duration'
describe('song durations', () => {
  it('parses m:ss, bare seconds and empty', () => {
    expect(parseDuration('3:45')).toBe(225)
    expect(parseDuration('3.05')).toBe(185)
    expect(parseDuration('0:30')).toBe(30)
    expect(parseDuration('225')).toBe(225)
    expect(parseDuration('  ')).toBe(0)
  })
  it('rejects junk and impossible seconds', () => {
    expect(parseDuration('3:75')).toBeNull()
    expect(parseDuration('abc')).toBeNull()
    expect(parseDuration('1:2:3')).toBeNull()
  })
  it('formats back', () => {
    expect(formatDuration(225)).toBe('3:45')
    expect(formatDuration(61)).toBe('1:01')
    expect(formatDuration(0)).toBe('0:00')
  })
})
