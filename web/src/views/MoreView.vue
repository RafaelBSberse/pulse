<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/Icon.vue'
const { t } = useI18n()
</script>
<template>
  <div class="page">
    <header class="page-head"><h1>{{ t('nav.more') }}</h1></header>
    <div class="group">
      <RouterLink v-for="l in (['review', 'history', 'library', 'settings'] as const)" :key="l" :to="'/' + l" class="list-link">
        <span class="row"><Icon :name="l" class="glyph" />{{ t('nav.' + l) }}</span>
        <span class="muted" aria-hidden="true">›</span>
      </RouterLink>
    </div>
  </div>
</template>

<style scoped>
.glyph { width: 20px; height: 20px; color: var(--muted); margin-right: var(--s-2); }
</style>
