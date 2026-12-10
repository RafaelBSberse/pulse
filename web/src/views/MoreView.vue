<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/Icon.vue'
const { t } = useI18n()
</script>
<template>
  <h1>{{ t('nav.more') }}</h1>
  <div class="stack">
    <RouterLink v-for="l in (['review', 'history', 'library', 'settings'] as const)" :key="l" :to="'/' + l" class="card row" style="text-decoration: none; color: inherit">
      <Icon :name="l" style="width: 26px; height: 26px; color: var(--accent)" />
      <strong>{{ t('nav.' + l) }}</strong>
    </RouterLink>
  </div>
</template>
