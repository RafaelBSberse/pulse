<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuth } from '@/stores/auth'
import { ApiError, NetworkError } from '@/lib/api'
import { setLocale } from '@/i18n'

const { t, locale } = useI18n()
const auth = useAuth()
const name = ref('')
const password = ref('')
const again = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  error.value = ''
  if (!auth.setup && password.value !== again.value) {
    error.value = t('auth.mismatch')
    return
  }
  busy.value = true
  try {
    if (auth.setup) await auth.login(password.value)
    else await auth.createAccount(name.value, password.value)
  } catch (e) {
    if (e instanceof NetworkError) error.value = t('auth.network')
    else if (e instanceof ApiError && e.status === 429) error.value = t('auth.rate')
    else if (e instanceof ApiError && e.status === 401) error.value = t('auth.wrong')
    else if (e instanceof ApiError && e.kind === 'weak_password') error.value = t('auth.weak')
    else error.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="main" style="max-width: 420px; padding-top: 12vh">
    <h1 style="color: var(--accent); letter-spacing: 0.04em">PULSO</h1>
    <p class="muted">{{ auth.setup ? t('auth.loginIntro') : t('auth.setupIntro') }}</p>
    <form class="card stack" @submit.prevent="submit">
      <label v-if="!auth.setup" class="field">
        <span>{{ t('auth.name') }}</span>
        <input v-model="name" type="text" autocomplete="name" maxlength="60" />
      </label>
      <label class="field">
        <span>{{ t('auth.password') }}</span>
        <input v-model="password" type="password" :autocomplete="auth.setup ? 'current-password' : 'new-password'" required minlength="8" autofocus />
      </label>
      <label v-if="!auth.setup" class="field">
        <span>{{ t('auth.again') }}</span>
        <input v-model="again" type="password" autocomplete="new-password" required minlength="8" />
      </label>
      <p v-if="!auth.setup" class="muted small">{{ t('auth.hint') }}</p>
      <p v-if="error" class="err" role="alert">{{ error }}</p>
      <button class="btn primary block" :disabled="busy">{{ auth.setup ? t('auth.login') : t('auth.create') }}</button>
    </form>
    <p class="center small" style="margin-top: 1rem">
      <button class="btn ghost small" @click="setLocale(locale === 'en' ? 'pt-BR' : 'en')">{{ locale === 'en' ? 'Português' : 'English' }}</button>
    </p>
  </main>
</template>
