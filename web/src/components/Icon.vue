<script setup lang="ts">
defineProps<{ name: 'today' | 'metronome' | 'plan' | 'songs' | 'more' | 'review' | 'history' | 'library' | 'settings' }>()
const paths: Record<string, string> = {
  today: 'M12 3l2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 17l-5.4 2.9 1-6.1L3.2 9.5l6.1-.9z',
  metronome: 'M9 3h6l3.5 17h-13zM12 17l4-10M10 20h4',
  plan: 'M4 5h16v14H4zM4 10h16M9 5v14',
  songs: 'M9 18V5l11-2v13M9 18a3 3 0 11-6 0 3 3 0 016 0zm11-2a3 3 0 11-6 0 3 3 0 016 0z',
  more: 'M5 12h.01M12 12h.01M19 12h.01',
  review: 'M5 4h14v16H5zM9 9l2 2 4-4M9 15h6',
  history: 'M4 12a8 8 0 108-8M4 4v5h5M12 8v4l3 2',
  library: 'M5 4h5v16H5zM12 4h3l4 16h-3z',
  settings: 'M12 15a3 3 0 100-6 3 3 0 000 6zM19 12l2-1-2-4-2 .7-1.5-1L15 4h-4l-.5 2.7-1.5 1L7 7 5 11l2 1v1l-2 1 2 4 2-.7 1.5 1L11 20h4l.5-2.7 1.5-1 2 .7 2-4-2-1z',
}
</script>
<template>
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <path :d="paths[name]" />
  </svg>
</template>
