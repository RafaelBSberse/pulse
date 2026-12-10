<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useData } from '@/stores/data'
import { useMetro } from '@/stores/metro'
import MetronomePanel from '@/components/MetronomePanel.vue'
import ProgressionBox from '@/components/ProgressionBox.vue'
import { loc } from '@/lib/loc'

const { t } = useI18n()
const data = useData()
const metro = useMetro()
metro.loadPrefs()
</script>

<template>
  <div class="page" :class="{ wide: data.pack }">
    <header class="page-head"><h1>{{ t('metro.title') }}</h1></header>
    <div class="cols even">
      <MetronomePanel />
      <div v-if="data.pack" class="stack">
        <ProgressionBox />
        <details>
          <summary>{{ t('metro.rules') }}</summary>
          <ul class="tight"><li v-for="(r, i) in data.pack.metronome.rules" :key="i">{{ loc(r, data.lang) }}</li></ul>
        </details>
      </div>
    </div>
  </div>
</template>
