<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useData } from '@/stores/data'
import { addDays } from '@/lib/plan'
import { loc } from '@/lib/loc'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const data = useData()
const pack = computed(() => data.pack!)
const lang = computed(() => data.lang)

const current = computed(() => (data.position && 'week' in data.position ? data.position.week : 0))
const selected = computed(() => {
  const n = Number(route.params.week)
  return Number.isInteger(n) && n >= 1 && n <= pack.value.weeks.length ? n : 0
})
const week = computed(() => (selected.value ? pack.value.weeks[selected.value - 1] : null))
const progress = computed(() => data.app?.weeks[String(selected.value)])
const notes = ref('')
watch(selected, () => (notes.value = progress.value?.notes ?? ''), { immediate: true })

const start = computed(() => data.settings?.planStart ?? '')
function range(n: number): string {
  if (!start.value) return ''
  const a = addDays(start.value, (n - 1) * 7)
  const b = addDays(a, 6)
  const f = (iso: string) => new Date(iso + 'T12:00:00Z').toLocaleDateString(lang.value, { day: 'numeric', month: 'short', timeZone: 'UTC' })
  return `${f(a)} – ${f(b)}`
}
const doneCount = computed(() => Object.values(data.app?.weeks ?? {}).filter((w) => w.done).length)
const pillarName = (id: string) => loc(pack.value.pillars.find((p) => p.id === id)?.name, lang.value)

async function toggleDone() {
  if (!week.value) return
  await data.saveWeek(week.value.n, { done: !progress.value?.done, notes: notes.value })
}
async function saveNotes() {
  if (!week.value) return
  await data.saveWeek(week.value.n, { done: !!progress.value?.done, notes: notes.value })
}
</script>

<template>
  <!-- one week -->
  <template v-if="week">
    <button class="btn small ghost" @click="router.push('/plan')">← {{ t('plan.back') }}</button>
    <div class="stack" style="margin-top: 0.6rem">
      <div class="row between">
        <h1 style="margin: 0">{{ t('plan.week', { n: week.n }) }}</h1>
        <span v-if="week.n === current" class="pill good">{{ t('plan.now') }}</span>
      </div>
      <p class="muted" style="margin: 0">{{ loc(week.title, lang) }}<span v-if="range(week.n)"> · {{ range(week.n) }}</span></p>
      <p v-if="week.intro">{{ loc(week.intro, lang) }}</p>

      <section v-for="p in week.pillars" :key="p.pillar + p.label['pt-BR']" class="card">
        <h3>{{ loc(p.label, lang) }} <span class="pill">{{ pillarName(p.pillar) }}</span></h3>
        <p style="margin: 0">{{ loc(p.text, lang) }}</p>
      </section>
      <section v-if="week.extras.length" class="card">
        <h3>{{ t('plan.extras') }}</h3>
        <ul class="tight"><li v-for="(x, i) in week.extras" :key="i">{{ loc(x, lang) }}</li></ul>
      </section>
      <section v-if="week.goal" class="card"><h3>{{ t('plan.goal') }}</h3><p style="margin: 0">{{ loc(week.goal, lang) }}</p></section>
      <section v-if="week.criteria?.length" class="card">
        <h3>{{ week.criteriaTitle ? loc(week.criteriaTitle, lang) : t('plan.criteria') }}</h3>
        <ul class="tight"><li v-for="(x, i) in week.criteria" :key="i">{{ loc(x, lang) }}</li></ul>
      </section>
      <section v-if="week.milestone" class="card accent">
        <h3>{{ t('plan.milestone') }}</h3>
        <p style="margin: 0">{{ loc(week.milestone, lang) }}</p>
      </section>

      <section class="card stack">
        <label class="check"><input type="checkbox" :checked="progress?.done" @change="toggleDone" /> {{ t('plan.markDone') }}</label>
        <label class="field"><span>{{ t('plan.notes') }}</span><textarea v-model="notes" maxlength="4000" @blur="saveNotes" /></label>
      </section>
    </div>
  </template>

  <!-- overview -->
  <template v-else>
    <h1>{{ t('plan.title') }}</h1>
    <p class="muted">{{ t('plan.progress', { n: doneCount, total: pack.weeks.length }) }}</p>
    <p v-if="pack.planNote" class="small muted">{{ loc(pack.planNote, lang) }}</p>
    <div class="stack">
      <section v-for="c in pack.cycles" :key="c.id" class="card stack">
        <div>
          <span class="pill">{{ t('plan.cycle', { n: c.id }) }} · {{ t('plan.weeksRange', { a: c.weeks[0], b: c.weeks[1] }) }}</span>
          <h2 style="margin-top: 0.5rem">{{ loc(c.theme, lang) }}</h2>
          <p v-if="pack.cycleIntros[String(c.id)]" class="muted small">{{ loc(pack.cycleIntros[String(c.id)], lang) }}</p>
        </div>
        <RouterLink
          v-for="w in pack.weeks.filter((x) => x.cycle === c.id)"
          :key="w.n"
          :to="'/plan/' + w.n"
          class="row between"
          style="text-decoration: none; color: inherit; padding: 0.5rem 0; border-top: 1px solid var(--line)"
        >
          <span>
            <strong>{{ t('plan.week', { n: w.n }) }}</strong> · {{ loc(w.title, lang) }}
            <span v-if="range(w.n)" class="muted small"><br />{{ range(w.n) }}</span>
          </span>
          <span>
            <span v-if="w.n === current" class="pill good">{{ t('plan.now') }}</span>
            <span v-if="data.app?.weeks[String(w.n)]?.done" class="pill good">✓</span>
          </span>
        </RouterLink>
        <details>
          <summary>{{ t('plan.cycleMilestone') }}</summary>
          <p>{{ loc(c.milestone, lang) }}</p>
        </details>
      </section>

      <section class="card stack">
        <h2>{{ t('plan.afterTitle') }}</h2>
        <p class="muted small">{{ t('plan.afterBody') }}</p>
        <div v-for="b in pack.thematicCycles" :key="b.id">
          <strong>{{ t('plan.cycle', { n: b.id }) }}: {{ loc(b.theme, lang) }}</strong>
          <p class="muted small" style="margin: 0">{{ loc(b.content, lang) }}</p>
        </div>
      </section>
    </div>
  </template>
</template>
