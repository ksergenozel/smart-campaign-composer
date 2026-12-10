<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import type {
  ApprovalFieldError,
  DraftCheck,
  LanguageRoute,
  RenderedLengths,
} from '../api/approvals'
import type { AudiencePreview } from '../api/audience'
import { draftKey, type Draft, type DraftTarget } from '../api/drafts'
import {
  deliveryLanguage,
  languageLabel,
  routedChannelCounts,
  type Routing,
} from '../languages'
import {
  channelOptions,
  selectedChannelCounts,
  type Channel,
} from '../channels'
import { nextScheduleMinute, scheduleUTC } from '../schedule'
import MessageField from './MessageField.vue'
import SampleText from './SampleText.vue'

const props = defineProps<{
  audience: AudiencePreview
  drafts: Record<string, Draft>
  targets: DraftTarget[]
  routing: Routing
  channels: Channel[]
  approvedRoutes?: LanguageRoute[]
  pending: boolean
  draftCheck?: DraftCheck
  checkPending: boolean
  checkError: string
  approved: boolean
  lengths?: RenderedLengths
  startingDelivery: boolean
  dispatched: boolean
  error: string
  fieldError?: ApprovalFieldError
}>()
const emit = defineEmits<{
  edit: [key: string, field: keyof Draft, value: string]
  approve: []
  check: []
  send: [scheduledAt?: string]
  back: []
}>()
const heading = ref<HTMLHeadingElement>()
const schedule = ref('')
const scheduleMin = ref('')
const scheduleError = ref('')
const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone
const showSchedule = ref(false)
const language = ref(props.targets[0]?.language ?? '')
const channel = ref<Channel>(props.channels[0] ?? 'sms')
const editing = ref('')
const editor = ref<HTMLElement>()
const comparison = ref<HTMLElement>()

const availableLanguages = computed(() => [
  ...new Set(props.targets.map((target) => target.language)),
])
const visibleChannels = computed(() =>
  channelOptions.filter(({ id }) => props.channels.includes(id)),
)
const working = computed(() => props.pending || props.startingDelivery)

async function openEditor(key: string) {
  editing.value = key
  await nextTick()
  editor.value?.querySelector('textarea')?.focus()
}

watch(
  () => props.fieldError,
  async (issue) => {
    if (!issue) return
    const key = draftKey(issue)
    if (!props.drafts[key]) return
    language.value = issue.language
    channel.value = issue.field === 'sms' ? 'sms' : 'email'
    editing.value = key
    await nextTick()
    editor.value
      ?.querySelector<HTMLTextAreaElement>('textarea[aria-invalid="true"]')
      ?.focus()
  },
  { flush: 'post' },
)

async function closeEditor(restoreFocus = true) {
  const key = editing.value
  editing.value = ''
  if (!restoreFocus) return
  await nextTick()
  comparison.value?.querySelector<HTMLButtonElement>(`#edit-${key}`)?.focus()
}

function changeChannel(next: Channel) {
  channel.value = next
  void closeEditor(false)
}

async function toggleSchedule() {
  showSchedule.value = !showSchedule.value
  if (showSchedule.value) {
    scheduleMin.value = nextScheduleMinute()
    schedule.value = scheduleMin.value
    scheduleError.value = ''
    await nextTick()
    heading.value?.parentElement
      ?.querySelector<HTMLInputElement>('#delivery-schedule')
      ?.focus()
  }
}

function submitSchedule() {
  if (working.value) return
  const now = new Date()
  const utc = scheduleUTC(schedule.value, now)
  if (!utc) {
    scheduleMin.value = nextScheduleMinute(now)
    scheduleError.value =
      'Gelecekte bir tarih ve saat seç. Saat değişimi varsa farklı bir saat kullan.'
    heading.value?.parentElement
      ?.querySelector<HTMLInputElement>('#delivery-schedule')
      ?.focus()
    return
  }
  scheduleError.value = ''
  emit('send', utc)
}

const sampleRecipient = { firstName: 'Ahmet', lastName: 'Yılmaz' }

onMounted(() => heading.value?.focus())

const routes = computed(
  () =>
    props.approvedRoutes ??
    selectedChannelCounts(props.audience.language_counts, props.channels).map(
      (group) => ({
        ...group,
        target_language: deliveryLanguage(group.language, props.routing),
      }),
    ),
)
const counts = computed(() => routedChannelCounts(routes.value))
const selectedCount = computed(() =>
  routes.value.reduce(
    (sum, group) =>
      group.target_language === language.value
        ? sum +
          (channel.value === 'sms'
            ? group.sms_eligible_count
            : group.email_eligible_count)
        : sum,
    0,
  ),
)

const entries = computed(() =>
  props.targets
    .filter((target) => target.language === language.value)
    .map((target) => ({
      ...target,
      key: draftKey(target),
      draft: props.drafts[draftKey(target)],
    })),
)

const fields = [
  {
    key: 'sms',
    id: 'sms',
    label: 'SMS',
    rows: 3,
    limit: 160,
    length: 'max_sms_chars',
  },
  {
    key: 'email_subject',
    id: 'subject',
    label: 'Konu',
    name: 'E-posta konusu',
    rows: 2,
    limit: 80,
    length: 'max_email_subject_chars',
  },
  {
    key: 'email_body',
    id: 'body',
    label: 'Gövde',
    name: 'E-posta gövdesi',
    rows: 5,
  },
] as const
const channelFields = computed(() =>
  fields.filter((field) =>
    channel.value === 'sms' ? field.key === 'sms' : field.key !== 'sms',
  ),
)
const editingEntry = computed(() =>
  entries.value.find((entry) => entry.key === editing.value),
)

// The approval returns final lengths; before that, show the pre-check's.
const resultLengths = computed(() => props.lengths ?? props.draftCheck)

function renderedMax(key: string) {
  const lengths = props.draftCheck?.lengths_by_draft?.[key]
  return channel.value === 'sms'
    ? lengths?.max_sms_chars
    : lengths?.max_email_subject_chars
}
</script>

<template>
  <section class="panel approval" aria-labelledby="approval-heading">
    <div class="approval-intro">
      <p class="eyebrow">Adım 4 / 5</p>
      <h2 id="approval-heading" ref="heading" tabindex="-1">
        Önizleme ve Onay
      </h2>
      <p class="muted">
        Bir dil ve kanal seç. Mesajları incele, gerekirse yalnız seçtiğin metni
        düzenle.
      </p>
      <div class="approval-summary" aria-label="Kampanya kapsamı">
        <span
          ><strong>{{ audience.match_count }}</strong> eşleşen kişi</span
        >
        <span
          ><strong>{{ counts.included.sms }}</strong> SMS</span
        >
        <span
          ><strong>{{ counts.included.email }}</strong> e-posta</span
        >
      </div>
      <section
        v-if="routes.length"
        class="approval-routing"
        aria-labelledby="approval-routing-heading"
      >
        <h3 id="approval-routing-heading">Dil Yönlendirmesi ve Kapsam</h3>
        <table>
          <thead>
            <tr>
              <th scope="col">Alıcı dili</th>
              <th scope="col">Gönderilecek metin</th>
              <th scope="col" class="number">SMS</th>
              <th scope="col" class="number">E-posta</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="group in routes"
              :key="group.language ?? ''"
              :class="{ 'route-excluded': !group.target_language }"
            >
              <th scope="row">{{ languageLabel(group.language) }}</th>
              <td>
                <span
                  class="route-badge"
                  :class="
                    !group.target_language
                      ? 'route-off'
                      : group.target_language === group.language
                        ? 'route-own'
                        : 'route-fallback'
                  "
                  >{{
                    !group.target_language
                      ? 'Gönderilmeyecek'
                      : group.target_language === group.language
                        ? `${languageLabel(group.target_language)} metin`
                        : `Yedek: ${languageLabel(group.target_language)}`
                  }}</span
                >
              </td>
              <td class="number">{{ group.sms_eligible_count }}</td>
              <td class="number">{{ group.email_eligible_count }}</td>
            </tr>
          </tbody>
        </table>
        <p class="muted hint">
          Kapsam dışında: {{ counts.excluded.sms }} SMS,
          {{ counts.excluded.email }} e-posta. Kanal sayıları aynı kişiyi
          içerebilir.
        </p>
      </section>
    </div>
    <form class="approval-form" novalidate @submit.prevent="emit('approve')">
      <div class="approval-tools">
        <div class="approval-language">
          <label for="approval-language">Önizleme dili</label>
          <select
            id="approval-language"
            v-model="language"
            :disabled="availableLanguages.length < 2"
            @change="closeEditor(false)"
          >
            <option
              v-for="code in availableLanguages"
              :key="code"
              :value="code"
            >
              {{ languageLabel(code) }}
            </option>
          </select>
        </div>
        <div class="channel-switch" role="group" aria-label="Önizleme kanalı">
          <button
            v-for="item in visibleChannels"
            :key="item.id"
            type="button"
            :aria-pressed="channel === item.id"
            @click="changeChannel(item.id)"
          >
            {{ item.label }}
          </button>
        </div>
      </div>
      <p class="muted approval-context">
        {{ selectedCount }} uygun kanal işi · Örnek alıcı:
        {{ sampleRecipient.firstName }} {{ sampleRecipient.lastName }}
      </p>
      <div
        ref="comparison"
        class="preview-grid"
        :class="{ comparing: entries.length > 1 }"
      >
        <article
          v-for="entry in entries"
          :key="entry.key"
          class="preview-card"
          :class="entry.variant && `variant-${entry.variant.toLowerCase()}`"
        >
          <div class="preview-card-heading">
            <h3>
              <span v-if="entry.variant" class="variant-badge">{{
                entry.variant
              }}</span>
              {{
                entry.variant ? `Varyant ${entry.variant}` : 'Mesaj Önizlemesi'
              }}
            </h3>
            <button
              :id="`edit-${entry.key}`"
              type="button"
              class="secondary"
              :disabled="working"
              :aria-label="
                entry.variant ? `Düzenle: varyant ${entry.variant}` : undefined
              "
              @click="openEditor(entry.key)"
            >
              Düzenle
            </button>
          </div>
          <div :lang="entry.language" class="preview-message" :class="channel">
            <p v-if="channel === 'sms'">
              <SampleText :text="entry.draft.sms" v-bind="sampleRecipient" />
            </p>
            <template v-else>
              <strong class="preview-subject"
                ><SampleText
                  :text="entry.draft.email_subject"
                  v-bind="sampleRecipient"
              /></strong>
              <p>
                <SampleText
                  :text="entry.draft.email_body"
                  v-bind="sampleRecipient"
                />
              </p>
            </template>
          </div>
          <p
            v-if="renderedMax(entry.key) != null"
            class="preview-limit"
            :class="{
              'over-limit':
                (renderedMax(entry.key) ?? 0) > (channel === 'sms' ? 160 : 80),
            }"
          >
            Alıcıya göre en uzun: {{ renderedMax(entry.key) }}/{{
              channel === 'sms' ? 160 : 80
            }}
          </p>
        </article>
      </div>
      <section
        v-if="editingEntry"
        ref="editor"
        class="approval-edit"
        :class="
          editingEntry.variant &&
          `variant-${editingEntry.variant.toLowerCase()}`
        "
        aria-labelledby="approval-edit-heading"
      >
        <div class="preview-card-heading">
          <h3 id="approval-edit-heading">
            <span v-if="editingEntry.variant" class="variant-badge">{{
              editingEntry.variant
            }}</span>
            {{ languageLabel(editingEntry.language) }} ·
            {{ channel === 'sms' ? 'SMS' : 'E-posta'
            }}{{ editingEntry.variant ? ` · ${editingEntry.variant}` : '' }}
          </h3>
          <button type="button" class="secondary" @click="closeEditor()">
            Önizlemeye Dön
          </button>
        </div>
        <MessageField
          v-for="field in channelFields"
          :key="field.key"
          :id="`approval-${field.id}-${editingEntry.key}`"
          :label="field.label"
          :name="'name' in field ? field.name : undefined"
          :language="editingEntry.language"
          :value="editingEntry.draft[field.key]"
          :error="
            fieldError &&
            draftKey(fieldError) === editingEntry.key &&
            fieldError.field === field.key
              ? fieldError.message
              : undefined
          "
          :rows="field.rows"
          :locked="working"
          :limit="'limit' in field ? field.limit : undefined"
          :checked="!!draftCheck?.lengths_by_draft"
          :max="
            'length' in field
              ? draftCheck?.lengths_by_draft?.[editingEntry.key]?.[field.length]
              : undefined
          "
          @edit="emit('edit', editingEntry.key, field.key, $event)"
        />
      </section>
      <p v-if="error" role="alert">{{ error }}</p>
      <p v-if="!approved && checkError" role="alert">{{ checkError }}</p>
      <div
        v-else-if="approved || (draftCheck && !fieldError)"
        class="check-result"
        :class="approved ? 'is-approved' : 'is-checked'"
        role="status"
      >
        <span class="check-icon" aria-hidden="true">✓</span>
        <div class="check-body">
          <p class="check-title">
            {{
              !approved
                ? 'Uzunluklar kontrol edildi'
                : dispatched
                  ? 'Onaylandı ve gönderim başlatıldı'
                  : 'Onaylandı'
            }}
          </p>
          <p class="check-detail">
            {{
              !approved
                ? 'Tüm alıcılar için sınırlar aşılmıyor. Bu kontrol onay oluşturmaz.'
                : dispatched
                  ? 'Bu onay için gönderim başlatıldı.'
                  : 'Alıcıya göre uzunluklar doğrulandı. Henüz gönderim yapılmadı.'
            }}
          </p>
          <dl v-if="resultLengths" class="check-lengths">
            <div v-if="resultLengths.max_sms_chars != null">
              <dt>En uzun SMS</dt>
              <dd>{{ resultLengths.max_sms_chars }}/160</dd>
            </div>
            <div v-if="resultLengths.max_email_subject_chars != null">
              <dt>En uzun e-posta konusu</dt>
              <dd>{{ resultLengths.max_email_subject_chars }}/80</dd>
            </div>
          </dl>
        </div>
      </div>
      <div class="approval-actions">
        <button
          type="button"
          class="secondary"
          :disabled="working"
          @click="emit('back')"
        >
          Geri
        </button>
        <div>
          <button
            v-if="!approved"
            class="secondary"
            type="button"
            :disabled="checkPending || working"
            @click="emit('check')"
          >
            {{
              checkPending
                ? 'Uzunluklar Hesaplanıyor…'
                : 'Uzunlukları Önceden Kontrol Et'
            }}
          </button>
          <button v-if="!approved" type="submit" :disabled="working">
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
                ? 'Gönderim Açılıyor…'
                : dispatched
                  ? 'Gönderimi İzle'
                  : 'Gönderimi Başlat'
            }}
          </button>
          <button
            v-if="approved && !dispatched"
            type="button"
            class="secondary"
            :aria-expanded="showSchedule"
            :disabled="working"
            @click="toggleSchedule"
          >
            {{ showSchedule ? 'Zamanlamayı Kapat' : 'Zaman Seç' }}
          </button>
        </div>
      </div>
      <div
        v-if="approved && !dispatched && showSchedule"
        class="approval-schedule"
      >
        <h3>Zamanlanmış Gönderim</h3>
        <p class="muted hint">
          Saat, tarayıcının saat diliminde ({{ timeZone }}) girilir; sunucuya
          UTC olarak gönderilir.
        </p>
        <div class="schedule-row">
          <div class="schedule-field">
            <label for="delivery-schedule"
              >Gönderim tarihi ve saati ({{ timeZone }})</label
            >
            <input
              id="delivery-schedule"
              v-model="schedule"
              type="datetime-local"
              :min="scheduleMin"
              :readonly="startingDelivery"
              :aria-invalid="scheduleError ? 'true' : undefined"
              :aria-describedby="scheduleError ? 'schedule-error' : undefined"
              @input="scheduleError = ''"
              @keydown.enter.prevent="submitSchedule"
            />
          </div>
          <button
            type="button"
            :disabled="startingDelivery"
            @click="submitSchedule"
          >
            Gönderimi Zamanla
          </button>
        </div>
        <p v-if="scheduleError" id="schedule-error" role="alert">
          {{ scheduleError }}
        </p>
      </div>
    </form>
  </section>
</template>
