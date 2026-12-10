import { beforeEach, describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

const mem = new Map<string, string>()
;(globalThis as unknown as { localStorage: Storage }).localStorage = {
  getItem: (k: string) => mem.get(k) ?? null,
  setItem: (k: string, v: string) => void mem.set(k, v),
  removeItem: (k: string) => void mem.delete(k),
  clear: () => mem.clear(),
  key: () => null,
  length: 0,
}

import { useSession } from './session'
import type { SessionBlock } from '@/lib/session'

const block = (id: string, minutes: number): SessionBlock => ({ id, minutes, title: id, desc: '', sections: [], metronome: false, logForm: false })
const blocks = [block('a', 10), block('b', 20)]
const meta = { date: '2026-03-04', week: 1, day: 3, short: false }

let now = 1_000_000
const realNow = Date.now
beforeEach(() => {
  mem.clear()
  setActivePinia(createPinia())
  now = 1_000_000
  Date.now = () => now
  return () => void (Date.now = realNow)
})
const advance = (s: number) => {
  now += s * 1000
  useSession().heartbeat()
}

describe('session timer', () => {
  it('counts down from wall-clock time, so a reload or a locked phone loses nothing', () => {
    const s = useSession()
    s.begin(meta, blocks, 240)
    expect(s.left).toBe(600)
    s.start()
    advance(90)
    expect(s.left).toBe(510)
    expect(s.spentInBlock).toBe(90)
    // a "reload": a new store reads the persisted draft
    setActivePinia(createPinia())
    const s2 = useSession()
    expect(s2.draft?.running).toBe(true)
    advance(10)
    expect(s2.left).toBe(500)
  })

  it('pause freezes the clock and resume continues from there', () => {
    const s = useSession()
    s.begin(meta, blocks, 240)
    s.start()
    advance(60)
    s.pause()
    advance(300)
    expect(s.left).toBe(540)
    s.start()
    advance(40)
    expect(s.left).toBe(500)
  })

  it('+time extends the block without counting as practiced time', () => {
    const s = useSession()
    s.begin(meta, blocks, 240)
    s.start()
    advance(30)
    s.addTime(60)
    expect(s.left).toBe(630)
    expect(s.spentInBlock).toBe(30)
  })

  it('accumulates elapsed time per block and finishes after the last one', () => {
    const s = useSession()
    s.begin(meta, blocks, 240)
    s.start()
    advance(600)
    expect(s.left).toBe(0)
    expect(s.next('a', true, 200)).toBe(true)
    expect(s.draft!.index).toBe(1)
    expect(s.draft!.done).toEqual(['a'])
    expect(s.draft!.running).toBe(false)
    expect(s.left).toBe(1200)
    s.start()
    advance(300)
    expect(s.totalElapsed).toBe(900)
    expect(s.next('b', false, 200)).toBe(false)
    expect(s.draft!.finishing).toBe(true)
    expect(s.draft!.done).toEqual(['a']) // skipped block is not "done"
    expect(s.totalElapsed).toBe(900)
  })

  it('ending early keeps the time spent so far', () => {
    const s = useSession()
    s.begin(meta, blocks, 240)
    s.start()
    advance(125)
    s.finishNow()
    expect(s.draft!.finishing).toBe(true)
    expect(s.totalElapsed).toBe(125)
  })

  it('keeps the best BPM per exercise and clears cleanly', () => {
    const s = useSession()
    s.begin(meta, blocks, 240)
    s.noteBpm('x', 90)
    s.noteBpm('x', 80)
    s.noteBpm('x', 0)
    expect(s.draft!.bpms).toEqual({ x: 90 })
    s.clear()
    expect(s.active).toBe(false)
    expect(mem.has('pulso:session')).toBe(false)
  })
})
