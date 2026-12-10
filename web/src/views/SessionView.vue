<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useData, newId } from '@/stores/data'
import { useMetro } from '@/stores/metro'
import { useSession } from '@/stores/session'
import { buildSession, interleaveSeconds } from '@/lib/session'
import { sessionLabels } from '@/lib/labels'
import { keepAwake } from '@/lib/wakelock'
import MetronomePanel from '@/components/MetronomePanel.vue'
import ProgressionBox from '@/components/ProgressionBox.vue'
import { loc } from '@/lib/loc'
import { exerciseName } from '@/lib/exercises'

const { t } = useI18n()
const router = useRouter()
const data = useData()
const session = useSession()
const metro = useMetro()

const d = computed(() => session.draft)
const pack = computed(() => data.pack!)
const blocks = computed(() => {
  if (!d.value) return []
  const week = d.value.week
  return buildSession(pack.value, week, d.value.day, pack.value.weeks[week - 1], data.lang, sessionLabels(t), d.value.short).filter((b) => !b.logForm)
})
const block = computed(() => blocks.value[d.value?.index ?? 0])
const ended = computed(() => !!d.value && !d.value.running && d.value.remaining <= 0 && !d.value.finishing)
const isLast = computed(() => !!d.value && d.value.index === blocks.value.length - 1)

const cue = ref(false)
const rest = ref(0)
let restTimer: ReturnType<typeof setInterval> | undefined
const saved = ref(false)
const saveError = ref('')
const voice = ref<number | null>(null)
const notes = ref('')
const minutes = computed(() => Math.round(session.totalElapsed / 60))

function fmt(s: number) {
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
}

onMounted(() => {
  if (!session.draft) {
    void router.replace('/')
    return
  }
  if (session.draft && blocks.value.length !== session.draft.planned.length) {
    // the content pack changed under a half-finished session; start over
    session.clear()
    void router.replace('/')
    return
  }
  metro.loadPrefs()
  keepAwake(true)
})
onBeforeUnmount(() => {
  keepAwake(false)
  if (restTimer) clearInterval(restTimer)
})

// block timer reached zero
watch(
  () => session.left,
  (left) => {
    const dd = session.draft
    if (dd?.running && left <= 0) {
      session.pause()
      metro.chime()
      navigator.vibrate?.([200, 100, 200])
    }
  },
)
// "switch exercise" cue every 3-5 minutes inside practice blocks
watch(
  () => session.spentInBlock,
  (spent) => {
    const dd = session.draft
    if (!dd || !dd.running || !block.value?.metronome) return
    if (spent >= dd.cueAt) {
      cue.value = true
      metro.chime()
      session.setCue(spent + interleaveSeconds(pack.value))
    }
  },
)

function toggle() {
  if (!d.value) return
  if (d.value.running) session.pause()
  else {
    cue.value = false
    session.start()
  }
}
function advance(completed: boolean) {
  if (!block.value) return
  cue.value = false
  metro.stop()
  const more = session.next(block.value.id, completed, interleaveSeconds(pack.value))
  if (more) session.start()
}
function finishEarly() {
  if (confirm(t('session.confirmEnd'))) {
    metro.stop()
    session.finishNow()
  }
}
function discard() {
  if (confirm(t('session.confirmDiscard'))) {
    metro.stop()
    session.clear()
    void router.replace('/')
  }
}
function microRest() {
  const [lo, hi] = pack.value.practiceRules.microRestSeconds
  rest.value = Math.round((lo + hi) / 2)
  if (restTimer) clearInterval(restTimer)
  restTimer = setInterval(() => {
    rest.value--
    if (rest.value <= 0) {
      if (restTimer) clearInterval(restTimer)
      metro.chime()
    }
  }, 1000)
}

async function save() {
  const dd = session.draft
  if (!dd) return
  saveError.value = ''
  const bpms = Object.keys(dd.bpms).length ? dd.bpms : undefined
  try {
    await data.saveLog({
      id: newId(),
      date: dd.date,
      startedAt: dd.startedAt,
      durationSec: Math.max(1, Math.round(session.totalElapsed)),
      week: dd.week,
      day: dd.day,
      blocksDone: dd.done,
      voiceScore: voice.value,
      notes: notes.value.trim(),
      bpms,
    })
    for (const [k, v] of Object.entries(dd.bpms)) {
      if (v > (data.app?.exerciseBpms[k]?.bpm ?? 0)) await data.saveBpm(k, v).catch(() => {})
    }
    session.clear()
    saved.value = true
  } catch (e) {
    saveError.value = e instanceof Error ? e.message : String(e)
  }
}
</script>

<template>
  <div class="page">
    <!-- saved -->
    <section v-if="saved" class="card center stack" style="margin-top: var(--s-6)">
      <div>
        <h1>🎸 {{ t('session.savedTitle') }}</h1>
        <p class="muted" style="margin-inline: auto">{{ t('session.savedBody', data.streakDays) }}</p>
      </div>
      <RouterLink class="btn primary big" to="/">{{ t('session.backToday') }}</RouterLink>
    </section>

    <!-- closing log -->
    <section v-else-if="d?.finishing" class="stack">
      <header class="page-head"><h1>{{ t('session.logTitle') }}</h1></header>
      <div class="card">
        <dl class="facts num">
          <div><dt>{{ t('session.time') }}</dt><dd>{{ t('session.minutes', { n: minutes }) }}</dd></div>
          <div><dt>{{ t('session.blocksDone') }}</dt><dd>{{ d.done.length }} / {{ blocks.length }}</dd></div>
        </dl>
        <div v-if="Object.keys(d.bpms).length" style="margin-top: var(--s-3)">
          <div class="muted small">{{ t('session.bpmReached') }}</div>
          <ul class="tight"><li v-for="(v, k) in d.bpms" :key="k">{{ exerciseName(pack, data.lang, String(k)) }}: <strong>{{ v }}</strong> BPM</li></ul>
        </div>
      </div>
      <label class="card field">
        <span>{{ t('session.voice') }}: <strong>{{ voice ?? '–' }}</strong> / 10</span>
        <input type="range" min="0" max="10" :value="voice ?? 5" @input="voice = +($event.target as HTMLInputElement).value" />
        <span class="hint">{{ t('session.voiceHint') }}</span>
      </label>
      <label class="card field">
        <span>{{ t('session.notes') }}</span>
        <textarea v-model="notes" maxlength="4000" :placeholder="t('session.notesPh')" />
      </label>
      <p v-if="saveError" class="err" role="alert">{{ saveError }}</p>
      <div class="row">
        <button class="btn primary big grow" @click="save">{{ t('session.save') }}</button>
        <button class="btn big bad" @click="discard">{{ t('session.discard') }}</button>
      </div>
    </section>

    <!-- runner -->
    <section v-else-if="d && block" class="stack">
      <div class="stack tight-stack">
        <div class="row between">
          <span class="pill">{{ t('session.blockOf', { i: d.index + 1, n: blocks.length }) }}</span>
          <span class="muted small num">{{ t('session.total', { n: Math.round(session.totalElapsed / 60) }) }}</span>
        </div>
        <div class="bar"><i :style="{ width: ((d.index + (1 - session.left / Math.max(1, d.planned[d.index]))) / blocks.length) * 100 + '%' }" /></div>
      </div>

      <div class="card center stack runner" :class="{ accent: d.running }">
        <div>
          <h1 class="flush">{{ block.title }}</h1>
          <p class="muted small desc">{{ block.desc }}</p>
        </div>
        <div class="big-time timer" :class="{ done: ended }" role="timer">{{ fmt(session.left) }}</div>

        <div v-if="cue" class="banner info row centered" role="alert">
          {{ t('session.cue') }}
          <button class="btn small" @click="cue = false">OK</button>
        </div>
        <div v-if="rest > 0" class="banner info num">{{ t('session.rest', { n: rest }) }}</div>

        <div v-if="ended" class="stack">
          <p class="ok"><strong>{{ t('session.blockDone') }}</strong></p>
          <div class="row centered">
            <button class="btn primary big" @click="advance(true)">{{ isLast ? t('session.toLog') : t('session.next') }}</button>
            <button class="btn big" @click="session.addTime(120); session.start()">+2 min</button>
          </div>
        </div>
        <div v-else class="row centered">
          <button class="btn primary big main-action" @click="toggle">{{ d.running ? t('session.pause') : d.elapsed[d.index] || session.spentInBlock ? t('session.resume') : t('session.start') }}</button>
          <button class="btn big" @click="session.addTime(60)">+1 min</button>
          <button v-if="block.metronome" class="btn big" :disabled="!d.running" @click="microRest">{{ t('session.microRest') }}</button>
        </div>
        <div v-if="!ended" class="row centered">
          <button class="btn small ghost" @click="advance(true)">{{ t('session.completeBlock') }}</button>
          <button class="btn small ghost" @click="advance(false)">{{ t('session.skip') }}</button>
        </div>
      </div>

      <div v-if="block.sections.length" class="group">
        <details v-for="(s, i) in block.sections" :key="i" :open="i === 0 || block.sections.length <= 2">
          <summary>{{ s.heading }}</summary>
          <ul class="tight"><li v-for="(it, j) in s.items" :key="j">{{ it }}</li></ul>
        </details>
      </div>

      <template v-if="block.metronome">
        <MetronomePanel compact />
        <div class="group">
          <details>
            <summary>{{ t('prog.title') }}</summary>
            <ProgressionBox bare />
          </details>
          <details>
            <summary>{{ t('metro.rules') }}</summary>
            <ul class="tight"><li v-for="(r, i) in pack.metronome.rules" :key="i">{{ loc(r, data.lang) }}</li></ul>
          </details>
        </div>
      </template>

      <div class="row between">
        <button class="btn small ghost" @click="finishEarly">{{ t('session.endNow') }}</button>
        <button class="btn small bad" @click="discard">{{ t('session.discard') }}</button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.runner { padding-top: var(--s-5); padding-bottom: var(--s-5); }
.desc { margin: var(--s-1) auto 0; }
.timer { font-size: clamp(4.5rem, 22vw, 7rem); }
.main-action { min-width: 9rem; }
</style>
