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
  <div class="page">
    <!-- one week -->
    <template v-if="week">
      <button class="btn small ghost back" @click="router.push('/plan')">← {{ t('plan.back') }}</button>
      <header class="page-head">
        <div>
          <h1>{{ t('plan.week', { n: week.n }) }}</h1>
          <p class="muted small">{{ loc(week.title, lang) }}<span v-if="range(week.n)"> · {{ range(week.n) }}</span></p>
        </div>
        <span v-if="week.n === current" class="pill good">{{ t('plan.now') }}</span>
      </header>
      <div class="stack">
        <p v-if="week.intro">{{ loc(week.intro, lang) }}</p>

        <div class="group">
          <section v-for="p in week.pillars" :key="p.pillar + p.label['pt-BR']" class="card">
            <div class="card-head pillar">
              <h2 class="item-title">{{ loc(p.label, lang) }}</h2>
              <span class="pill">{{ pillarName(p.pillar) }}</span>
            </div>
            <p>{{ loc(p.text, lang) }}</p>
          </section>
          <section v-if="week.extras.length" class="card">
            <h2 class="item-title">{{ t('plan.extras') }}</h2>
            <ul class="tight"><li v-for="(x, i) in week.extras" :key="i">{{ loc(x, lang) }}</li></ul>
          </section>
          <section v-if="week.goal" class="card"><h2 class="item-title">{{ t('plan.goal') }}</h2><p>{{ loc(week.goal, lang) }}</p></section>
          <section v-if="week.criteria?.length" class="card">
            <h2 class="item-title">{{ week.criteriaTitle ? loc(week.criteriaTitle, lang) : t('plan.criteria') }}</h2>
            <ul class="tight"><li v-for="(x, i) in week.criteria" :key="i">{{ loc(x, lang) }}</li></ul>
          </section>
        </div>

        <section v-if="week.milestone" class="card accent">
          <h2 class="item-title">{{ t('plan.milestone') }}</h2>
          <p>{{ loc(week.milestone, lang) }}</p>
        </section>

        <section class="card stack">
          <label class="check"><input type="checkbox" :checked="progress?.done" @change="toggleDone" /> {{ t('plan.markDone') }}</label>
          <label class="field"><span>{{ t('plan.notes') }}</span><textarea v-model="notes" maxlength="4000" @blur="saveNotes" /></label>
        </section>
      </div>
    </template>

    <!-- overview -->
    <template v-else>
      <header class="page-head">
        <div>
          <h1>{{ t('plan.title') }}</h1>
          <p class="muted small">{{ t('plan.progress', { n: doneCount, total: pack.weeks.length }) }}</p>
        </div>
      </header>
      <div class="bar" aria-hidden="true"><i :style="{ width: (doneCount / pack.weeks.length) * 100 + '%' }" /></div>
      <p v-if="pack.planNote" class="small muted note">{{ loc(pack.planNote, lang) }}</p>

      <section v-for="c in pack.cycles" :key="c.id" class="cycle">
        <span class="pill">{{ t('plan.cycle', { n: c.id }) }} · {{ t('plan.weeksRange', { a: c.weeks[0], b: c.weeks[1] }) }}</span>
        <h2>{{ loc(c.theme, lang) }}</h2>
        <p v-if="pack.cycleIntros[String(c.id)]" class="muted small">{{ loc(pack.cycleIntros[String(c.id)], lang) }}</p>
        <div class="group">
          <RouterLink v-for="w in pack.weeks.filter((x) => x.cycle === c.id)" :key="w.n" :to="'/plan/' + w.n" class="list-link" :aria-current="w.n === current ? 'true' : undefined">
            <span class="two-line">
              <span><strong>{{ t('plan.week', { n: w.n }) }}</strong> · {{ loc(w.title, lang) }}</span>
              <span v-if="range(w.n)" class="muted small">{{ range(w.n) }}</span>
            </span>
            <span class="row">
              <span v-if="w.n === current" class="pill good">{{ t('plan.now') }}</span>
              <span v-if="data.app?.weeks[String(w.n)]?.done" class="pill good">✓</span>
            </span>
          </RouterLink>
          <details>
            <summary>{{ t('plan.cycleMilestone') }}</summary>
            <p>{{ loc(c.milestone, lang) }}</p>
          </details>
        </div>
      </section>

      <section class="cycle">
        <h2>{{ t('plan.afterTitle') }}</h2>
        <p class="muted small">{{ t('plan.afterBody') }}</p>
        <div class="group">
          <div v-for="b in pack.thematicCycles" :key="b.id" class="card">
            <h3>{{ t('plan.cycle', { n: b.id }) }}: {{ loc(b.theme, lang) }}</h3>
            <p class="muted small">{{ loc(b.content, lang) }}</p>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.back { margin: 0 0 var(--s-2) calc(-1 * var(--s-3)); }
.pillar { margin-bottom: var(--s-2); }
.item-title { font-size: var(--t-h3); }
.card-head .item-title { margin: 0; }
.note { margin-top: var(--s-4); }
.cycle { padding-top: var(--s-5); padding-bottom: var(--s-3); }
.cycle h2 { margin-top: var(--s-2); }
.cycle .group { margin-top: var(--s-3); }
</style>
