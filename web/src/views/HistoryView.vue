<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useData, newId } from '@/stores/data'
import { exerciseName } from '@/lib/exercises'
import { addDays, isoWeekday, mondayOnOrBefore, positionOf } from '@/lib/plan'

const { t } = useI18n()
const data = useData()
const lang = computed(() => data.lang)
const logs = computed(() => [...(data.app?.logs ?? [])].sort((a, b) => b.date.localeCompare(a.date) || b.startedAt.localeCompare(a.startedAt)))
const shown = ref(20)
const adding = ref(false)
const form = reactive({ date: data.today, minutes: 30, voice: null as number | null, notes: '' })
const error = ref('')

const minutesByDay = computed(() => {
  const m = new Map<string, number>()
  for (const l of logs.value) m.set(l.date, (m.get(l.date) ?? 0) + l.durationSec / 60)
  return m
})
const WEEKS = 26
const cells = computed(() => {
  const mon = mondayOnOrBefore(data.today)
  const first = addDays(mon, -(WEEKS - 1) * 7)
  const out: { d: string; cls: string; title: string }[] = []
  for (let i = 0; i < WEEKS * 7; i++) {
    const d = addDays(first, i)
    const mins = Math.round(minutesByDay.value.get(d) ?? 0)
    const cls = d > data.today ? 'hide' : mins === 0 ? '' : mins < 30 ? 'l1' : mins < 60 ? 'l2' : 'l3'
    out.push({ d, cls, title: `${d}: ${mins} min` })
  }
  return out
})
const weekly = computed(() => {
  const mon = mondayOnOrBefore(data.today)
  return Array.from({ length: 8 }, (_, k) => {
    const start = addDays(mon, -(7 - k) * 7)
    let mins = 0
    for (let i = 0; i < 7; i++) mins += minutesByDay.value.get(addDays(start, i)) ?? 0
    return { start, mins: Math.round(mins) }
  })
})
const maxWeek = computed(() => Math.max(60, ...weekly.value.map((w) => w.mins)))
const totalHours = computed(() => (logs.value.reduce((a, l) => a + l.durationSec, 0) / 3600).toFixed(1))
const voiceAvg = computed(() => {
  const v = logs.value.filter((l) => l.voiceScore != null).slice(0, 10)
  return v.length ? (v.reduce((a, l) => a + (l.voiceScore ?? 0), 0) / v.length).toFixed(1) : '–'
})

async function remove(id: string) {
  if (confirm(t('history.confirmDelete'))) await data.deleteLog(id)
}
async function addManual() {
  error.value = ''
  if (!data.pack || !data.app) return
  const pos = positionOf(data.pack, data.app.settings.planStart, form.date)
  const week = 'week' in pos ? pos.week : 0
  try {
    await data.saveLog({
      id: newId(),
      date: form.date,
      startedAt: new Date(form.date + 'T12:00:00').toISOString(),
      durationSec: Math.max(1, Math.round(form.minutes * 60)),
      week,
      day: isoWeekday(form.date),
      blocksDone: [],
      voiceScore: form.voice,
      notes: form.notes.trim(),
    })
    adding.value = false
    form.notes = ''
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
}
const fmtDate = (iso: string) => new Date(iso + 'T12:00:00Z').toLocaleDateString(lang.value, { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' })
</script>

<template>
  <div class="page">
    <header class="page-head">
      <h1>{{ t('history.title') }}</h1>
      <button class="btn small" :aria-expanded="adding" @click="adding = !adding">{{ t('history.addManual') }}</button>
    </header>

    <div class="stack">
      <form v-if="adding" class="card accent stack" @submit.prevent="addManual">
        <div class="fields">
          <label class="field"><span>{{ t('history.date') }}</span><input v-model="form.date" type="date" :max="data.today" required /></label>
          <label class="field"><span>{{ t('history.minutes') }}</span><input v-model.number="form.minutes" type="number" min="1" max="600" required /></label>
        </div>
        <label class="field"><span>{{ t('session.voice') }}: {{ form.voice ?? '–' }}</span><input type="range" min="0" max="10" :value="form.voice ?? 5" @input="form.voice = +($event.target as HTMLInputElement).value" /></label>
        <label class="field"><span>{{ t('session.notes') }}</span><textarea v-model="form.notes" maxlength="4000" /></label>
        <p v-if="error" class="err" role="alert">{{ error }}</p>
        <div class="row"><button class="btn primary">{{ t('common.save') }}</button><button type="button" class="btn" @click="adding = false">{{ t('common.cancel') }}</button></div>
      </form>

      <section class="card">
        <dl class="stats">
          <div class="stat"><dt>{{ t('history.sessions') }}</dt><dd>{{ logs.length }}</dd></div>
          <div class="stat"><dt>{{ t('history.hours') }}</dt><dd>{{ totalHours }}</dd></div>
          <div class="stat"><dt>{{ t('history.streak') }}</dt><dd>{{ data.streakDays }}</dd></div>
          <div class="stat"><dt>{{ t('history.voiceAvg') }}</dt><dd>{{ voiceAvg }}</dd></div>
        </dl>
      </section>

      <section class="card">
        <h2>{{ t('history.heat') }}</h2>
        <div class="heat" role="img" :aria-label="t('history.heat')">
          <i v-for="c in cells" :key="c.d" :class="c.cls" :style="c.cls === 'hide' ? 'visibility:hidden' : ''" :title="c.title" />
        </div>
      </section>

      <section class="card stack tight-stack">
        <h2>{{ t('history.weekly') }}</h2>
        <div v-for="w in weekly" :key="w.start" class="week-row">
          <span class="muted">{{ w.start.slice(5) }}</span>
          <div class="bar"><i :style="{ width: (w.mins / maxWeek) * 100 + '%' }" /></div>
          <span>{{ w.mins }} min</span>
        </div>
      </section>

      <section class="card">
        <h2>{{ t('history.list') }}</h2>
        <p v-if="!logs.length" class="muted">{{ t('history.empty') }}</p>
        <table v-else class="table small">
          <tbody>
            <tr v-for="l in logs.slice(0, shown)" :key="l.id">
              <td class="when">
                <strong class="cap date">{{ fmtDate(l.date) }}</strong>
                <span class="muted">{{ t('history.week', { n: l.week }) }}</span>
              </td>
              <td>
                {{ Math.round(l.durationSec / 60) }} min<span v-if="l.voiceScore != null"> · {{ t('history.voice') }} {{ l.voiceScore }}/10</span>
                <span v-if="l.blocksDone.length" class="muted"> · {{ l.blocksDone.length }} {{ t('history.blocks') }}</span>
                <div v-if="l.bpms" class="muted">{{ Object.entries(l.bpms).map(([k, v]) => `${exerciseName(data.pack, lang, k)} ${v}`).join(' · ') }}</div>
                <div v-if="l.notes" class="muted pre">{{ l.notes }}</div>
              </td>
              <td class="end"><button class="btn icon ghost" :aria-label="t('common.delete')" @click="remove(l.id)">✕</button></td>
            </tr>
          </tbody>
        </table>
        <button v-if="logs.length > shown" class="btn block" @click="shown += 20">{{ t('history.more') }}</button>
      </section>
    </div>
  </div>
</template>

<style scoped>
.date { display: block; }
</style>
