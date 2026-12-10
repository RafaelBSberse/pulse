<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AuthView from './views/AuthView.vue'
import Icon from './components/Icon.vue'
import { useAuth } from './stores/auth'
import { useData } from './stores/data'
import { useMetro } from './stores/metro'
import { useSession } from './stores/session'
import { setUnauthorizedHandler } from './lib/api'
import { setLocale } from './i18n'

const { t } = useI18n()
const auth = useAuth()
const data = useData()
const metro = useMetro()
const session = useSession()
const route = useRoute()
let clock: ReturnType<typeof setInterval> | undefined

const showSessionBar = computed(() => session.active && route.name !== 'session')
const sessionClock = computed(() => {
  const s = session.left
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
})

async function boot() {
  if (!auth.authenticated) return
  data.loadFromCache()
  try {
    await data.load()
  } catch {
    /* auth expired or server error: the views show what they have */
  }
  metro.loadPrefs()
  // First run: the server defaults to UTC, so adopt this device's time zone once.
  const st = data.settings
  const tz = Intl.DateTimeFormat().resolvedOptions().timeZone
  if (st && st.timezone === 'UTC' && !st.planStart && tz && tz !== 'UTC') {
    await data.saveSettings({ ...st, timezone: tz }).catch(() => {})
  }
}

onMounted(async () => {
  setUnauthorizedHandler(() => auth.expire())
  await auth.init()
  await boot()
  clock = setInterval(() => {
    data.tickClock()
    if (session.active) session.heartbeat()
  }, 1000)
  window.addEventListener('online', onOnline)
})
onBeforeUnmount(() => {
  if (clock) clearInterval(clock)
  window.removeEventListener('online', onOnline)
})
function onOnline() {
  void data.load().catch(() => {})
}

watch(() => auth.authenticated, (v) => v && boot())
watch(() => data.lang, (l) => setLocale(l), { immediate: true })
</script>

<template>
  <div v-if="!auth.ready" class="main center muted" style="padding-top: 30vh">…</div>
  <AuthView v-else-if="!auth.setup || !auth.authenticated" />
  <div v-else class="shell" :class="{ 'has-session': showSessionBar }">
    <nav class="nav" :aria-label="t('nav.label')">
      <span class="brand">PULSO</span>
      <RouterLink to="/" exact-active-class="router-link-active"><Icon name="today" />{{ t('nav.today') }}</RouterLink>
      <RouterLink to="/metronome"><Icon name="metronome" />{{ t('nav.metronome') }}</RouterLink>
      <RouterLink to="/plan"><Icon name="plan" />{{ t('nav.plan') }}</RouterLink>
      <RouterLink to="/songs"><Icon name="songs" />{{ t('nav.songs') }}</RouterLink>
      <RouterLink class="wide" to="/review"><Icon name="review" />{{ t('nav.review') }}</RouterLink>
      <RouterLink class="wide" to="/history"><Icon name="history" />{{ t('nav.history') }}</RouterLink>
      <RouterLink class="wide" to="/library"><Icon name="library" />{{ t('nav.library') }}</RouterLink>
      <RouterLink class="wide" to="/settings"><Icon name="settings" />{{ t('nav.settings') }}</RouterLink>
      <RouterLink class="narrow" to="/more"><Icon name="more" />{{ t('nav.more') }}</RouterLink>
    </nav>
    <main class="main">
      <div v-if="data.offline" class="banner" style="margin-bottom: 1rem">
        {{ t('app.offline') }}<span v-if="data.pending"> {{ t('app.pending', { n: data.pending }) }}</span>
      </div>
      <div v-if="!data.loaded" class="center muted" style="padding-top: 20vh">…</div>
      <RouterView v-else />
    </main>
    <RouterLink v-if="showSessionBar" to="/session" class="session-bar">
      <span>{{ t('app.sessionRunning') }}</span>
      <span style="font-variant-numeric: tabular-nums">{{ sessionClock }}</span>
    </RouterLink>
  </div>
</template>
