<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useData } from '@/stores/data'
import { useAuth } from '@/stores/auth'
import { api, ApiError } from '@/lib/api'
import { currentSubscription, disablePush, enablePush, pushSupported } from '@/lib/push'
import { mondayOnOrBefore } from '@/lib/plan'
import type { Settings } from '@/types'

const { t } = useI18n()
const data = useData()
const auth = useAuth()

const form = reactive<Settings>(JSON.parse(JSON.stringify(data.settings)))
const saved = ref('')
const error = ref('')
const zones: string[] = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] }).supportedValuesOf?.('timeZone') ?? []
const detected = Intl.DateTimeFormat().resolvedOptions().timeZone
const dayKeys = [1, 2, 3, 4, 5, 6, 7]
const dayLabel = (d: number) => new Date(Date.UTC(2026, 2, 1 + d)).toLocaleDateString(data.lang, { weekday: 'short', timeZone: 'UTC' })
const startIsMonday = computed(() => !form.planStart || mondayOnOrBefore(form.planStart) === form.planStart)

async function save() {
  error.value = ''
  saved.value = ''
  try {
    const clean: Settings = JSON.parse(JSON.stringify(form))
    clean.reminders.times = [...new Set(clean.reminders.times.filter(Boolean))]
    await data.saveSettings(clean)
    saved.value = t('settings.saved')
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
}
function addTime() {
  if (form.reminders.times.length < 8) form.reminders.times.push('20:00')
}
function toggleDay(d: number) {
  const i = form.reminders.days.indexOf(d)
  if (i >= 0) form.reminders.days.splice(i, 1)
  else form.reminders.days.push(d)
}

// ---- push on this device ----
const supported = pushSupported()
const perm = ref<NotificationPermission>(supported ? Notification.permission : 'denied')
const subscribed = ref(false)
const pushMsg = ref('')
onMounted(async () => {
  subscribed.value = !!(await currentSubscription())
})
async function turnOn() {
  pushMsg.value = ''
  try {
    perm.value = await enablePush()
    subscribed.value = perm.value === 'granted'
    if (!subscribed.value) pushMsg.value = t('settings.pushDenied')
  } catch (e) {
    pushMsg.value = e instanceof Error ? e.message : String(e)
  }
}
async function turnOff() {
  await disablePush()
  subscribed.value = false
}
async function sendTest() {
  pushMsg.value = ''
  try {
    const r = await api.pushTest()
    pushMsg.value = t('settings.testSent', { n: r.delivered })
  } catch (e) {
    pushMsg.value = e instanceof ApiError ? t('settings.testFailed', { msg: e.message }) : String(e)
  }
}

// ---- backup ----
const importMsg = ref('')
async function exportBackup() {
  const res = await fetch('/api/export', { credentials: 'same-origin' })
  const blob = await res.blob()
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `pulso-backup-${data.today}.json`
  a.click()
  URL.revokeObjectURL(a.href)
}
async function importBackup(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  importMsg.value = ''
  if (!confirm(t('settings.importConfirm'))) return
  try {
    const r = await api.importBackup(JSON.parse(await file.text()))
    await data.replaceAll()
    Object.assign(form, JSON.parse(JSON.stringify(data.settings)))
    importMsg.value = t('settings.imported', { logs: r.logs, reviews: r.reviews })
  } catch (err) {
    importMsg.value = err instanceof Error ? err.message : String(err)
  }
  ;(e.target as HTMLInputElement).value = ''
}

// ---- account ----
const pw = reactive({ current: '', next: '' })
const pwMsg = ref('')
async function changePassword() {
  pwMsg.value = ''
  try {
    await api.changePassword(pw.current, pw.next)
    pwMsg.value = t('settings.pwChanged')
    pw.current = pw.next = ''
  } catch (e) {
    pwMsg.value = e instanceof Error ? e.message : String(e)
  }
}
async function logout() {
  await auth.logout()
  data.clearLocal()
}
</script>

<template>
  <div class="page">
    <header class="page-head"><h1>{{ t('nav.settings') }}</h1></header>
    <form class="stack" @submit.prevent="save">
      <section class="card stack">
        <h2>{{ t('settings.general') }}</h2>
        <label class="field"><span>{{ t('settings.language') }}</span>
          <select v-model="form.language"><option value="pt-BR">Português (Brasil)</option><option value="en">English</option></select>
        </label>
        <div class="stack tight-stack">
          <label class="field"><span>{{ t('settings.planStart') }}</span>
            <input v-model="form.planStart" type="date" />
          </label>
          <p v-if="!startIsMonday" class="banner">{{ t('settings.notMonday') }}</p>
          <button type="button" class="btn small" @click="form.planStart = mondayOnOrBefore(data.today)">{{ t('settings.thisMonday') }}</button>
        </div>
        <div class="stack tight-stack">
          <label class="field"><span>{{ t('settings.timezone') }}</span>
            <input v-model="form.timezone" type="text" list="zones" />
            <datalist id="zones"><option v-for="z in zones" :key="z" :value="z" /></datalist>
          </label>
          <button v-if="form.timezone !== detected" type="button" class="btn small" @click="form.timezone = detected">{{ t('settings.useDetected', { tz: detected }) }}</button>
        </div>
      </section>

      <section class="card stack">
        <h2>{{ t('settings.reminders') }}</h2>
        <div>
          <label class="check"><input v-model="form.reminders.enabled" type="checkbox" /> {{ t('settings.remindersOn') }}</label>
          <p class="muted small">{{ t('settings.remindersHint') }}</p>
        </div>
        <div class="stack tight-stack">
          <div v-for="(_, i) in form.reminders.times" :key="i" class="row end">
            <label class="field time"><span>{{ t('settings.reminders') }} {{ i + 1 }}</span><input v-model="form.reminders.times[i]" type="time" required /></label>
            <button type="button" class="btn icon ghost" :aria-label="t('common.delete')" @click="form.reminders.times.splice(i, 1)">✕</button>
          </div>
          <button type="button" class="btn small" :disabled="form.reminders.times.length >= 8" @click="addTime">+ {{ t('settings.addTime') }}</button>
        </div>
        <div class="days" role="group" :aria-label="t('settings.days')">
          <button v-for="d in dayKeys" :key="d" type="button" class="btn small toggle day" :aria-pressed="form.reminders.days.includes(d)" @click="toggleDay(d)">{{ dayLabel(d) }}</button>
        </div>
        <div>
          <label class="field"><span>{{ t('settings.webhook') }}</span>
            <input v-model="form.reminders.webhookUrl" type="url" placeholder="https://ntfy.sh/my-topic" />
          </label>
          <p class="muted small hint">{{ t('settings.webhookHint') }}</p>
        </div>
      </section>

      <p v-if="error" class="err" role="alert">{{ error }}</p>
      <div class="row save-row">
        <button class="btn primary big grow">{{ t('common.save') }}</button>
        <span v-if="saved" class="ok" role="status">{{ saved }}</span>
      </div>
    </form>

    <div class="stack others">
      <section class="card stack">
        <h2>{{ t('settings.thisDevice') }}</h2>
        <p v-if="!supported" class="muted">{{ t('settings.pushUnsupported') }}</p>
        <template v-else>
          <p class="row">
            {{ t('settings.permission') }}: <span class="pill" :class="perm === 'granted' ? 'good' : perm === 'denied' ? 'bad' : 'warn'">{{ t('settings.perm.' + perm) }}</span>
            <span v-if="subscribed" class="pill good">{{ t('settings.subscribed') }}</span>
          </p>
          <div class="row">
            <button v-if="!subscribed" class="btn" @click="turnOn">{{ t('settings.enablePush') }}</button>
            <button v-else class="btn" @click="turnOff">{{ t('settings.disablePush') }}</button>
            <button class="btn" @click="sendTest">{{ t('settings.sendTest') }}</button>
          </div>
          <p v-if="pushMsg" class="banner info" role="status">{{ pushMsg }}</p>
          <p class="muted small">{{ t('settings.pushHint') }}</p>
        </template>
      </section>

      <section class="card stack">
        <h2>{{ t('settings.backup') }}</h2>
        <p class="muted small">{{ t('settings.backupHint') }}</p>
        <div class="row">
          <button class="btn" @click="exportBackup">{{ t('settings.export') }}</button>
          <label class="btn">{{ t('settings.import') }}<input type="file" accept="application/json,.json" class="sr-only" @change="importBackup" /></label>
        </div>
        <p v-if="importMsg" class="banner info" role="status">{{ importMsg }}</p>
      </section>

      <section class="card stack">
        <h2>{{ t('settings.account') }}</h2>
        <form class="stack" @submit.prevent="changePassword">
          <label class="field"><span>{{ t('settings.pwCurrent') }}</span><input v-model="pw.current" type="password" autocomplete="current-password" required /></label>
          <label class="field"><span>{{ t('settings.pwNew') }}</span><input v-model="pw.next" type="password" autocomplete="new-password" minlength="8" required /></label>
          <button class="btn">{{ t('settings.pwChange') }}</button>
          <p v-if="pwMsg" class="banner info" role="status">{{ pwMsg }}</p>
        </form>
        <div class="logout">
          <button class="btn bad" @click="logout">{{ t('settings.logout') }}</button>
        </div>
      </section>

      <p class="muted small center version">Pulso · {{ t('settings.pack') }} {{ data.pack?.id }} {{ data.pack?.version }}</p>
    </div>
  </div>
</template>

<style scoped>
.time { width: 9rem; }
.days { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: var(--s-1); max-width: 26rem; }
.day { min-width: 0; padding: 0; text-transform: capitalize; }
.hint { margin-top: var(--s-1); }
.save-row { padding: var(--s-2) 0 var(--s-4); }
.others { margin-top: var(--s-2); }
.logout { border-top: 1px solid var(--line); padding-top: var(--s-4); }
.version { margin-inline: auto; }
</style>
