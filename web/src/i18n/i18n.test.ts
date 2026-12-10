import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import ptBR from './pt-BR'
import en from './en'

function flat(o: Record<string, unknown>, prefix = ''): Record<string, string> {
  const out: Record<string, string> = {}
  for (const [k, v] of Object.entries(o)) {
    if (v && typeof v === 'object') Object.assign(out, flat(v as Record<string, unknown>, prefix + k + '.'))
    else out[prefix + k] = String(v)
  }
  return out
}
const pt = flat(ptBR)
const e = flat(en)

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((f) => {
    const p = join(dir, f)
    if (statSync(p).isDirectory()) return f === 'i18n' ? [] : sources(p)
    return /\.(vue|ts)$/.test(f) && !f.endsWith('.test.ts') ? [p] : []
  })
}

describe('messages', () => {
  it('both languages have exactly the same keys and the same placeholders', () => {
    expect(Object.keys(e).sort()).toEqual(Object.keys(pt).sort())
    const ph = (s: string) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(',')
    for (const k of Object.keys(pt)) expect(ph(e[k]), k).toBe(ph(pt[k]))
  })

  it('every literal t() key used in the source exists', () => {
    const used = new Set<string>()
    const prefixes = new Set<string>()
    for (const f of sources(join(import.meta.dirname, '..'))) {
      const src = readFileSync(f, 'utf8')
      for (const m of src.matchAll(/\bt\('([A-Za-z0-9_.]+)'(\s*\+)?/g)) (m[2] ? prefixes : used).add(m[1])
    }
    const missing = [...used].filter((k) => !(k in pt))
    expect(missing).toEqual([])
    for (const p of prefixes) expect(Object.keys(pt).some((k) => k.startsWith(p)), `prefix ${p}`).toBe(true)
    expect(used.size).toBeGreaterThan(100)
  })

  it('no message uses characters that vue-i18n treats specially by accident', () => {
    for (const [k, v] of Object.entries(pt)) {
      expect(v.includes('@'), k).toBe(false)
      const pipes = (v.match(/\|/g) ?? []).length
      expect(pipes <= 1, k).toBe(true)
    }
  })
})
