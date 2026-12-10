import type { Labels } from './session'

type T = (key: string) => string

export function sessionLabels(t: T): Labels {
  return {
    hands: t('session.labels.hands'),
    voice: t('session.labels.voice'),
    focusToday: t('session.labels.focusToday'),
    voiceToday: t('session.labels.voiceToday'),
    weekPillars: t('session.labels.weekPillars'),
    ladderRule: t('session.labels.ladderRule'),
    dissociation: t('session.labels.dissociation'),
    songMethod: t('session.labels.songMethod'),
    weekGoal: t('session.labels.weekGoal'),
    weekExtras: t('session.labels.weekExtras'),
  }
}
