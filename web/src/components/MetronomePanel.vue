<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMetro } from '@/stores/metro'

defineProps<{ compact?: boolean }>()
const { t } = useI18n()
const m = useMetro()
const dots = computed(() => Array.from({ length: m.beats }, (_, i) => i))
const modes = ['all', 'one', 'twoFour'] as const
</script>

<template>
  <section class="card stack" :aria-label="t('metro.title')">
    <div class="row between">
      <div class="row" style="gap: 0.4rem">
        <button class="btn small" :aria-label="t('metro.minus5')" @click="m.setBpm(m.bpm - 5)">−5</button>
        <button class="btn small" :aria-label="t('metro.minus1')" @click="m.setBpm(m.bpm - 1)">−1</button>
      </div>
      <div class="center">
        <div class="big-time" style="font-size: 3.4rem" aria-live="off">{{ m.bpm }}</div>
        <div class="muted small">BPM</div>
      </div>
      <div class="row" style="gap: 0.4rem">
        <button class="btn small" :aria-label="t('metro.plus1')" @click="m.setBpm(m.bpm + 1)">+1</button>
        <button class="btn small" :aria-label="t('metro.plus5')" @click="m.setBpm(m.bpm + 5)">+5</button>
      </div>
    </div>
    <input type="range" min="30" max="300" :value="m.bpm" :aria-label="t('metro.slider')" @input="m.setBpm(+($event.target as HTMLInputElement).value)" />

    <div class="beats" aria-hidden="true">
      <i v-for="b in dots" :key="b" :class="{ on: m.running && m.beat === b, first: b === 0 }" />
    </div>

    <div class="row">
      <button class="btn big primary grow" @click="m.toggle()">{{ m.running ? t('metro.stop') : t('metro.start') }}</button>
      <button class="btn big" @click="m.tapTempo()">{{ t('metro.tap') }}</button>
    </div>

    <div class="row between">
      <span class="muted small">{{ t('metro.click') }}</span>
      <div class="seg" role="group" :aria-label="t('metro.click')">
        <button v-for="mode in modes" :key="mode" :class="{ on: m.mode === mode }" @click="m.setMode(mode)">{{ t('metro.mode.' + mode) }}</button>
      </div>
    </div>
    <p v-if="m.mode !== 'all'" class="muted small" style="margin: 0">{{ t('metro.modeHint') }}</p>

    <details v-if="compact" style="padding: 0 0.6rem">
      <summary>{{ t('metro.more') }}</summary>
      <div class="stack">
        <label class="field"><span>{{ t('metro.volume') }}: {{ m.volume }}</span><input type="range" min="0" max="100" :value="m.volume" @input="m.setVolume(+($event.target as HTMLInputElement).value)" /></label>
        <label class="field"><span>{{ t('metro.beats') }}</span><input type="number" min="1" max="16" :value="m.beats" @change="m.setBeats(+($event.target as HTMLInputElement).value)" /></label>
        <div class="row between">
          <span class="muted small">{{ t('metro.subdivision') }}</span>
          <div class="seg">
            <button v-for="s in ([1, 2, 3, 4] as const)" :key="s" :class="{ on: m.subdivision === s }" @click="m.setSubdivision(s)">{{ t('metro.sub.' + s) }}</button>
          </div>
        </div>
      </div>
    </details>
    <template v-else>
      <label class="field"><span>{{ t('metro.volume') }}: {{ m.volume }}</span><input type="range" min="0" max="100" :value="m.volume" @input="m.setVolume(+($event.target as HTMLInputElement).value)" /></label>
      <div class="row between">
        <label class="field" style="width: 7rem"><span>{{ t('metro.beats') }}</span><input type="number" min="1" max="16" :value="m.beats" @change="m.setBeats(+($event.target as HTMLInputElement).value)" /></label>
        <div>
          <span class="muted small" style="display: block; margin-bottom: 0.2rem">{{ t('metro.subdivision') }}</span>
          <div class="seg">
            <button v-for="s in ([1, 2, 3, 4] as const)" :key="s" :class="{ on: m.subdivision === s }" @click="m.setSubdivision(s)">{{ t('metro.sub.' + s) }}</button>
          </div>
        </div>
      </div>
    </template>
  </section>
</template>
