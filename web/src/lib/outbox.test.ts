import { beforeEach, describe, expect, it } from 'vitest'
import { enqueue, flush, load, pending } from './outbox'

const store = new Map<string, string>()
;(globalThis as unknown as { localStorage: Storage }).localStorage = {
  getItem: (k: string) => store.get(k) ?? null,
  setItem: (k: string, v: string) => void store.set(k, v),
  removeItem: (k: string) => void store.delete(k),
  clear: () => store.clear(),
  key: () => null,
  length: 0,
}

class Net extends Error {}
const isNet = (e: unknown) => e instanceof Net

beforeEach(() => store.clear())

describe('outbox', () => {
  it('keeps order and supersedes older writes to the same resource', () => {
    enqueue({ method: 'POST', path: '/api/logs', body: { id: 'a', durationSec: 1 } })
    enqueue({ method: 'POST', path: '/api/logs', body: { id: 'b', durationSec: 1 } })
    enqueue({ method: 'POST', path: '/api/logs', body: { id: 'a', durationSec: 2 } })
    enqueue({ method: "PUT", path: "/api/songs/s01", body: { bpm: 100 } })
    enqueue({ method: 'PUT', path: '/api/songs/s01', body: { bpm: 110 } })
    const q = load()
    expect(q.map((c) => `${c.method} ${c.path} ${JSON.stringify(c.body)}`)).toEqual([
      'POST /api/logs {"id":"b","durationSec":1}',
      'POST /api/logs {"id":"a","durationSec":2}',
      'PUT /api/songs/s01 {"bpm":110}',
    ])
  })

  it('flushes everything when online', async () => {
    enqueue({ method: 'PUT', path: '/api/weeks/1', body: { done: true } })
    enqueue({ method: 'PUT', path: '/api/weeks/2', body: { done: true } })
    const seen: string[] = []
    const r = await flush(async (c) => void seen.push(c.path), isNet)
    expect(r).toEqual({ sent: 2, dropped: 0, left: 0 })
    expect(seen).toEqual(['/api/weeks/1', '/api/weeks/2'])
    expect(pending()).toBe(0)
  })

  it('stops at a network error and keeps the rest', async () => {
    enqueue({ method: 'PUT', path: '/api/weeks/1', body: {} })
    enqueue({ method: 'PUT', path: '/api/weeks/2', body: {} })
    const r = await flush(async () => {
      throw new Net()
    }, isNet)
    expect(r).toEqual({ sent: 0, dropped: 0, left: 2 })
    expect(pending()).toBe(2)
  })

  it('drops calls the server rejects so they do not block the queue', async () => {
    enqueue({ method: 'PUT', path: '/api/weeks/1', body: {} })
    enqueue({ method: 'PUT', path: '/api/weeks/2', body: {} })
    let n = 0
    const r = await flush(async () => {
      if (n++ === 0) throw new Error('400 invalid')
    }, isNet)
    expect(r).toEqual({ sent: 1, dropped: 1, left: 0 })
  })

  it('survives corrupt storage', () => {
    store.set('pulso:outbox', '{nope')
    expect(load()).toEqual([])
  })
})
