import { defineStore } from 'pinia'
import type { SessionBlock } from '@/lib/session'

const KEY = 'pulso:session'

export interface Draft {
  startedAt: string
  date: string
  week: number
  day: number
  short: boolean
  index: number // current block
  planned: number[] // seconds planned per block (can grow with +time)
  elapsed: number[] // seconds actually spent per block
  running: boolean
  endAt: number | null // epoch ms the current block ends, while running
  remaining: number // seconds left while paused
  done: string[] // ids of finished blocks
  cueAt: number // elapsed seconds in the current block at which the next "switch exercise" cue fires
  bpms: Record<string, number>
  finishing: boolean // showing the closing log form
}

function load(): Draft | null {
  try {
    const raw = localStorage.getItem(KEY)
    return raw ? (JSON.parse(raw) as Draft) : null
  } catch {
    return null
  }
}

export const useSession = defineStore('session', {
  state: () => ({ draft: load() as Draft | null, tick: Date.now() }),
  getters: {
    active: (s) => s.draft !== null,
    /** Seconds left in the current block. */
    left(s): number {
      const d = s.draft
      if (!d) return 0
      if (d.running && d.endAt) return Math.max(0, Math.ceil((d.endAt - s.tick) / 1000))
      return d.remaining
    },
    totalElapsed(): number {
      const d = this.draft
      if (!d) return 0
      return d.elapsed.reduce((a, b) => a + b, 0) + this.spentInBlock
    },
    /** Seconds spent in the current block so far. */
    spentInBlock(): number {
      const d = this.draft
      if (!d) return 0
      return Math.max(0, (d.planned[d.index] ?? 0) - this.left - (d.elapsed[d.index] ?? 0))
    },
  },
  actions: {
    persist() {
      try {
        if (this.draft) localStorage.setItem(KEY, JSON.stringify(this.draft))
        else localStorage.removeItem(KEY)
      } catch {
        /* ignore */
      }
    },
    begin(meta: { date: string; week: number; day: number; short: boolean }, blocks: SessionBlock[], cueSeconds: number) {
      const planned = blocks.map((b) => b.minutes * 60)
      this.draft = {
        startedAt: new Date().toISOString(),
        ...meta,
        index: 0,
        planned,
        elapsed: blocks.map(() => 0),
        running: false,
        endAt: null,
        remaining: planned[0] ?? 0,
        done: [],
        cueAt: cueSeconds,
        bpms: {},
        finishing: false,
      }
      this.tick = Date.now()
      this.persist()
    },
    start() {
      const d = this.draft
      if (!d || d.running) return
      d.endAt = Date.now() + d.remaining * 1000
      d.running = true
      this.tick = Date.now()
      this.persist()
    },
    pause() {
      const d = this.draft
      if (!d || !d.running) return
      d.remaining = this.left
      d.running = false
      d.endAt = null
      this.persist()
    },
    addTime(seconds: number) {
      const d = this.draft
      if (!d) return
      d.planned[d.index] += seconds
      if (d.running && d.endAt) d.endAt += seconds * 1000
      else d.remaining += seconds
      this.persist()
    },
    /** Close the current block (done or skipped) and move on. Returns false when it was the last block. */
    next(blockId: string, completed: boolean, nextCue: number): boolean {
      const d = this.draft
      if (!d) return false
      d.elapsed[d.index] += this.spentInBlock
      if (completed && !d.done.includes(blockId)) d.done.push(blockId)
      d.running = false
      d.endAt = null
      d.remaining = Math.max(0, d.planned[d.index] - d.elapsed[d.index]) // keeps spentInBlock at 0 for the closed block
      if (d.index + 1 >= d.planned.length) {
        d.finishing = true
        this.persist()
        return false
      }
      d.index++
      d.remaining = d.planned[d.index]
      d.cueAt = nextCue
      this.persist()
      return true
    },
    finishNow() {
      const d = this.draft
      if (!d) return
      d.elapsed[d.index] += this.spentInBlock
      d.running = false
      d.endAt = null
      d.remaining = Math.max(0, d.planned[d.index] - d.elapsed[d.index])
      d.finishing = true
      this.persist()
    },
    setCue(seconds: number) {
      if (this.draft) {
        this.draft.cueAt = seconds
        this.persist()
      }
    },
    noteBpm(key: string, bpm: number) {
      if (!this.draft || !key || bpm <= 0) return
      this.draft.bpms[key] = Math.max(this.draft.bpms[key] ?? 0, bpm)
      this.persist()
    },
    clear() {
      this.draft = null
      this.persist()
    },
    heartbeat() {
      this.tick = Date.now()
    },
  },
})
