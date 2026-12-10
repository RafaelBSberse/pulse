<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useData, newId } from '@/stores/data'
import LineChart from '@/components/LineChart.vue'
import { loc } from '@/lib/loc'

const { t } = useI18n()
const data = useData()
const pack = computed(() => data.pack!)
const lang = computed(() => data.lang)
const rv = computed(() => pack.value.review)

const kind = ref<'weekly' | 'sim1' | 'sim2'>('weekly')
const scores = reactive<Record<string, number>>({})
const voice = ref<number | null>(null)
const notes = ref('')
const picked = ref<string[]>([])
const showForm = ref(false)
const error = ref('')

const total = computed(() => Object.values(scores).reduce((a, b) => a + b, 0))
const complete = computed(() => rv.value.items.every((i) => scores[i.id] >= rv.value.scale.min))
const weekNo = computed(() => (data.position && 'week' in data.position ? data.position.week : 0))
const lowest = computed(() =>
  [...rv.value.items].filter((i) => scores[i.id]).sort((a, b) => scores[a.id] - scores[b.id]).slice(0, 2).map((i) => i.id),
)
const history = computed(() => [...(data.app?.reviews ?? [])].sort((a, b) => a.date.localeCompare(b.date) || (a.createdAt ?? '').localeCompare(b.createdAt ?? '')))
const chart = computed(() => history.value.filter((r) => r.kind === 'weekly').slice(-10).map((r) => ({ x: r.date.slice(5), y: r.total })))
const itemName = (id: string) => loc(rv.value.items.find((i) => i.id === id)?.name, lang.value)

function open() {
  for (const i of rv.value.items) delete scores[i.id]
  voice.value = null
  notes.value = ''
  picked.value = []
  error.value = ''
  showForm.value = true
}
function pick(id: string) {
  const i = picked.value.indexOf(id)
  if (i >= 0) picked.value.splice(i, 1)
  else if (picked.value.length < 2) picked.value.push(id)
}
async function save() {
  error.value = ''
  try {
    await data.saveReview({
      id: newId(),
      date: data.today,
      week: weekNo.value,
      kind: kind.value,
      scores: { ...scores },
      total: total.value,
      voiceScore: voice.value,
      priorities: picked.value.length ? picked.value : lowest.value,
      notes: notes.value.trim(),
    })
    showForm.value = false
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
}
async function remove(id: string) {
  if (confirm(t('review.confirmDelete'))) await data.deleteReview(id)
}
const shortDate = (iso: string) => new Date(iso + 'T12:00:00Z').toLocaleDateString(lang.value, { day: 'numeric', month: 'short', timeZone: 'UTC' })
function verdict(r: { kind: string; total: number }) {
  if (r.kind === 'sim1') return r.total >= rv.value.thresholds.sim1
  if (r.kind === 'sim2') return r.total >= rv.value.thresholds.sim2
  return null
}
</script>

<template>
  <h1>{{ t('review.title') }}</h1>

  <div v-if="!showForm" class="stack">
    <section class="card stack">
      <p>{{ t('review.intro') }}</p>
      <label class="field">
        <span>{{ t('review.kind') }}</span>
        <select v-model="kind">
          <option value="weekly">{{ t('review.kinds.weekly') }}</option>
          <option value="sim1">{{ t('review.kinds.sim1', { n: rv.thresholds.sim1 }) }}</option>
          <option value="sim2">{{ t('review.kinds.sim2', { n: rv.thresholds.sim2 }) }}</option>
        </select>
      </label>
      <button class="btn primary big" @click="open">{{ t('review.start') }}</button>
    </section>

    <section v-if="chart.length" class="card">
      <h2>{{ t('review.evolution') }}</h2>
      <LineChart :points="chart" :max="rv.maxTotal" :label="t('review.evolution')" :lines="[{ y: rv.thresholds.sim1, label: 'sim 1' }, { y: rv.thresholds.sim2, label: 'sim 2' }]" />
    </section>

    <section v-if="history.length" class="card">
      <h2>{{ t('review.history') }}</h2>
      <table class="table small">
        <tbody>
          <tr v-for="r in [...history].reverse()" :key="r.id">
            <td>{{ shortDate(r.date) }}<br /><span class="muted">{{ t('review.kindShort.' + r.kind) }}</span></td>
            <td>
              <strong>{{ r.total }}/{{ rv.maxTotal }}</strong>
              <span v-if="verdict(r) !== null" class="pill" :class="verdict(r) ? 'good' : 'warn'"> {{ verdict(r) ? t('review.passed') : t('review.notYet') }}</span>
              <br /><span class="muted">{{ (r.priorities ?? []).map(itemName).join(' · ') }}</span>
            </td>
            <td style="text-align: right"><button class="btn small ghost" :aria-label="t('common.delete')" @click="remove(r.id)">✕</button></td>
          </tr>
        </tbody>
      </table>
    </section>

    <details>
      <summary>{{ t('review.how') }}</summary>
      <h3>{{ t('review.howRecord') }}</h3>
      <ul class="tight"><li v-for="(x, i) in rv.how.record" :key="i">{{ loc(x, lang) }}</li></ul>
      <h3>{{ t('review.howListen') }}</h3>
      <ul class="tight"><li v-for="(x, i) in rv.how.listen" :key="i">{{ loc(x, lang) }}</li></ul>
    </details>
    <details>
      <summary>{{ t('review.quarterly') }}</summary>
      <ul class="tight"><li v-for="(x, i) in pack.quarterlyRitual" :key="i">{{ loc(x, lang) }}</li></ul>
    </details>
  </div>

  <form v-else class="stack" @submit.prevent="save">
    <p class="muted small">{{ loc(rv.scaleHint, lang) }}</p>
    <section v-for="i in rv.items" :key="i.id" class="card">
      <strong>{{ loc(i.name, lang) }}</strong>
      <p class="muted small" style="margin: 0.2rem 0 0.6rem">{{ loc(i.observe, lang) }}</p>
      <div class="seg" role="radiogroup" :aria-label="loc(i.name, lang)">
        <button v-for="n in rv.scale.max - rv.scale.min + 1" :key="n" type="button" role="radio" :aria-checked="scores[i.id] === n + rv.scale.min - 1" :class="{ on: scores[i.id] === n + rv.scale.min - 1 }" @click="scores[i.id] = n + rv.scale.min - 1">{{ n + rv.scale.min - 1 }}</button>
      </div>
    </section>
    <section class="card">
      <div class="row between"><strong>{{ t('review.total') }}</strong><strong>{{ total }} / {{ rv.maxTotal }}</strong></div>
    </section>
    <section class="card stack">
      <h2>{{ t('review.priorities') }}</h2>
      <p class="muted small">{{ loc(rv.priorities, lang) }}</p>
      <label v-for="i in rv.items" :key="i.id" class="check">
        <input type="checkbox" :checked="picked.includes(i.id)" :disabled="!picked.includes(i.id) && picked.length >= 2" @change="pick(i.id)" />
        {{ loc(i.name, lang) }}<span v-if="lowest.includes(i.id) && complete" class="pill warn">{{ t('review.lowest') }}</span>
      </label>
    </section>
    <label class="card field">
      <span>{{ t('session.voice') }}: <strong>{{ voice ?? '–' }}</strong> / 10</span>
      <input type="range" min="0" max="10" :value="voice ?? 5" @input="voice = +($event.target as HTMLInputElement).value" />
    </label>
    <label class="card field"><span>{{ t('session.notes') }}</span><textarea v-model="notes" maxlength="4000" /></label>
    <p v-if="error" class="err">{{ error }}</p>
    <div class="row">
      <button class="btn primary big grow" :disabled="!complete">{{ t('common.save') }}</button>
      <button type="button" class="btn" @click="showForm = false">{{ t('common.cancel') }}</button>
    </div>
    <p v-if="!complete" class="muted small">{{ t('review.fillAll') }}</p>
  </form>
</template>
