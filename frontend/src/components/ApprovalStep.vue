<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { AudiencePreview } from '../api/audience'
import type { Draft } from '../api/drafts'

defineProps<{
  audience: AudiencePreview
  draft: Draft
  pending: boolean
  approved: boolean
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
        {{ audience.segment.city }} · Son
        {{ audience.segment.lookback_days }} günde sepete ekleyip satın
        almayanlar
      </dd>
      <dt>Eşleşen kişi sayısı</dt>
      <dd>{{ audience.match_count }}</dd>
    </dl>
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
      <p id="sms-count">{{ [...draft.sms].length }} / 160 karakter</p>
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
        {{ [...draft.email_subject].length }} / 80 karakter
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
