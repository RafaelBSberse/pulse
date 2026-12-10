<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { newId, useData } from '@/stores/data'
import { TapTempo } from '@/lib/tap'
import { formatDuration, parseDuration } from '@/lib/duration'
import { loc } from '@/lib/loc'

const { t } = useI18n()
const data = useData()
const pack = computed(() => data.pack!)
const lang = computed(() => data.lang)

// the list is the user's own; oldest first, so the order they typed them in is kept
const songs = computed(() =>
  Object.entries(data.app?.songs ?? {})
    .map(([id, s]) => ({ id, ...s }))
    .sort((a, b) => (a.createdAt ?? '').localeCompare(b.createdAt ?? '') || a.title.localeCompare(b.title)),
)
const totalSeconds = computed(() => songs.value.reduce((a, s) => a + (s.seconds ?? 0), 0))
const stageAvg = computed(() => (songs.value.length ? songs.value.reduce((a, s) => a + s.stage, 0) / songs.value.length : 0))

const editing = ref<string | null>(null) // song id, or 'new'
const form = reactive({ title: '', artist: '', duration: '', bpm: 0, stage: 0, notes: '' })
const error = ref('')
const saving = ref(false)
const tapper = new TapTempo()

function openNew() {
  Object.assign(form, { title: '', artist: '', duration: '', bpm: 0, stage: 0, notes: '' })
  error.value = ''
  tapper.reset()
  editing.value = 'new'
}
function openEdit(id: string) {
  if (editing.value === id) {
    editing.value = null
    return
  }
  const s = data.app!.songs[id]
  Object.assign(form, { title: s.title, artist: s.artist ?? '', duration: s.seconds ? formatDuration(s.seconds) : '', bpm: s.bpm, stage: s.stage, notes: s.notes ?? '' })
  error.value = ''
  tapper.reset()
  editing.value = id
}
function tap() {
  const b = tapper.tap(performance.now())
  if (b && b >= 20 && b <= 400) form.bpm = b
}
async function save() {
  error.value = ''
  const seconds = parseDuration(form.duration)
  if (!form.title.trim()) return void (error.value = t('songs.needTitle'))
  if (seconds === null) return void (error.value = t('songs.badDuration'))
  saving.value = true
  try {
    const id = editing.value === 'new' || !editing.value ? newId() : editing.value
    await data.saveSong(id, { title: form.title, artist: form.artist, seconds, bpm: form.bpm || 0, stage: form.stage, notes: form.notes })
    editing.value = null
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    saving.value = false
  }
}
async function remove(id: string) {
  if (confirm(t('songs.confirmDelete'))) {
    editing.value = null
    await data.deleteSong(id)
  }
}
</script>

<template>
  <div class="page">
    <header class="page-head">
      <div>
        <h1>{{ t('songs.title') }}</h1>
        <p v-if="songs.length" class="muted small num">{{ t('songs.summary', { n: songs.length, time: formatDuration(totalSeconds), stage: stageAvg.toFixed(1) }) }}</p>
      </div>
      <button class="btn primary" @click="openNew">+ {{ t('songs.add') }}</button>
    </header>

    <div class="stack">
      <form v-if="editing === 'new'" class="card accent stack" @submit.prevent="save">
        <h2>{{ t('songs.new') }}</h2>
        <label class="field"><span>{{ t('songs.name') }}</span><input v-model="form.title" type="text" maxlength="120" required autofocus /></label>
        <label class="field"><span>{{ t('songs.artist') }}</span><input v-model="form.artist" type="text" maxlength="120" /></label>
        <div class="tempo-row">
          <label class="field"><span>{{ t('songs.duration') }}</span><input v-model="form.duration" type="text" inputmode="numeric" placeholder="3:45" /></label>
          <label class="field"><span>{{ t('songs.bpm') }}</span><input v-model.number="form.bpm" type="number" min="0" max="400" /></label>
          <button type="button" class="btn" @click="tap">{{ t('metro.tap') }}</button>
        </div>
        <label class="field"><span>{{ t('songs.stageLabel') }}</span>
          <select v-model.number="form.stage"><option v-for="n in 6" :key="n" :value="n - 1">{{ n - 1 }} · {{ t('songs.stage.' + (n - 1)) }}</option></select>
        </label>
        <label class="field"><span>{{ t('songs.notes') }}</span><textarea v-model="form.notes" maxlength="4000" /></label>
        <p v-if="error" class="err" role="alert">{{ error }}</p>
        <div class="row"><button class="btn primary" :disabled="saving">{{ t('common.save') }}</button><button type="button" class="btn" @click="editing = null">{{ t('common.cancel') }}</button></div>
      </form>

      <section v-if="!songs.length && editing !== 'new'" class="empty">
        <p>{{ t('songs.empty') }}</p>
        <button class="btn primary" @click="openNew">{{ t('songs.addFirst') }}</button>
      </section>

      <div v-if="songs.length" class="group">
        <section v-for="(s, i) in songs" :key="s.id">
          <button type="button" class="row-btn" :aria-expanded="editing === s.id" @click="openEdit(s.id)">
            <span class="two-line">
              <span><strong>{{ i + 1 }}. {{ s.title }}</strong><em v-if="s.artist" class="muted artist"> · {{ s.artist }}</em></span>
              <span class="muted small num">{{ s.seconds ? formatDuration(s.seconds) : '–' }}<template v-if="s.bpm"> · {{ s.bpm }} BPM</template></span>
            </span>
            <span class="pill stage" :class="{ good: s.stage >= 4 }">{{ t('songs.stage.' + s.stage) }}</span>
          </button>
          <form v-if="editing === s.id" class="stack edit" @submit.prevent="save">
            <label class="field"><span>{{ t('songs.name') }}</span><input v-model="form.title" type="text" maxlength="120" required /></label>
            <label class="field"><span>{{ t('songs.artist') }}</span><input v-model="form.artist" type="text" maxlength="120" /></label>
            <div class="tempo-row">
              <label class="field"><span>{{ t('songs.duration') }}</span><input v-model="form.duration" type="text" inputmode="numeric" placeholder="3:45" /></label>
              <label class="field"><span>{{ t('songs.bpm') }}</span><input v-model.number="form.bpm" type="number" min="0" max="400" /></label>
              <button type="button" class="btn" @click="tap">{{ t('metro.tap') }}</button>
            </div>
            <label class="field"><span>{{ t('songs.stageLabel') }}</span>
              <select v-model.number="form.stage"><option v-for="n in 6" :key="n" :value="n - 1">{{ n - 1 }} · {{ t('songs.stage.' + (n - 1)) }}</option></select>
            </label>
            <label class="field"><span>{{ t('songs.notes') }}</span><textarea v-model="form.notes" maxlength="4000" /></label>
            <p v-if="error" class="err" role="alert">{{ error }}</p>
            <div class="row between">
              <button class="btn primary" :disabled="saving">{{ t('common.save') }}</button>
              <button type="button" class="btn bad" @click="remove(s.id)">{{ t('common.delete') }}</button>
            </div>
          </form>
        </section>
      </div>

      <div class="group">
        <details>
          <summary>{{ t('songs.method') }}</summary>
          <ol class="tight"><li v-for="(m, i) in pack.songMethod" :key="i">{{ loc(m, lang) }}</li></ol>
        </details>
        <details>
          <summary>{{ t('songs.hardSpots') }}</summary>
          <div>
            <div v-for="(h, i) in pack.hardSpots" :key="i" class="spot">
              <h2 class="spot-title">{{ loc(h.type, lang) }}</h2>
              <p class="small muted">{{ t('songs.notice') }}: {{ loc(h.notice, lang) }}</p>
              <p class="small">{{ loc(h.exercise, lang) }}</p>
            </div>
          </div>
        </details>
      </div>
    </div>
  </div>
</template>

<style scoped>
.artist { font-style: normal; }
.stage { flex: none; max-width: 40%; }
.edit { padding: var(--s-2) var(--s-4) var(--s-4); }
.tempo-row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto; gap: var(--s-3); align-items: end; }
.spot + .spot { margin-top: var(--s-4); }
.spot-title { font-size: var(--t-h3); }
.spot p { margin-bottom: var(--s-1); }
</style>
