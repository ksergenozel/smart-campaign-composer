<script setup lang="ts">
import { nextTick, ref } from 'vue'

const props = defineProps<{
  id: string
  label: string
  language: string
  value: string
  locked: boolean
  rows: number
  limit?: number
  max?: number | null
  checked: boolean
}>()
const emit = defineEmits<{ edit: [text: string] }>()
const field = ref<HTMLTextAreaElement>()

async function insert(token: string) {
  if (props.locked || !field.value) return
  const { selectionStart: start, selectionEnd: end, value } = field.value
  emit('edit', value.slice(0, start) + token + value.slice(end))
  await nextTick()
  field.value?.focus()
  field.value?.setSelectionRange(start + token.length, start + token.length)
}
</script>

<template>
  <div class="message-field">
    <label :for="id">{{ label }}</label>
    <textarea
      :id="id"
      ref="field"
      :lang="language"
      :value="value"
      :readonly="locked"
      :rows="rows"
      :aria-describedby="limit ? `${id}-count` : undefined"
      @input="emit('edit', ($event.currentTarget as HTMLTextAreaElement).value)"
    />
    <div class="field-tools">
      <button
        type="button"
        class="secondary"
        :disabled="locked"
        :aria-label="`${label} alanına ad ekle`"
        @click="insert('{{first_name}}')"
      >
        + Ad
      </button>
      <button
        type="button"
        class="secondary"
        :disabled="locked"
        :aria-label="`${label} alanına soyad ekle`"
        @click="insert('{{last_name}}')"
      >
        + Soyad
      </button>
      <small v-if="limit" :id="`${id}-count`"
        >Şablon: {{ [...value].length }} karakter<span v-if="checked">
          ·
          {{
            max == null
              ? 'Bu kanal için uygun alıcı yok'
              : `Alıcıya göre en uzun: ${max}/${limit}`
          }}</span
        ></small
      >
    </div>
  </div>
</template>
