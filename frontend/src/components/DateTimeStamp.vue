<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ value: string }>()
const date = computed(() => new Date(props.value))
const day = computed(() =>
  date.value.toLocaleDateString('tr-TR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }),
)
const time = computed(() =>
  date.value.toLocaleTimeString('tr-TR', {
    hour: '2-digit',
    minute: '2-digit',
  }),
)
</script>

<template>
  <time class="date-time" :datetime="value">
    <span class="date-part">
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <rect x="2" y="3" width="12" height="11" rx="2" />
        <path d="M2 6.5h12M5.5 1.5v3M10.5 1.5v3" />
      </svg>
      {{ day }}
    </span>
    <span class="date-part">
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <circle cx="8" cy="8" r="6" />
        <path d="M8 4.5V8l2.5 1.5" />
      </svg>
      {{ time }}
    </span>
  </time>
</template>
