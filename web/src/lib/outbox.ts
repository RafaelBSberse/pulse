/**
 * Writes that could not reach the server wait here (localStorage) and are
 * replayed in order. Every queued call is idempotent on the server (upserts by
 * id, PUT, idempotent DELETE), so a replay after an ambiguous failure is safe.
 */
export interface QueuedCall {
  method: 'POST' | 'PUT' | 'DELETE'
  path: string
  body?: unknown
}

const KEY = 'pulso:outbox'

export function load(): QueuedCall[] {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) ?? '[]')
    return Array.isArray(v) ? v : []
  } catch {
    return []
  }
}

function save(q: QueuedCall[]) {
  try {
    localStorage.setItem(KEY, JSON.stringify(q))
  } catch {
    /* storage full or blocked: nothing more to do */
  }
}

export function enqueue(call: QueuedCall) {
  const q = load()
  // a newer write to the same resource supersedes an older queued one
  const dedupe = call.method === 'PUT' || call.method === 'DELETE' || (call.body as { id?: string } | undefined)?.id
  const next = q.filter((c) => !(dedupe && c.method === call.method && c.path === call.path && sameId(c, call)))
  next.push(call)
  save(next)
}

function sameId(a: QueuedCall, b: QueuedCall): boolean {
  const ia = (a.body as { id?: string } | undefined)?.id
  const ib = (b.body as { id?: string } | undefined)?.id
  return ia === ib
}

export function pending(): number {
  return load().length
}

/** Replay the queue. `send` throws a network error to stop (keep the rest); other errors drop the call. */
export async function flush(
  send: (c: QueuedCall) => Promise<unknown>,
  isNetworkError: (e: unknown) => boolean,
): Promise<{ sent: number; dropped: number; left: number }> {
  let q = load()
  let sent = 0
  let dropped = 0
  while (q.length) {
    try {
      await send(q[0])
      sent++
    } catch (e) {
      if (isNetworkError(e)) break
      dropped++ // the server rejected it (validation, 404): retrying will not help
    }
    q = q.slice(1)
    save(q)
  }
  return { sent, dropped, left: q.length }
}
