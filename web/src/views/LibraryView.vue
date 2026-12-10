<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useData } from '@/stores/data'
import { loc } from '@/lib/loc'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const data = useData()
const pack = computed(() => data.pack!)
const lang = computed(() => data.lang)
const tabs = ['pillars', 'exercises', 'fundamentals', 'ladder', 'dissociation', 'care', 'lost'] as const
const tab = computed(() => (tabs as readonly string[]).includes(String(route.params.tab)) ? String(route.params.tab) : 'pillars')
const pillarName = (id: string) => loc(pack.value.pillars.find((p) => p.id === id)?.name, lang.value)
</script>

<template>
  <h1>{{ t('nav.library') }}</h1>
  <label class="field" style="margin-bottom: 1rem">
    <span class="muted small">{{ t('library.section') }}</span>
    <select :value="tab" @change="router.replace('/library/' + ($event.target as HTMLSelectElement).value)">
      <option v-for="x in tabs" :key="x" :value="x">{{ t('library.tabs.' + x) }}</option>
    </select>
  </label>

  <div v-if="tab === 'pillars'">
    <details v-for="p in pack.pillars" :key="p.id">
      <summary>{{ loc(p.name, lang) }}</summary>
      <p><strong>{{ t('library.trains') }}:</strong> {{ loc(p.trains, lang) }}</p>
      <p>{{ loc(p.why, lang) }}</p>
    </details>
  </div>

  <div v-else-if="tab === 'exercises'">
    <template v-for="(items, pillar) in pack.catalog" :key="pillar">
      <h2 style="margin-top: 1.2rem">{{ pillarName(String(pillar)) }}</h2>
      <details v-for="(it, i) in items" :key="i">
        <summary>{{ loc(it.name, lang) }}</summary>
        <p>{{ loc(it.what, lang) }}</p>
        <p><strong>{{ t('library.howToTrain') }}:</strong> {{ loc(it.train, lang) }}</p>
      </details>
    </template>
  </div>

  <div v-else-if="tab === 'fundamentals'">
    <details v-for="f in pack.fundamentals" :key="f.id">
      <summary>{{ f.n }}. {{ loc(f.title, lang) }}</summary>
      <div v-for="(s, i) in f.sections" :key="i">
        <h3>{{ loc(s.label, lang) }}</h3>
        <p style="white-space: pre-wrap">{{ loc(s.text, lang) }}</p>
      </div>
    </details>
  </div>

  <div v-else-if="tab === 'ladder'" class="stack">
    <p class="muted">{{ loc(pack.ladder.rule, lang) }}</p>
    <section v-for="l in pack.ladder.levels" :key="l.level" class="card">
      <h3>{{ t('library.level', { n: l.level }) }}</h3>
      <p class="small" style="margin: 0"><strong>{{ t('library.guitar') }}:</strong> {{ loc(l.guitar, lang) }}</p>
      <p class="small" style="margin: 0"><strong>{{ t('library.voice') }}:</strong> {{ loc(l.voice, lang) }}</p>
      <p class="small" style="margin: 0"><strong>{{ t('library.tempo') }}:</strong> {{ loc(l.tempo, lang) }} · <strong>{{ t('library.volume') }}:</strong> {{ loc(l.volume, lang) }}</p>
    </section>
  </div>

  <div v-else-if="tab === 'dissociation'" class="stack">
    <p>{{ loc(pack.dissociation.intro, lang) }}</p>
    <section v-for="e in pack.dissociation.exercises" :key="e.n" class="card">
      <h3>{{ e.n }}. {{ loc(e.title, lang) }}</h3>
      <p style="margin: 0">{{ loc(e.desc, lang) }}</p>
    </section>
    <p v-if="pack.dissociation.tail" class="muted">{{ loc(pack.dissociation.tail, lang) }}</p>
  </div>

  <div v-else-if="tab === 'care'" class="stack">
    <section class="card"><h2>{{ t('library.careRules') }}</h2><ul class="tight"><li v-for="(r, i) in pack.care.rules" :key="i">{{ loc(r, lang) }}</li></ul></section>
    <section class="card"><h2>{{ t('library.careAlerts') }}</h2><ul class="tight"><li v-for="(r, i) in pack.care.alerts" :key="i">{{ loc(r, lang) }}</li></ul></section>
  </div>

  <div v-else-if="tab === 'lost'" class="stack">
    <section v-for="(x, i) in pack.lost" :key="i" class="card">
      <h3>{{ loc(x.symptom, lang) }}</h3>
      <p class="small" style="margin: 0"><strong>{{ t('library.cause') }}:</strong> {{ loc(x.cause, lang) }}</p>
      <p class="small" style="margin: 0"><strong>{{ t('library.train') }}:</strong> {{ loc(x.train, lang) }}</p>
    </section>
  </div>
</template>
