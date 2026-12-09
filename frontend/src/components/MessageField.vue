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
  error?: string
}>()
const emit = defineEmits<{ edit: [text: string] }>()
const field = ref<HTMLTextAreaElement>()

async function insert(token: string) {
  if (props.locked || !field.value) return
  const { selectionStart: start, selectionEnd: end, value } = field.value
  const before = value.slice(0, start)
  const after = value.slice(end)
  const separator = /[\p{White_Space},.!?:;()]/u
  const prefix = before && !separator.test(before.slice(-1)) ? ' ' : ''
  const suffix = after && !separator.test(after[0] ?? '') ? ' ' : ''
  emit('edit', before + prefix + token + suffix + after)
  await nextTick()
  field.value?.focus()
  const caret = start + prefix.length + token.length
  field.value?.setSelectionRange(caret, caret)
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
      :aria-invalid="error ? 'true' : undefined"
      :aria-describedby="
        [limit && `${id}-count`, error && `${id}-error`]
          .filter(Boolean)
          .join(' ') || undefined
      "
      @input="emit('edit', ($event.currentTarget as HTMLTextAreaElement).value)"
    />
    <p v-if="error" :id="`${id}-error`" role="alert">{{ error }}</p>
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
