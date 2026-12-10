<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useData } from '@/stores/data'
import { useSession } from '@/stores/session'
import { addDays, isoWeekday, mondayOnOrBefore } from '@/lib/plan'
import { buildSession, interleaveSeconds, totalMinutes } from '@/lib/session'
import { sessionLabels } from '@/lib/labels'
import { loc } from '@/lib/loc'

const { t } = useI18n()
const router = useRouter()
const data = useData()
const session = useSession()

const pos = computed(() => data.position)
const pack = computed(() => data.pack!)
const lang = computed(() => data.lang)
const weekNo = computed(() => (pos.value && 'week' in pos.value ? pos.value.week : 0))
const dayNo = computed(() => (pos.value && 'day' in pos.value ? pos.value.day : isoWeekday(data.today)))
const planWeek = computed(() => (pos.value?.kind === 'week' ? pos.value.plan : undefined))
const rot = computed(() => pack.value.rotation.find((r) => r.day === dayNo.value))
const isRest = computed(() => !!rot.value?.rest)

const blocks = computed(() => buildSession(pack.value, weekNo.value, dayNo.value, planWeek.value, lang.value, sessionLabels(t)))
const shortBlocks = computed(() => buildSession(pack.value, weekNo.value, dayNo.value, planWeek.value, lang.value, sessionLabels(t), true))

const todayLogs = computed(() => (data.app?.logs ?? []).filter((l) => l.date === data.today))
const todayMinutes = computed(() => Math.round(todayLogs.value.reduce((a, l) => a + l.durationSec, 0) / 60))

const weekDots = computed(() => {
  const mon = mondayOnOrBefore(data.today)
  const days = new Set((data.app?.logs ?? []).filter((l) => l.durationSec > 0).map((l) => l.date))
  return Array.from({ length: 7 }, (_, i) => {
    const d = addDays(mon, i)
    return { d, done: days.has(d), today: d === data.today, future: d > data.today }
  })
})

const notifHint = computed(() => {
  const r = data.settings?.reminders
  return !!r?.enabled && typeof Notification !== 'undefined' && Notification.permission !== 'granted' && !r.webhookUrl
})

function startPlanThisWeek() {
  const s = data.settings
  if (!s) return
  void data.saveSettings({ ...s, planStart: mondayOnOrBefore(data.today) })
}

function start(short: boolean) {
  const list = short ? shortBlocks.value : blocks.value
  // the closing log is a form, not a timed block
  session.begin({ date: data.today, week: weekNo.value, day: dayNo.value, short }, list.filter((b) => !b.logForm), interleaveSeconds(pack.value))
  void router.push('/session')
}
const dayName = (iso: string) => new Date(iso + 'T12:00:00Z').toLocaleDateString(lang.value, { weekday: 'short', timeZone: 'UTC' })
const longDate = computed(() => new Date(data.today + 'T12:00:00Z').toLocaleDateString(lang.value, { weekday: 'long', day: 'numeric', month: 'long', timeZone: 'UTC' }))
</script>

<template>
  <div class="page wide">
    <header class="page-head">
      <div>
        <h1>{{ t('today.title') }}</h1>
        <p class="muted small cap">{{ longDate }}</p>
      </div>
      <span v-if="data.streakDays" class="pill warn" :title="t('today.streakHint')">🔥 {{ t('today.streak', data.streakDays) }}</span>
    </header>

    <div class="stack">
      <div v-if="notifHint" class="banner">
        {{ t('today.notifHint') }} <RouterLink to="/settings">{{ t('nav.settings') }}</RouterLink>
      </div>

      <!-- where we are in the plan -->
      <section v-if="pos?.kind === 'unset'" class="card accent stack">
        <div>
          <h2>{{ t('today.setStartTitle') }}</h2>
          <p class="muted">{{ t('today.setStartBody') }}</p>
        </div>
        <div class="row">
          <button class="btn primary" @click="startPlanThisWeek">{{ t('today.startThisWeek', { date: mondayOnOrBefore(data.today) }) }}</button>
          <RouterLink class="btn" to="/settings">{{ t('today.pickDate') }}</RouterLink>
        </div>
      </section>

      <section v-else-if="pos?.kind === 'before'" class="empty">
        <h2>{{ t('today.before', { n: pos.daysUntil }) }}</h2>
        <p>{{ t('today.beforeBody') }}</p>
      </section>

      <div v-else-if="pos" class="cols">
        <!-- today's session comes first: it is what the person opened the app for -->
        <section v-if="session.active" class="card accent stack">
          <h2>{{ t('today.inProgress') }}</h2>
          <RouterLink class="btn primary big block" to="/session">{{ t('today.continue') }}</RouterLink>
        </section>

        <section v-else class="card stack">
          <div class="card-head">
            <h2>{{ isRest ? t('today.restTitle') : t('today.sessionTitle') }}</h2>
            <span v-if="data.practicedToday" class="pill good">✓ {{ t('today.done', { n: todayMinutes }) }}</span>
          </div>

          <template v-if="isRest">
            <p class="muted">{{ t('today.restBody') }}</p>
            <button class="btn" @click="start(true)">{{ t('today.practiceAnyway') }}</button>
          </template>
          <template v-else>
            <dl v-if="rot" class="focus-list">
              <div>
                <dt>{{ t('session.labels.focusToday') }}</dt>
                <dd>{{ loc(rot.guitar, lang) }}</dd>
              </div>
              <div>
                <dt>{{ t('session.labels.voiceToday') }}</dt>
                <dd>{{ loc(rot.voice, lang) }}</dd>
              </div>
            </dl>
            <div class="row">
              <button class="btn primary big grow main-action" @click="start(false)">{{ t('today.start') }}</button>
              <button class="btn big grow" @click="start(true)">{{ t('today.short', { n: totalMinutes(shortBlocks) }) }}</button>
            </div>
            <table class="table small num">
              <tbody>
                <tr v-for="b in blocks" :key="b.id">
                  <td>{{ b.title }}</td>
                  <td class="muted end">{{ b.minutes }} min</td>
                </tr>
                <tr>
                  <td><strong>{{ t('today.total') }}</strong></td>
                  <td class="end"><strong>{{ totalMinutes(blocks) }} min</strong></td>
                </tr>
              </tbody>
            </table>
            <p class="muted small">{{ loc(pack.routine.shortDayNote, lang) }}</p>
          </template>
        </section>

        <section class="card">
          <div class="row between">
            <span class="pill">{{ t('today.weekOf', { n: pos.week, total: pack.weeks.length }) }}</span>
            <span class="pill">{{ t('today.cycle', { n: pos.cycle }) }}</span>
          </div>
          <h2 style="margin-top: var(--s-3)">
            {{ pos.kind === 'week' ? loc(pos.plan.title, lang) : loc(pos.block.theme, lang) }}
          </h2>
          <p v-if="pos.kind === 'week' && pos.plan.shortMilestone" class="muted small">
            <strong>{{ t('today.goal') }}:</strong> {{ loc(pos.plan.shortMilestone, lang) }}
          </p>
          <p v-else-if="pos.kind === 'thematic'" class="muted small">{{ loc(pos.block.content, lang) }}</p>
          <ul class="week-dots" :aria-label="t('today.weekDots')">
            <li v-for="d in weekDots" :key="d.d" :class="{ done: d.done, today: d.today, future: d.future }" :aria-current="d.today ? 'date' : undefined">
              <span>{{ dayName(d.d) }}<b v-if="d.done" class="sr-only"> ✓</b></span>
              <i />
            </li>
          </ul>
          <RouterLink class="btn block" :to="'/plan/' + pos.week">{{ t('today.seeWeek') }}</RouterLink>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.main-action { flex-grow: 3; }
</style>
