import { defineStore } from 'pinia'
import { markRaw } from 'vue'
import type { ClickMode } from '@/lib/click'
import { Metronome } from '@/lib/metronome'
import { begin, clamp, MAX_BPM, MIN_BPM, rep, type Outcome, type Progress, type Rules } from '@/lib/progression'
import { TapTempo } from '@/lib/tap'
import { useData } from './data'

const tap = new TapTempo()
let engine: Metronome | null = null

function getEngine(): Metronome {
  if (!engine) engine = markRaw(new Metronome({ bpm: 100, beats: 4, subdivision: 1, mode: 'all', volume: 80 }))
  return engine
}

export const useMetro = defineStore('metro', {
  state: () => ({
    running: false,
    bpm: 100,
    beats: 4,
    subdivision: 1 as 1 | 2 | 3 | 4,
    mode: 'all' as ClickMode,
    volume: 80,
    beat: -1, // beat being played, for the visual indicator
    exercise: '' as string, // key of the exercise being practiced ('' = free)
    progress: null as Progress | null,
    lastOutcome: null as Outcome,
    loadedPrefs: false,
  }),
  actions: {
    loadPrefs() {
      const s = useData().settings
      if (!s || this.loadedPrefs) return
      this.beats = s.metronome.beats
      this.mode = s.metronome.clickMode
      this.volume = s.metronome.volume
      this.loadedPrefs = true
      this.sync()
    },
    sync() {
      getEngine().update({ bpm: this.bpm, beats: this.beats, subdivision: this.subdivision, mode: this.mode, volume: this.volume })
    },
    async start() {
      this.sync()
      const e = getEngine()
      e.onBeat = (b) => (this.beat = b)
      await e.start()
      this.running = true
    },
    stop() {
      getEngine().stop()
      this.running = false
      this.beat = -1
    },
    async toggle() {
      if (this.running) this.stop()
      else await this.start()
    },
    setBpm(n: number) {
      this.bpm = clamp(Math.round(n), MIN_BPM, MAX_BPM)
      this.sync()
    },
    setMode(m: ClickMode) {
      this.mode = m
      this.sync()
      this.savePrefs()
    },
    setBeats(n: number) {
      this.beats = clamp(n, 1, 16)
      this.sync()
      this.savePrefs()
    },
    setSubdivision(n: 1 | 2 | 3 | 4) {
      this.subdivision = n
      this.sync()
    },
    setVolume(n: number) {
      this.volume = clamp(n, 0, 100)
      this.sync()
      this.savePrefs()
    },
    savePrefs() {
      const d = useData()
      const s = d.settings
      if (!s) return
      if (s.metronome.beats === this.beats && s.metronome.clickMode === this.mode && s.metronome.volume === this.volume) return
      d.saveSettings({ ...s, metronome: { beats: this.beats, clickMode: this.mode, volume: this.volume } }).catch(() => {})
    },
    tapTempo() {
      const b = tap.tap(performance.now())
      if (b && b >= MIN_BPM && b <= MAX_BPM) this.setBpm(b)
      return b
    },
    chime() {
      void getEngine().chime()
    },

    // ---- 3-of-3 assistant ----
    startExercise(key: string, target: number, rules: Rules) {
      this.exercise = key
      this.progress = begin(target, rules)
      this.lastOutcome = null
      this.setBpm(this.progress.bpm)
    },
    registerRep(clean: boolean, rules: Rules) {
      if (!this.progress) return
      const r = rep(this.progress, clean, rules)
      this.progress = r.next
      this.lastOutcome = r.outcome
      this.setBpm(r.next.bpm)
    },
    endExercise() {
      const best = this.progress?.best ?? 0
      const key = this.exercise
      this.progress = null
      this.exercise = ''
      this.lastOutcome = null
      return { key, best }
    },
  },
})
