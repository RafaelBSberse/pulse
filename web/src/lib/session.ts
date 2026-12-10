import type { Lang, Pack, PackWeek, RoutineBlock } from '@/types'
import { loc } from './loc'

export interface Section { heading?: string; items: string[] }

export interface SessionBlock {
  id: string
  minutes: number
  title: string
  desc: string
  sections: Section[]
  metronome: boolean // show the metronome panel while this block runs
  logForm: boolean // the closing log block
}

export interface Labels {
  hands: string
  voice: string
  focusToday: string
  voiceToday: string
  weekPillars: string
  ladderRule: string
  dissociation: string
  songMethod: string
  weekGoal: string
  weekExtras: string
}

const METRONOME_BLOCKS = new Set(['b1', 'b3', 'b4', 'maint', 'set'])
const SHORT_STANDARD = ['b0', 'b1', 'b3', 'log'] // warm-up, blocks 2 and 4 (+ log); repertoire waits for tomorrow
const SHORT_SET = ['warmup', 'maint', 'voice', 'log']

export function routineFor(pack: Pack, week: number): RoutineBlock[] {
  return week >= pack.routine.setPhaseFromWeek && week > 0 ? pack.routine.setPhase : pack.routine.standard
}

export function totalMinutes(blocks: { minutes: number }[]): number {
  return blocks.reduce((a, b) => a + b.minutes, 0)
}

export function buildSession(
  pack: Pack,
  week: number,
  day: number,
  planWeek: PackWeek | undefined,
  lang: Lang,
  labels: Labels,
  short = false,
): SessionBlock[] {
  const rot = pack.rotation.find((r) => r.day === day)
  const routine = routineFor(pack, week)
  const keep = routine === pack.routine.setPhase ? SHORT_SET : SHORT_STANDARD
  const chosen = short ? routine.filter((b) => keep.includes(b.id)) : routine

  return chosen.map((b): SessionBlock => {
    const sections: Section[] = []
    switch (b.id) {
      case 'b0':
      case 'warmup':
        sections.push({ heading: labels.hands, items: pack.warmup.hands.map((x) => loc(x, lang)) })
        sections.push({ heading: labels.voice, items: pack.warmup.voice.map((x) => loc(x, lang)) })
        break
      case 'b1':
        if (rot) sections.push({ heading: labels.focusToday, items: [loc(rot.guitar, lang)] })
        if (planWeek?.pillars?.length) {
          sections.push({ heading: labels.weekPillars, items: planWeek.pillars.map((p) => `${loc(p.label, lang)}: ${loc(p.text, lang)}`) })
        }
        break
      case 'b2':
        if (rot) sections.push({ heading: labels.voiceToday, items: [loc(rot.voice, lang)] })
        break
      case 'b3':
        sections.push({ heading: labels.ladderRule, items: [loc(pack.ladder.rule, lang)] })
        sections.push({
          heading: labels.dissociation,
          items: pack.dissociation.exercises.map((e) => `${loc(e.title, lang)}: ${loc(e.desc, lang)}`),
        })
        break
      case 'b4':
        sections.push({ heading: labels.songMethod, items: pack.songMethod.map((x) => loc(x, lang)) })
        break
      case 'maint':
        if (planWeek?.extras?.length) sections.push({ heading: labels.weekExtras, items: planWeek.extras.map((x) => loc(x, lang)) })
        break
      case 'voice':
        if (rot) sections.push({ heading: labels.voiceToday, items: [loc(rot.voice, lang)] })
        break
      case 'set':
        if (planWeek?.goal) sections.push({ heading: labels.weekGoal, items: [loc(planWeek.goal, lang)] })
        break
    }
    return {
      id: b.id,
      minutes: b.minutes,
      title: loc(b.title, lang),
      desc: loc(b.desc, lang),
      sections,
      metronome: METRONOME_BLOCKS.has(b.id),
      logForm: b.id === 'log',
    }
  })
}

/** A random switch-exercise interval in seconds, inside the plan's 3-5 minute window. */
export function interleaveSeconds(pack: Pack, rnd: () => number = Math.random): number {
  const [lo, hi] = pack.practiceRules.interleaveMinutes
  return Math.round((lo + rnd() * (hi - lo)) * 60)
}
