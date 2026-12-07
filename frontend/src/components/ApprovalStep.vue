<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { RenderedLengths } from '../api/approvals'
import { describeSegment, type AudiencePreview } from '../api/audience'
import type { Draft } from '../api/drafts'

defineProps<{
  audience: AudiencePreview
  draft: Draft
  pending: boolean
  approved: boolean
  lengths?: RenderedLengths
  startingDelivery: boolean
  dispatched: boolean
  error: string
}>()
const emit = defineEmits<{
  edit: [field: keyof Draft, value: string]
  approve: []
  send: []
  back: []
}>()
const heading = ref<HTMLHeadingElement>()

onMounted(() => heading.value?.focus())

function edit(field: keyof Draft, event: Event) {
  emit('edit', field, (event.currentTarget as HTMLTextAreaElement).value)
}
</script>

<template>
  <section aria-labelledby="approval-heading">
    <p>Adım 4 / 5</p>
    <h2 id="approval-heading" ref="heading" tabindex="-1">Önizleme ve onay</h2>
    <dl>
      <dt>Segment</dt>
      <dd>
        {{ describeSegment(audience.segment) }}
      </dd>
      <dt>Eşleşen kişi sayısı</dt>
      <dd>{{ audience.match_count }}</dd>
    </dl>
    <p>
      Desteklenen yer tutucular: <code v-text="'{{first_name}}'"></code> ve
      <code v-text="'{{last_name}}'"></code>.
    </p>
    <form @submit.prevent="emit('approve')">
      <label for="approval-sms">SMS</label>
      <textarea
        id="approval-sms"
        :value="draft.sms"
        :readonly="pending || startingDelivery"
        rows="3"
        aria-describedby="sms-count"
        @input="edit('sms', $event)"
      />
      <p id="sms-count">Şablon: {{ [...draft.sms].length }} karakter</p>
      <label for="approval-subject">E-posta konusu</label>
      <textarea
        id="approval-subject"
        :value="draft.email_subject"
        :readonly="pending || startingDelivery"
        rows="2"
        aria-describedby="subject-count"
        @input="edit('email_subject', $event)"
      />
      <p id="subject-count">
        Şablon: {{ [...draft.email_subject].length }} karakter
      </p>
      <label for="approval-body">E-posta gövdesi</label>
      <textarea
        id="approval-body"
        :value="draft.email_body"
        :readonly="pending || startingDelivery"
        rows="5"
        @input="edit('email_body', $event)"
      />
      <p v-if="error" role="alert">{{ error }}</p>
      <div v-if="lengths" aria-live="polite">
        <p v-if="lengths.max_sms_chars != null">
          En uzun SMS: {{ lengths.max_sms_chars }}/160 karakter
        </p>
        <p v-if="lengths.max_email_subject_chars != null">
          En uzun e-posta konusu: {{ lengths.max_email_subject_chars }}/80
          karakter
        </p>
      </div>
      <p v-if="approved" role="status">
        {{
          dispatched
            ? 'Bu onay için gönderim başlatıldı.'
            : 'Onay kaydedildi. Henüz gönderim yapılmadı.'
        }}
      </p>
      <button
        type="submit"
        :aria-disabled="pending || approved || startingDelivery"
      >
        {{ pending ? 'Onaylanıyor…' : 'Onayla' }}
      </button>
      <button
        v-if="approved"
        type="button"
        :aria-disabled="startingDelivery"
        @click="emit('send')"
      >
        {{
          startingDelivery
            ? 'Gönderim açılıyor…'
            : dispatched
              ? 'Gönderimi izle'
              : 'Gönderimi başlat'
        }}
      </button>
      <button
        type="button"
        :aria-disabled="pending || startingDelivery"
        @click="emit('back')"
      >
        Geri
      </button>
    </form>
  </section>
</template>
