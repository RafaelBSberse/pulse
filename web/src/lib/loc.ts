import type { Lang, Loc } from '@/types'

/** Pick a localized string, falling back to pt-BR (the source language of the pack). */
export function loc(v: Loc | string | undefined | null, lang: Lang): string {
  if (v == null) return ''
  if (typeof v === 'string') return v
  return v[lang] ?? v['pt-BR'] ?? Object.values(v)[0] ?? ''
}

export function slug(s: string): string {
  return (
    s
      .normalize('NFD')
      .replace(/[̀-ͯ]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '')
      .slice(0, 60) || 'x'
  )
}
