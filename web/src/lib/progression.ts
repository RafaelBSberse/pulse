/** The "3 of 3" tempo progression from the plan's metronome rules. */

export interface Rules {
  startPercent: number
  stepBpm: number
  cleanToAdvance: number
  errorsToDrop: number
  dropBpm: number
}

export interface Progress {
  target: number // the week's target BPM for this exercise
  bpm: number // current practice BPM
  clean: number // clean reps in a row
  errors: number // errors in a row
  best: number // highest BPM that was advanced to (clean)
  reps: number
}

export const MIN_BPM = 30
export const MAX_BPM = 300

/** Round to the nearest multiple of `step`, never below MIN_BPM. */
export function roundTo(n: number, step: number): number {
  return Math.max(MIN_BPM, Math.round(n / step) * step)
}

export function startBpm(target: number, rules: Rules): number {
  return Math.min(target, roundTo((target * rules.startPercent) / 100, rules.stepBpm))
}

export function begin(target: number, rules: Rules): Progress {
  const t = clamp(Math.round(target), MIN_BPM, MAX_BPM)
  const bpm = startBpm(t, rules)
  return { target: t, bpm, clean: 0, errors: 0, best: 0, reps: 0 }
}

export type Outcome = 'advanced' | 'dropped' | 'target' | null

/** Register one repetition. Returns the new progress and what happened. */
export function rep(p: Progress, clean: boolean, rules: Rules): { next: Progress; outcome: Outcome } {
  const n: Progress = { ...p, reps: p.reps + 1 }
  if (clean) {
    n.clean = p.clean + 1
    n.errors = 0
    if (n.clean >= rules.cleanToAdvance) {
      n.best = Math.max(p.best, p.bpm) // the BPM that was just played cleanly 3 times
      n.clean = 0
      if (p.bpm >= p.target) return { next: { ...n, bpm: p.target }, outcome: 'target' }
      n.bpm = Math.min(p.target, p.bpm + rules.stepBpm)
      return { next: n, outcome: 'advanced' }
    }
    return { next: n, outcome: null }
  }
  n.errors = p.errors + 1
  n.clean = 0
  if (n.errors >= rules.errorsToDrop) {
    n.errors = 0
    n.bpm = Math.max(MIN_BPM, p.bpm - rules.dropBpm)
    return { next: n, outcome: 'dropped' }
  }
  return { next: n, outcome: null }
}

export function clamp(n: number, lo: number, hi: number): number {
  return Math.min(hi, Math.max(lo, n))
}
