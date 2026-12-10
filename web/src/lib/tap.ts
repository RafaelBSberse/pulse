/** Tap tempo: average of the last few intervals; a pause longer than 2 s starts over. */
export class TapTempo {
  private taps: number[] = []
  constructor(private maxGapMs = 2000, private window = 6) {}

  tap(nowMs: number): number | null {
    const last = this.taps[this.taps.length - 1]
    if (last !== undefined && nowMs - last > this.maxGapMs) this.taps = []
    this.taps.push(nowMs)
    if (this.taps.length > this.window + 1) this.taps.shift()
    if (this.taps.length < 2) return null
    const span = this.taps[this.taps.length - 1] - this.taps[0]
    const avg = span / (this.taps.length - 1)
    return Math.round(60000 / avg)
  }

  reset() {
    this.taps = []
  }
}
