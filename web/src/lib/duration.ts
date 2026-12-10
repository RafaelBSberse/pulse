/** Parse "3:45", "3.45", "225" (seconds) or "3m45s"-free input into seconds. Empty gives 0, junk gives null. */
export function parseDuration(input: string): number | null {
  const s = input.trim()
  if (s === '') return 0
  const m = /^(\d{1,3})[:.](\d{1,2})$/.exec(s)
  if (m) {
    const sec = Number(m[2])
    return sec < 60 ? Number(m[1]) * 60 + sec : null
  }
  if (/^\d{1,5}$/.test(s)) return Number(s)
  return null
}

export function formatDuration(seconds: number): string {
  const s = Math.max(0, Math.round(seconds))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}
