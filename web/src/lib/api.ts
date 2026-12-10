import type { AppState, Pack } from '@/types'

export class ApiError extends Error {
  constructor(public status: number, public kind: string, message: string) {
    super(message)
  }
}

/** A network failure (offline, server down), as opposed to an HTTP error. */
export class NetworkError extends Error {}

type Unauthorized = () => void
let onUnauthorized: Unauthorized = () => {}
export function setUnauthorizedHandler(fn: Unauthorized) {
  onUnauthorized = fn
}

async function request<T>(method: string, path: string, body?: unknown, opts: { silent401?: boolean } = {}): Promise<T> {
  let res: Response
  try {
    res = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers: { ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}), ...(method !== 'GET' ? { 'X-Pulso': '1' } : {}) },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
  } catch (e) {
    throw new NetworkError(e instanceof Error ? e.message : 'network error')
  }
  if (res.status === 401 && !opts.silent401) onUnauthorized()
  if (!res.ok) {
    let kind = 'error'
    let message = res.statusText
    try {
      const j = await res.json()
      kind = j.error ?? kind
      message = j.message ?? message
    } catch {
      /* not JSON (proxy error page) */
    }
    throw new ApiError(res.status, kind, message)
  }
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

export interface Status {
  setup: boolean
  authenticated: boolean
  name?: string
  pack: { id: string; version: string }
}

export const api = {
  status: () => request<Status>('GET', '/api/status', undefined, { silent401: true }),
  setup: (name: string, password: string) => request<{ ok: boolean }>('POST', '/api/setup', { name, password }),
  login: (password: string) => request<{ ok: boolean }>('POST', '/api/login', { password }, { silent401: true }),
  logout: () => request<{ ok: boolean }>('POST', '/api/logout', {}),
  changePassword: (current: string, next: string) => request<{ ok: boolean }>('POST', '/api/password', { current, new: next }, { silent401: true }),
  pack: () => request<Pack>('GET', '/api/pack'),
  state: () => request<AppState>('GET', '/api/state'),
  get: <T>(path: string) => request<T>('GET', path),
  send: <T>(method: 'POST' | 'PUT' | 'DELETE', path: string, body?: unknown) => request<T>(method, path, body ?? {}),
  pushKey: () => request<{ publicKey: string }>('GET', '/api/push/key'),
  pushSubscribe: (sub: unknown) => request<{ ok: boolean }>('POST', '/api/push/subscribe', sub),
  pushUnsubscribe: (endpoint: string) => request<{ ok: boolean }>('POST', '/api/push/unsubscribe', { endpoint }),
  pushTest: () => request<{ delivered: number }>('POST', '/api/push/test', {}),
  importBackup: (data: unknown) => request<{ ok: boolean; logs: number; reviews: number }>('POST', '/api/import', data),
}
