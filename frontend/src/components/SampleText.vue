<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  text: string
  firstName: string
  lastName: string
}>()

// Show the sample name in place of each placeholder, highlighted as a variable.
const parts = computed(() =>
  props.text
    .split(/(\{\{(?:first|last)_name\}\})/)
    .filter(Boolean)
    .map((part) =>
      part === '{{first_name}}'
        ? { text: props.firstName, variable: true }
        : part === '{{last_name}}'
          ? { text: props.lastName, variable: true }
          : { text: part, variable: false },
    ),
)
</script>

<template>
  <template v-for="(part, i) in parts" :key="i"
    ><span v-if="part.variable" class="preview-variable">{{ part.text }}</span
    ><template v-else>{{ part.text }}</template></template
  >
</template>
