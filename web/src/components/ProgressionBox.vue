<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useData } from '@/stores/data'
import { useMetro } from '@/stores/metro'
import { useSession } from '@/stores/session'
import { exercisesOf } from '@/lib/exercises'

defineProps<{ bare?: boolean }>()
const { t } = useI18n()
const data = useData()
const metro = useMetro()
const session = useSession()

const exercises = computed(() => exercisesOf(data.pack, data.lang))

const key = ref(metro.exercise || exercises.value[0]?.key || '')
const target = ref(100)
const rules = computed(() => data.pack!.metronome)
const saved = computed(() => data.app?.exerciseBpms[key.value]?.bpm ?? 0)

watch(
  [key, saved],
  () => {
    if (!metro.progress) target.value = saved.value ? saved.value + 10 : 100
  },
  { immediate: true },
)

function start() {
  metro.startExercise(key.value, target.value, rules.value)
}
async function finish() {
  const { key: k, best } = metro.endExercise()
  if (k && best > 0) {
    session.noteBpm(k, best)
    if (best > (data.app?.exerciseBpms[k]?.bpm ?? 0)) await data.saveBpm(k, best).catch(() => {})
  }
}
const p = computed(() => metro.progress)
const outcomeText = computed(() => (metro.lastOutcome ? t('prog.outcome.' + metro.lastOutcome) : ''))
</script>

<template>
  <section class="stack" :class="{ card: !bare }">
    <h2 v-if="!bare">{{ t('prog.title') }}</h2>
    <p class="muted small">{{ t('prog.rule', { start: rules.startPercent, step: rules.stepBpm, n: rules.cleanToAdvance, e: rules.errorsToDrop, drop: rules.dropBpm }) }}</p>

    <template v-if="!p">
      <label class="field">
        <span>{{ t('prog.exercise') }}</span>
        <select v-model="key">
          <option v-for="e in exercises" :key="e.key" :value="e.key">{{ e.name }}</option>
        </select>
      </label>
      <label class="field">
        <span>{{ t('prog.target') }}<span v-if="saved"> · {{ t('prog.best', { n: saved }) }}</span></span>
        <input v-model.number="target" type="number" min="30" max="300" />
      </label>
      <button class="btn primary block" @click="start">{{ t('prog.begin') }}</button>
    </template>

    <template v-else>
      <div class="row between">
        <div>
          <div class="muted small">{{ exercises.find((e) => e.key === metro.exercise)?.name }}</div>
          <strong>{{ t('prog.now', { bpm: p.bpm, target: p.target }) }}</strong>
        </div>
        <span class="pill good" v-if="p.best">{{ t('prog.best', { n: p.best }) }}</span>
      </div>
      <div class="bar" role="progressbar" :aria-valuenow="p.bpm" :aria-valuemax="p.target"><i :style="{ width: Math.min(100, (p.bpm / p.target) * 100) + '%' }" /></div>
      <div class="row between small muted num">
        <span>{{ t('prog.clean', { n: p.clean, of: rules.cleanToAdvance }) }}</span>
        <span>{{ t('prog.errors', { n: p.errors, of: rules.errorsToDrop }) }}</span>
        <span>{{ t('prog.reps', { n: p.reps }) }}</span>
      </div>
      <div class="row">
        <button class="btn big good grow" @click="metro.registerRep(true, rules)">{{ t('prog.cleanBtn') }}</button>
        <button class="btn big bad grow" @click="metro.registerRep(false, rules)">{{ t('prog.errorBtn') }}</button>
      </div>
      <p v-if="outcomeText" class="banner info" role="status">{{ outcomeText }}</p>
      <button class="btn block" @click="finish">{{ t('prog.finish') }}</button>
    </template>
  </section>
</template>
