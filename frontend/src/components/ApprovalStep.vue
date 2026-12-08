<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { LanguageRoute, RenderedLengths } from '../api/approvals'
import type { AudiencePreview } from '../api/audience'
import { draftKey, type Draft, type DraftTarget } from '../api/drafts'
import { deliveryLanguage, languageLabel, type Routing } from '../languages'
import AudienceSummary from './AudienceSummary.vue'

const props = defineProps<{
  audience: AudiencePreview
  drafts: Record<string, Draft>
  targets: DraftTarget[]
  routing: Routing
  approvedRoutes?: LanguageRoute[]
  pending: boolean
  approved: boolean
  lengths?: RenderedLengths
  startingDelivery: boolean
  dispatched: boolean
  error: string
}>()
const emit = defineEmits<{
  edit: [key: string, field: keyof Draft, value: string]
  approve: []
  send: [scheduledAt?: string]
  back: []
}>()
const heading = ref<HTMLHeadingElement>()
const schedule = ref('')

onMounted(() => heading.value?.focus())

const routes = computed(
  () =>
    props.approvedRoutes ??
    props.audience.language_counts.map((group) => ({
      ...group,
      target_language: deliveryLanguage(group.language, props.routing),
    })),
)
const excluded = computed(() =>
  routes.value
    .filter((group) => group.target_language === null)
    .reduce(
      (count, group) => ({
        sms: count.sms + group.sms_eligible_count,
        email: count.email + group.email_eligible_count,
      }),
      { sms: 0, email: 0 },
    ),
)

const entries = computed(() =>
  props.targets.map((target) => ({
    ...target,
    key: draftKey(target),
    draft: props.drafts[draftKey(target)],
  })),
)

function edit(key: string, field: keyof Draft, event: Event) {
  emit('edit', key, field, (event.currentTarget as HTMLTextAreaElement).value)
}
</script>

<template>
  <section aria-labelledby="approval-heading">
    <p>Adım 4 / 5</p>
    <h2 id="approval-heading" ref="heading" tabindex="-1">Önizleme ve onay</h2>
    <AudienceSummary :audience="audience" />
    <h3>Dil yönlendirmesi</h3>
    <ul v-if="routes.length">
      <li v-for="group in routes" :key="group.language ?? ''">
        {{ languageLabel(group.language) }} →
        {{
          group.target_language
            ? languageLabel(group.target_language)
            : 'Gönderme'
        }}
        ({{ group.sms_eligible_count }} SMS,
        {{ group.email_eligible_count }} e-posta)
      </li>
    </ul>
    <p>Kapsam dışında: {{ excluded.sms }} SMS, {{ excluded.email }} e-posta.</p>
    <p>
      Desteklenen yer tutucular: <code v-text="'{{first_name}}'"></code> ve
      <code v-text="'{{last_name}}'"></code>.
    </p>
    <form @submit.prevent="emit('approve')">
      <fieldset v-for="{ draft, language, variant, key } in entries" :key="key">
        <legend>
          {{ languageLabel(language) }}{{ variant ? ` · ${variant}` : '' }}
        </legend>
        <label :for="`approval-sms-${key}`">SMS</label>
        <textarea
          :id="`approval-sms-${key}`"
          :lang="language"
          :value="draft.sms"
          :readonly="pending || startingDelivery"
          rows="3"
          :aria-describedby="`sms-count-${key}`"
          @input="edit(key, 'sms', $event)"
        />
        <p :id="`sms-count-${key}`">
          Şablon: {{ [...draft.sms].length }} karakter
        </p>
        <label :for="`approval-subject-${key}`">E-posta konusu</label>
        <textarea
          :id="`approval-subject-${key}`"
          :lang="language"
          :value="draft.email_subject"
          :readonly="pending || startingDelivery"
          rows="2"
          :aria-describedby="`subject-count-${key}`"
          @input="edit(key, 'email_subject', $event)"
        />
        <p :id="`subject-count-${key}`">
          Şablon: {{ [...draft.email_subject].length }} karakter
        </p>
        <label :for="`approval-body-${key}`">E-posta gövdesi</label>
        <textarea
          :id="`approval-body-${key}`"
          :lang="language"
          :value="draft.email_body"
          :readonly="pending || startingDelivery"
          rows="5"
          @input="edit(key, 'email_body', $event)"
        />
      </fieldset>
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
      <template v-if="approved && !dispatched">
        <label for="delivery-schedule">Gönderim tarihi ve saati (UTC)</label>
        <input
          id="delivery-schedule"
          v-model="schedule"
          type="datetime-local"
          :readonly="startingDelivery"
          @keydown.enter.prevent
        />
        <button
          type="button"
          :aria-disabled="startingDelivery"
          @click="emit('send', schedule ? `${schedule}:00Z` : '')"
        >
          Gönderimi zamanla
        </button>
      </template>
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
