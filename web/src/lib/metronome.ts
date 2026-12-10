import { stepFor, type ClickMode } from './click'

export interface MetroConfig {
  bpm: number
  beats: number // beats per bar
  subdivision: 1 | 2 | 3 | 4
  mode: ClickMode
  volume: number // 0-100
}

export type BeatListener = (beat: number, sub: number) => void

const LOOKAHEAD_S = 0.15
const TICK_MS = 25

/**
 * Click generator on the Web Audio clock. A timer wakes up every 25 ms and
 * schedules every click that falls into the next 150 ms; the audio hardware
 * keeps the time, so the JS event loop can jitter without the click drifting.
 * Tempo, mode and volume changes apply from the next scheduled step.
 */
export class Metronome {
  private ctx: AudioContext | null = null
  private master: GainNode | null = null
  private worker: Worker | null = null
  private fallback: ReturnType<typeof setInterval> | null = null
  private nextTime = 0
  private beat = 0
  private sub = 0
  private running = false
  cfg: MetroConfig
  onBeat: BeatListener | null = null

  constructor(cfg: MetroConfig) {
    this.cfg = { ...cfg }
  }

  get isRunning() {
    return this.running
  }

  update(patch: Partial<MetroConfig>) {
    this.cfg = { ...this.cfg, ...patch }
    if (patch.volume !== undefined && this.master) this.master.gain.value = this.cfg.volume / 100
    if (patch.beats !== undefined && this.beat >= this.cfg.beats) this.beat = 0
  }

  async start() {
    if (this.running) return
    if (!this.ctx) {
      const Ctor = window.AudioContext ?? (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext
      this.ctx = new Ctor({ latencyHint: 'interactive' })
      this.master = this.ctx.createGain()
      this.master.connect(this.ctx.destination)
    }
    this.master!.gain.value = this.cfg.volume / 100
    if (this.ctx.state === 'suspended') await this.ctx.resume()
    this.beat = 0
    this.sub = 0
    this.nextTime = this.ctx.currentTime + 0.06
    this.running = true
    this.startTimer()
  }

  stop() {
    this.running = false
    if (this.worker) this.worker.postMessage({ cmd: 'stop' })
    if (this.fallback) clearInterval(this.fallback)
    this.fallback = null
  }

  /** Play one short click now, e.g. as the "switch exercise" cue. */
  async chime() {
    if (!this.ctx) {
      const Ctor = window.AudioContext ?? (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext
      this.ctx = new Ctor()
      this.master = this.ctx.createGain()
      this.master.connect(this.ctx.destination)
    }
    if (this.ctx.state === 'suspended') await this.ctx.resume()
    const t = this.ctx.currentTime
    this.master!.gain.value = Math.max(this.cfg.volume, 40) / 100
    this.blip(t, 660, 0.12)
    this.blip(t + 0.14, 880, 0.18)
  }

  destroy() {
    this.stop()
    this.worker?.terminate()
    this.worker = null
    void this.ctx?.close()
    this.ctx = null
  }

  private startTimer() {
    if (!this.worker) {
      try {
        this.worker = new Worker(new URL('./tick.worker.ts', import.meta.url), { type: 'module' })
        this.worker.onmessage = () => this.pump()
      } catch {
        this.worker = null
      }
    }
    if (this.worker) this.worker.postMessage({ cmd: 'start', ms: TICK_MS })
    else this.fallback = setInterval(() => this.pump(), TICK_MS)
  }

  private pump() {
    if (!this.running || !this.ctx) return
    while (this.nextTime < this.ctx.currentTime + LOOKAHEAD_S) {
      this.scheduleStep(this.nextTime)
      const perBeat = 60 / this.cfg.bpm
      this.nextTime += perBeat / this.cfg.subdivision
      this.sub++
      if (this.sub >= this.cfg.subdivision) {
        this.sub = 0
        this.beat = (this.beat + 1) % this.cfg.beats
      }
    }
  }

  private scheduleStep(time: number) {
    const step = stepFor(this.beat, this.sub, this.cfg.mode)
    if (step.play) {
      const freq = step.subdivision ? 600 : step.accent ? 1200 : 900
      this.blip(time, freq, step.subdivision ? 0.025 : 0.05, step.subdivision ? 0.45 : 1)
    }
    const beat = this.beat
    const sub = this.sub
    const ms = Math.max(0, (time - this.ctx!.currentTime) * 1000)
    if (this.onBeat) setTimeout(() => this.running && this.onBeat?.(beat, sub), ms)
  }

  private blip(time: number, freq: number, dur: number, level = 1) {
    const ctx = this.ctx!
    const osc = ctx.createOscillator()
    const g = ctx.createGain()
    osc.type = 'square'
    osc.frequency.value = freq
    g.gain.setValueAtTime(0.0001, time)
    g.gain.exponentialRampToValueAtTime(0.5 * level, time + 0.002)
    g.gain.exponentialRampToValueAtTime(0.0001, time + dur)
    osc.connect(g).connect(this.master!)
    osc.start(time)
    osc.stop(time + dur + 0.02)
  }
}
