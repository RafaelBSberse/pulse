import type { Lang, Pack } from '@/types'
import { loc, slug } from './loc'

export interface Exercise { key: string; name: string; pillar: string }

/** The practicable exercises of the pack: every catalog entry, keyed by a stable slug of its pt-BR name. */
export function exercisesOf(pack: Pack | null, lang: Lang): Exercise[] {
  const seen = new Set<string>()
  const out: Exercise[] = []
  for (const [pillar, items] of Object.entries(pack?.catalog ?? {})) {
    for (const it of items) {
      const key = slug(loc(it.name, 'pt-BR'))
      if (seen.has(key)) continue
      seen.add(key)
      out.push({ key, name: loc(it.name, lang), pillar })
    }
  }
  return out
}

export function exerciseName(pack: Pack | null, lang: Lang, key: string): string {
  return exercisesOf(pack, lang).find((e) => e.key === key)?.name ?? key
}
