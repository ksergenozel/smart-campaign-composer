<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listBriefExamples, type BriefExample } from '../api/audience'

defineProps<{ selected: string; disabled: boolean }>()
const emit = defineEmits<{ choose: [example: BriefExample] }>()
const examples = ref<BriefExample[]>([])

// The catalog is optional: without it the marketer simply writes a brief.
onMounted(async () => {
  examples.value = await listBriefExamples().catch(() => [])
})
</script>

<template>
  <section
    v-if="examples.length"
    class="brief-examples"
    aria-labelledby="brief-examples-heading"
  >
    <h3 id="brief-examples-heading">Örnek Brief’ler</h3>
    <p class="muted hint">
      Bir örnek seç ve akışa hemen devam et ya da aşağıya kendi isteğini yaz.
    </p>
    <ul class="example-list">
      <li v-for="example in examples" :key="example.id">
        <button
          type="button"
          class="example-card"
          :aria-pressed="selected === example.brief"
          :disabled="disabled"
          @click="emit('choose', example)"
        >
          <span class="example-title">{{ example.title }}</span>
          <span class="example-summary">{{ example.summary }}</span>
        </button>
      </li>
    </ul>
  </section>
</template>
