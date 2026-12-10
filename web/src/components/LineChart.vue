<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ points: { x: string; y: number }[]; max: number; lines?: { y: number; label: string }[]; label: string }>()
const W = 320
const H = 140
const PAD = 22
const minLine = computed(() => Math.min(...(props.lines ?? []).map((l) => l.y)))
const xs = computed(() => props.points.map((_, i) => (props.points.length === 1 ? W / 2 : PAD + (i * (W - PAD * 2)) / (props.points.length - 1))))
const yOf = (v: number) => H - PAD - (v / props.max) * (H - PAD * 2)
const path = computed(() => props.points.map((p, i) => `${i ? 'L' : 'M'}${xs.value[i].toFixed(1)},${yOf(p.y).toFixed(1)}`).join(' '))
</script>

<template>
  <svg :viewBox="`0 0 ${W + 40} ${H}`" role="img" :aria-label="label" style="width: 100%; max-width: 520px; height: auto; display: block; margin: 0 auto">
    <line :x1="PAD" :x2="W - PAD" :y1="yOf(0)" :y2="yOf(0)" stroke="var(--line)" />
    <g v-for="l in lines" :key="l.label">
      <line :x1="PAD" :x2="W - PAD" :y1="yOf(l.y)" :y2="yOf(l.y)" stroke="var(--muted)" stroke-dasharray="3 4" opacity="0.6" />
      <text :x="W + 38" :y="yOf(l.y) + (l.y === minLine ? 10 : -3)" text-anchor="end" font-size="10" fill="var(--muted)">{{ l.label }} ({{ l.y }})</text>
    </g>
    <path v-if="points.length > 1" :d="path" fill="none" stroke="var(--accent)" stroke-width="2" stroke-linejoin="round" />
    <g v-for="(p, i) in points" :key="i">
      <circle :cx="xs[i]" :cy="yOf(p.y)" r="3.5" fill="var(--accent)" />
      <text :x="xs[i]" :y="yOf(p.y) - 7" text-anchor="middle" font-size="10" fill="var(--fg)">{{ p.y }}</text>
      <text :x="xs[i]" :y="H - 6" text-anchor="middle" font-size="10" fill="var(--muted)">{{ p.x }}</text>
    </g>
  </svg>
</template>
