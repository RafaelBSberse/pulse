import type { Pack, PackWeek, ThematicCycle } from '@/types'

const DAY_MS = 86_400_000

/** Today's date (YYYY-MM-DD) in a given IANA time zone. */
export function todayIn(tz: string, now: Date = new Date()): string {
  try {
    return new Intl.DateTimeFormat('en-CA', { timeZone: tz, year: 'numeric', month: '2-digit', day: '2-digit' }).format(now)
  } catch {
    return now.toISOString().slice(0, 10)
  }
}

function dayNumber(iso: string): number {
  const [y, m, d] = iso.split('-').map(Number)
  return Date.UTC(y, m - 1, d) / DAY_MS
}

export function diffDays(from: string, to: string): number {
  return dayNumber(to) - dayNumber(from)
}

export function addDays(iso: string, n: number): string {
  const [y, m, d] = iso.split('-').map(Number)
  return new Date(Date.UTC(y, m - 1, d + n)).toISOString().slice(0, 10)
}

/** ISO weekday: Monday = 1 ... Sunday = 7. */
export function isoWeekday(iso: string): number {
  const [y, m, d] = iso.split('-').map(Number)
  const w = new Date(Date.UTC(y, m - 1, d)).getUTCDay()
  return w === 0 ? 7 : w
}

/** The Monday on or before the given date. */
export function mondayOnOrBefore(iso: string): string {
  return addDays(iso, -(isoWeekday(iso) - 1))
}

export type Position =
  | { kind: 'unset' }
  | { kind: 'before'; daysUntil: number }
  | { kind: 'week'; week: number; day: number; cycle: number; plan: PackWeek }
  | { kind: 'thematic'; week: number; day: number; cycle: number; block: ThematicCycle; weekInBlock: number }

/** Where is "today" in the plan? Weeks 1..N come from the pack; later weeks cycle through the thematic blocks (4 weeks each). */
export function positionOf(pack: Pack, planStart: string, today: string): Position {
  if (!planStart) return { kind: 'unset' }
  const diff = diffDays(planStart, today)
  if (diff < 0) return { kind: 'before', daysUntil: -diff }
  const week = Math.floor(diff / 7) + 1
  const day = isoWeekday(today)
  if (week <= pack.weeks.length) {
    const plan = pack.weeks[week - 1]
    return { kind: 'week', week, day, cycle: plan.cycle, plan }
  }
  const extra = week - pack.weeks.length - 1
  const blocks = pack.thematicCycles
  const idx = Math.min(Math.floor(extra / 4), blocks.length - 1)
  const block = blocks[idx]
  return { kind: 'thematic', week, day, cycle: block.id, block, weekInBlock: (extra % 4) + 1 }
}

export function cycleOfWeek(pack: Pack, week: number): number {
  if (week >= 1 && week <= pack.weeks.length) return pack.weeks[week - 1].cycle
  const extra = week - pack.weeks.length - 1
  const blocks = pack.thematicCycles
  return blocks[Math.min(Math.max(Math.floor(extra / 4), 0), blocks.length - 1)].id
}

/** Practice streak: consecutive days with a log ending today (or yesterday, if today is still open). */
export function streak(logDates: Iterable<string>, today: string): number {
  const set = new Set(logDates)
  let cursor = set.has(today) ? today : addDays(today, -1)
  let n = 0
  while (set.has(cursor)) {
    n++
    cursor = addDays(cursor, -1)
  }
  return n
}
