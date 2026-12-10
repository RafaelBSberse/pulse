// Types for the content pack and the server state. The pack is large; only the
// parts the app reads are described.

export type Loc = Record<string, string>
export type Lang = 'pt-BR' | 'en'

export interface PackPillar { id: string; name: Loc; trains: Loc; why: Loc }
export interface PackCycle { id: number; weeks: [number, number]; theme: Loc; milestone: Loc }
export interface WeekPillar { pillar: string; label: Loc; text: Loc }
export interface PackWeek {
  n: number
  cycle: number
  title: Loc
  intro?: Loc
  pillars: WeekPillar[]
  extras: Loc[]
  milestone?: Loc
  goal?: Loc
  criteria?: Loc[]
  criteriaTitle?: Loc
  shortMilestone?: Loc
}
export interface RoutineBlock { id: string; minutes: number; title: Loc; desc: Loc }
export interface ReviewItem { id: string; name: Loc; observe: Loc }
export interface CatalogItem { name: Loc; what: Loc; train: Loc }
export interface ThematicCycle { id: number; theme: Loc; content: Loc }

export interface Pack {
  schema: number
  id: string
  version: string
  title: Loc
  pillars: PackPillar[]
  cycles: PackCycle[]
  planNote?: Loc
  cycleIntros: Record<string, Loc>
  weeks: PackWeek[]
  thematicCycles: ThematicCycle[]
  metronome: {
    startPercent: number
    stepBpm: number
    cleanToAdvance: number
    errorsToDrop: number
    dropBpm: number
    cleanupMinutes: number
    clickOnOneFromCycle: number
    rules: Loc[]
  }
  routine: { standard: RoutineBlock[]; shortDayNote: Loc; setPhase: RoutineBlock[]; setPhaseFromWeek: number }
  warmup: { hands: Loc[]; voice: Loc[] }
  rotation: { day: number; rest?: boolean; guitar: Loc; voice: Loc }[]
  ladder: { levels: { level: number; guitar: Loc; voice: Loc; tempo: Loc; volume: Loc }[]; rule: Loc }
  dissociation: { intro: Loc; exercises: { n: number; title: Loc; desc: Loc }[]; tail?: Loc }
  catalog: Record<string, CatalogItem[]>
  fundamentals: { id: string; n: number; title: Loc; sections: { label: Loc; text: Loc }[] }[]
  care: { rules: Loc[]; alerts: Loc[] }
  lost: { symptom: Loc; cause: Loc; train: Loc }[]
  hardSpots: { type: Loc; notice: Loc; exercise: Loc }[]
  songMethod: Loc[]
  quarterlyRitual: Loc[]
  review: {
    items: ReviewItem[]
    scale: { min: number; max: number }
    maxTotal: number
    thresholds: { sim1: number; sim2: number }
    scaleHint: Loc
    priorities: Loc
    how: { record: Loc[]; listen: Loc[] }
  }
  practiceRules: { interleaveMinutes: [number, number]; microRestSeconds: [number, number]; notes: Loc[] }
}

// ---- server state (mirrors internal/store) ----

export interface Reminders { enabled: boolean; times: string[]; days: number[]; webhookUrl: string }
export interface MetronomePrefs { beats: number; clickMode: 'all' | 'one' | 'twoFour'; volume: number }
export interface Settings { language: Lang; timezone: string; planStart: string; reminders: Reminders; metronome: MetronomePrefs }

export interface PracticeLog {
  id: string
  date: string
  startedAt: string
  durationSec: number
  week: number
  day: number
  blocksDone: string[]
  voiceScore?: number | null
  notes?: string
  bpms?: Record<string, number>
}
export interface Song {
  title: string
  artist?: string
  seconds?: number
  bpm: number
  stage: number
  notes?: string
  createdAt?: string
  updatedAt?: string
}
export interface Review {
  id: string
  date: string
  week: number
  kind: 'weekly' | 'sim1' | 'sim2'
  scores: Record<string, number>
  total: number
  voiceScore?: number | null
  priorities?: string[]
  notes?: string
  createdAt?: string
}
export interface WeekProgress { done: boolean; notes?: string; updatedAt?: string }
export interface BPMRecord { bpm: number; updatedAt?: string }

export interface AppState {
  settings: Settings
  logs: PracticeLog[]
  songs: Record<string, Song>
  reviews: Review[]
  weeks: Record<string, WeekProgress>
  exerciseBpms: Record<string, BPMRecord>
}
