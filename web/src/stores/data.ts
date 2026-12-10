import { defineStore } from 'pinia'
import { api, ApiError, NetworkError } from '@/lib/api'
import * as outbox from '@/lib/outbox'
import { positionOf, streak, todayIn } from '@/lib/plan'
import type { AppState, BPMRecord, Pack, PracticeLog, Review, Settings, Song, WeekProgress } from '@/types'

const PACK_KEY = 'pulso:pack'
const STATE_KEY = 'pulso:state'

function readCache<T>(key: string): T | null {
  try {
    const raw = localStorage.getItem(key)
    return raw ? (JSON.parse(raw) as T) : null
  } catch {
    return null
  }
}
function writeCache(key: string, v: unknown) {
  try {
    localStorage.setItem(key, JSON.stringify(v))
  } catch {
    /* quota: keep working online-only */
  }
}

export function newId(): string {
  const r = crypto.getRandomValues(new Uint8Array(6))
  return Date.now().toString(36) + Array.from(r, (b) => b.toString(16).padStart(2, '0')).join('')
}

export const useData = defineStore('data', {
  state: () => ({
    pack: null as Pack | null,
    app: null as AppState | null,
    loaded: false,
    offline: false,
    pending: outbox.pending(),
    now: Date.now(), // bumped every minute so "today" rolls over
  }),
  getters: {
    lang: (s) => s.app?.settings.language ?? 'pt-BR',
    settings: (s) => s.app?.settings ?? null,
    today(s): string {
      void s.now
      return todayIn(s.app?.settings.timezone || Intl.DateTimeFormat().resolvedOptions().timeZone)
    },
    position(s): ReturnType<typeof positionOf> | null {
      if (!s.pack || !s.app) return null
      void s.now
      const tz = s.app.settings.timezone || 'UTC'
      return positionOf(s.pack, s.app.settings.planStart, todayIn(tz))
    },
    practicedToday(s): boolean {
      void s.now
      const tz = s.app?.settings.timezone || 'UTC'
      const t = todayIn(tz)
      return !!s.app?.logs.some((l) => l.date === t && l.durationSec > 0)
    },
    streakDays(s): number {
      void s.now
      const tz = s.app?.settings.timezone || 'UTC'
      return streak(
        (s.app?.logs ?? []).filter((l) => l.durationSec > 0).map((l) => l.date),
        todayIn(tz),
      )
    },
  },
  actions: {
    tickClock() {
      this.now = Date.now()
    },

    loadFromCache() {
      const p = readCache<Pack>(PACK_KEY)
      const a = readCache<AppState>(STATE_KEY)
      if (p) this.pack = p
      if (a) this.app = a
      this.loaded = !!(p && a)
    },

    async load() {
      try {
        const [pack, app] = await Promise.all([api.pack(), api.state()])
        this.pack = pack
        this.app = normalizeState(app)
        this.offline = false
        this.loaded = true
        writeCache(PACK_KEY, pack)
        writeCache(STATE_KEY, this.app)
        await this.flush()
      } catch (e) {
        if (e instanceof NetworkError && this.loaded) {
          this.offline = true
          return
        }
        if (e instanceof NetworkError) {
          this.loadFromCache()
          this.offline = true
          if (this.loaded) return
        }
        throw e
      }
    },

    async flush() {
      if (!outbox.pending()) {
        this.pending = 0
        return
      }
      const r = await outbox.flush((c) => api.send(c.method, c.path, c.body), (e) => e instanceof NetworkError)
      this.pending = r.left
      if (r.sent + r.dropped > 0 && r.left === 0) {
        try {
          this.app = normalizeState(await api.state())
          writeCache(STATE_KEY, this.app)
          this.offline = false
        } catch {
          /* still offline */
        }
      }
    },

    /** Apply a change locally right away, then send it; queue it if the server is unreachable. */
    async write(method: 'POST' | 'PUT' | 'DELETE', path: string, body: unknown, apply: (a: AppState) => void) {
      if (!this.app) throw new Error('not loaded')
      apply(this.app)
      writeCache(STATE_KEY, this.app)
      if (outbox.pending() > 0) {
        // keep order: older writes go first
        outbox.enqueue({ method, path, body })
        this.pending = outbox.pending()
        void this.flush()
        return
      }
      try {
        await api.send(method, path, body)
        this.offline = false
      } catch (e) {
        if (e instanceof NetworkError) {
          this.offline = true
          outbox.enqueue({ method, path, body })
          this.pending = outbox.pending()
          return
        }
        if (e instanceof ApiError && e.status !== 401) {
          // the server refused it: show the truth again, then tell the caller
          try {
            this.app = normalizeState(await api.state())
            writeCache(STATE_KEY, this.app)
          } catch {
            /* ignore */
          }
        }
        throw e
      }
    },

    saveLog(log: PracticeLog) {
      return this.write('POST', '/api/logs', log, (a) => {
        const i = a.logs.findIndex((l) => l.id === log.id)
        if (i >= 0) a.logs[i] = log
        else a.logs.push(log)
      })
    },
    deleteLog(id: string) {
      return this.write('DELETE', `/api/logs/${id}`, {}, (a) => {
        a.logs = a.logs.filter((l) => l.id !== id)
      })
    },
    saveSong(id: string, p: Song) {
      const body = { title: p.title.trim(), artist: p.artist?.trim() ?? '', seconds: p.seconds ?? 0, bpm: p.bpm, stage: p.stage, notes: p.notes ?? '' }
      return this.write('PUT', `/api/songs/${id}`, body, (a) => {
        const now = new Date().toISOString()
        a.songs[id] = { ...body, createdAt: a.songs[id]?.createdAt ?? now, updatedAt: now }
      })
    },
    deleteSong(id: string) {
      return this.write('DELETE', `/api/songs/${id}`, {}, (a) => {
        delete a.songs[id]
      })
    },
    saveReview(r: Review) {
      const total = Object.values(r.scores).reduce((x, y) => x + y, 0)
      const full = { ...r, total }
      return this.write('POST', '/api/reviews', full, (a) => {
        const i = a.reviews.findIndex((x) => x.id === r.id)
        if (i >= 0) a.reviews[i] = full
        else a.reviews.push(full)
      })
    },
    deleteReview(id: string) {
      return this.write('DELETE', `/api/reviews/${id}`, {}, (a) => {
        a.reviews = a.reviews.filter((r) => r.id !== id)
      })
    },
    saveWeek(n: number, w: WeekProgress) {
      const body = { done: w.done, notes: w.notes ?? '' }
      return this.write('PUT', `/api/weeks/${n}`, body, (a) => {
        a.weeks[String(n)] = { ...body, updatedAt: new Date().toISOString() }
      })
    },
    saveBpm(key: string, bpm: number) {
      const rec: BPMRecord = { bpm, updatedAt: new Date().toISOString() }
      return this.write('PUT', `/api/bpm/${key}`, { bpm }, (a) => {
        a.exerciseBpms[key] = rec
      })
    },
    saveSettings(s: Settings) {
      return this.write('PUT', '/api/settings', s, (a) => {
        a.settings = s
      })
    },
    async replaceAll() {
      this.app = normalizeState(await api.state())
      writeCache(STATE_KEY, this.app)
    },
    clearLocal() {
      localStorage.removeItem(PACK_KEY)
      localStorage.removeItem(STATE_KEY)
      this.app = null
      this.pack = null
      this.loaded = false
    },
  },
})

function normalizeState(a: AppState): AppState {
  return {
    settings: a.settings,
    logs: a.logs ?? [],
    songs: a.songs ?? {},
    reviews: a.reviews ?? [],
    weeks: a.weeks ?? {},
    exerciseBpms: a.exerciseBpms ?? {},
  }
}
