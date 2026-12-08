<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import {
  approveDraft,
  type LanguageRoute,
  type RenderedLengths,
} from './api/approvals'
import { previewAudience, type AudiencePreview } from './api/audience'
import {
  draftKey,
  streamDraft,
  type Draft,
  type DraftEntry,
  type DraftTarget,
} from './api/drafts'
import { startDelivery, type DeliveryStatus } from './api/delivery'
import ApprovalStep from './components/ApprovalStep.vue'
import AudienceSummary from './components/AudienceSummary.vue'
import DeliveryStep from './components/DeliveryStep.vue'
import LanguageSelection from './components/LanguageSelection.vue'
import {
  generationTargets,
  languageLabel,
  languages,
  type Routing,
} from './languages'

const brief = ref('')
const preview = ref<AudiencePreview>()
const briefInput = ref<HTMLTextAreaElement>()
const audienceHeading = ref<HTMLHeadingElement>()
const error = ref('')
const pending = ref(false)
const showContent = ref(false)
const contentHeading = ref<HTMLHeadingElement>()
const contentError = ref('')
const partialDraft = ref<DraftEntry>()
const completedDrafts = ref<Record<string, Draft>>({})
const showApproval = ref(false)
const editedDrafts = ref<Record<string, Draft>>()
const routing = ref<Routing>({
  direct_languages: ['tr'],
  remaining: '',
  include_unknown: false,
})
const routingError = ref('')
const abTest = ref(false)
const targets = computed<DraftTarget[]>(() =>
  generationTargets(routing.value).flatMap((language): DraftTarget[] =>
    abTest.value
      ? [
          { language, variant: 'A' },
          { language, variant: 'B' },
        ]
      : [{ language }],
  ),
)
const allDraftsReady = computed(
  () =>
    targets.value.length > 0 &&
    targets.value.every((target) => completedDrafts.value[draftKey(target)]),
)

function draftLabel(target: DraftTarget): string {
  const name = languageLabel(target.language)
  return target.variant ? `${name} · ${target.variant}` : name
}

function shownDraft(target: DraftTarget) {
  const key = draftKey(target)
  return (
    completedDrafts.value[key] ??
    (partialDraft.value && draftKey(partialDraft.value) === key
      ? partialDraft.value.draft
      : undefined)
  )
}
const approvalID = ref('')
const approvalLengths = ref<RenderedLengths>()
const approvedRoutes = ref<LanguageRoute[]>()
const approvalError = ref('')
const approvalPending = ref(false)
const deliveryPending = ref(false)
const deliveryStatus = ref<DeliveryStatus>()
const dispatchedApprovalID = ref('')
let activeStream: AbortController | undefined

async function submit() {
  if (pending.value) return
  error.value = ''
  if (!brief.value.trim()) {
    error.value = 'Kampanya isteğini yaz.'
    briefInput.value?.focus()
    return
  }
  pending.value = true
  try {
    const result = await previewAudience(brief.value.trim())
    preview.value = result
    abTest.value = false
    const known = result.language_counts
      .map((group) => group.language)
      .filter((language): language is string => language !== null)
    const onlyKnown =
      known.length === 1 && Object.hasOwn(languages, known[0]) ? known[0] : 'tr'
    changeRouting({
      direct_languages: [onlyKnown],
      remaining: '',
      include_unknown: false,
    })
  } catch (cause) {
    error.value =
      cause instanceof Error
        ? cause.message
        : 'Kitle önizlemesi oluşturulamadı. Tekrar dene.'
  } finally {
    pending.value = false
  }
  await nextTick()
  if (preview.value) audienceHeading.value?.focus()
  else briefInput.value?.focus()
}

async function goBack() {
  preview.value = undefined
  await nextTick()
  briefInput.value?.focus()
}

function invalidateApproval() {
  approvalID.value = ''
  approvalLengths.value = undefined
  approvedRoutes.value = undefined
  approvalError.value = ''
}

function changeRouting(next: Routing) {
  routing.value = next
  clearDrafts()
}

function changeABTest(event: Event) {
  abTest.value = (event.currentTarget as HTMLInputElement).checked
  clearDrafts()
}

function clearDrafts() {
  routingError.value = ''
  completedDrafts.value = {}
  editedDrafts.value = undefined
  invalidateApproval()
}

async function openContent() {
  const plan = routing.value
  if (
    preview.value?.language_counts.some(
      ({ language }) => language && !plan.direct_languages.includes(language),
    ) &&
    !plan.remaining
  ) {
    routingError.value = 'Seçilmeyen diller için gönderim kararını seç.'
    return
  }
  if (plan.remaining === 'fallback' && !plan.fallback_language) {
    routingError.value = 'Bir yedek dil seç.'
    return
  }
  if (!targets.value.length) {
    routingError.value = 'Taslak üretmek için en az bir dil seç.'
    return
  }
  routingError.value = ''
  showContent.value = true
  await nextTick()
  contentHeading.value?.focus()
  if (showContent.value && !allDraftsReady.value) void generateContent()
}

async function generateContent() {
  if (activeStream) return
  const request = new AbortController()
  activeStream = request
  contentError.value = ''
  try {
    for (const target of targets.value) {
      const key = draftKey(target)
      if (completedDrafts.value[key]) continue
      partialDraft.value = {
        ...target,
        draft: { sms: '', email_subject: '', email_body: '' },
      }
      const result = await streamDraft(
        brief.value.trim(),
        target,
        request.signal,
        (field, text) => {
          if (activeStream === request && partialDraft.value)
            partialDraft.value.draft[field] += text
        },
      )
      if (activeStream !== request) return
      completedDrafts.value[key] = result
    }
  } catch {
    if (activeStream === request && partialDraft.value)
      contentError.value = draftLabel(partialDraft.value)
  } finally {
    if (activeStream === request) {
      activeStream = undefined
      partialDraft.value = undefined
      if (contentError.value) {
        await nextTick()
        if (showContent.value && contentError.value)
          contentHeading.value?.focus()
      }
    }
  }
}

async function backToAudience() {
  activeStream?.abort()
  activeStream = undefined
  partialDraft.value = undefined
  contentError.value = ''
  showContent.value = false
  await nextTick()
  audienceHeading.value?.focus()
}

function openApproval() {
  if (!allDraftsReady.value) return
  editedDrafts.value ??= Object.fromEntries(
    Object.entries(completedDrafts.value).map(([language, draft]) => [
      language,
      { ...draft },
    ]),
  )
  showApproval.value = true
}

function editDraft(key: string, field: keyof Draft, value: string) {
  const draft = editedDrafts.value?.[key]
  if (!draft || approvalPending.value || deliveryPending.value) return
  draft[field] = value
  invalidateApproval()
}

async function approve() {
  if (
    !preview.value ||
    !editedDrafts.value ||
    approvalPending.value ||
    deliveryPending.value ||
    approvalID.value
  )
    return
  const drafts = editedDrafts.value
  approvalPending.value = true
  approvalError.value = ''
  try {
    const result = await approveDraft(
      preview.value.preview_id,
      routing.value,
      targets.value.map((target) => ({
        ...target,
        draft: drafts[draftKey(target)],
      })),
      abTest.value,
    )
    approvalID.value = result.approval_id
    approvalLengths.value = result
    approvedRoutes.value = result.language_routes
    approvalError.value = result.error ?? ''
  } catch (error) {
    approvalError.value =
      error instanceof Error
        ? error.message
        : 'Onay kaydedilemedi. Tekrar dene.'
  } finally {
    approvalPending.value = false
  }
}

async function sendApproved(scheduledAt?: string) {
  const id = approvalID.value
  if (!id || approvalPending.value || deliveryPending.value) return
  deliveryPending.value = true
  approvalError.value = ''
  try {
    deliveryStatus.value = await startDelivery(id, scheduledAt)
    dispatchedApprovalID.value = id
  } catch (error) {
    approvalError.value =
      error instanceof Error
        ? error.message
        : 'Gönderim başlatılamadı. Tekrar dene.'
  } finally {
    deliveryPending.value = false
  }
}

async function backToContent() {
  if (approvalPending.value || deliveryPending.value) return
  showApproval.value = false
  approvalError.value = ''
  await nextTick()
  contentHeading.value?.focus()
}
</script>

<template>
  <main>
    <header>
      <p class="eyebrow">Kampanya demosu</p>
      <h1>Smart Campaign Composer</h1>
      <p>
        Kampanya isteğinden hedef kitleyi önizle ve mesaj taslağı oluştur.
        Gerçek mesaj gönderilmez.
      </p>
    </header>
    <DeliveryStep
      v-if="deliveryStatus"
      :initial-status="deliveryStatus"
      @back="deliveryStatus = undefined"
    />
    <ApprovalStep
      v-else-if="showApproval && preview && editedDrafts"
      :audience="preview"
      :drafts="editedDrafts"
      :targets="targets"
      :routing="routing"
      :approved-routes="approvedRoutes"
      :pending="approvalPending"
      :approved="!!approvalID"
      :lengths="approvalLengths"
      :starting-delivery="deliveryPending"
      :dispatched="!!approvalID && dispatchedApprovalID === approvalID"
      :error="approvalError"
      @edit="editDraft"
      @approve="approve"
      @send="sendApproved"
      @back="backToContent"
    />
    <section v-else-if="showContent" aria-labelledby="content-heading">
      <p>Adım 3 / 5</p>
      <h2 id="content-heading" ref="contentHeading" tabindex="-1">İçerik</h2>
      <p role="status">
        {{
          allDraftsReady
            ? 'Taslaklar doğrulandı.'
            : partialDraft
              ? `${draftLabel(partialDraft)} taslak oluşturuluyor. Metin geçici.`
              : ''
        }}
      </p>
      <p v-if="contentError" role="alert">
        {{ contentError }} taslak tamamlanamadı. Tekrar dene.
      </p>
      <template v-for="target in targets" :key="draftKey(target)">
        <section v-if="shownDraft(target)" :lang="target.language">
          <h3 lang="tr">{{ draftLabel(target) }}</h3>
          <dl>
            <dt lang="tr">SMS</dt>
            <dd>{{ shownDraft(target)?.sms }}</dd>
            <dt lang="tr">E-posta konusu</dt>
            <dd>{{ shownDraft(target)?.email_subject }}</dd>
            <dt lang="tr">E-posta gövdesi</dt>
            <dd>{{ shownDraft(target)?.email_body }}</dd>
          </dl>
        </section>
      </template>
      <button v-if="allDraftsReady" type="button" @click="openApproval">
        Önizlemeye geç
      </button>
      <button v-if="contentError" type="button" @click="generateContent">
        Tekrar dene
      </button>
      <button type="button" @click="backToAudience">Geri</button>
    </section>
    <section v-else-if="preview" aria-labelledby="audience-heading">
      <p>Adım 2 / 5</p>
      <h2 id="audience-heading" ref="audienceHeading" tabindex="-1">Kitle</h2>
      <AudienceSummary :audience="preview" />
      <LanguageSelection
        :groups="preview.language_counts"
        :routing="routing"
        @change="changeRouting"
      />
      <label for="ab-test">
        <input
          id="ab-test"
          type="checkbox"
          :checked="abTest"
          @change="changeABTest"
        />
        A/B varyantları oluştur
      </label>
      <p v-if="routingError" role="alert">{{ routingError }}</p>
      <button type="button" @click="openContent">İçeriği oluştur</button>
      <button type="button" @click="goBack">Geri</button>
    </section>
    <section v-else aria-labelledby="brief-heading">
      <p>Adım 1 / 5</p>
      <h2 id="brief-heading">Kampanya isteği</h2>
      <p>
        API anahtarı yoksa demo yalnızca katalogdaki örnek brief’leri tanır.
      </p>
      <p>Kampanya isteğine kişisel veri ekleme.</p>
      <form @submit.prevent="submit">
        <label for="brief">Kampanya isteği</label>
        <textarea
          id="brief"
          ref="briefInput"
          v-model="brief"
          rows="5"
          :readonly="pending"
        />
        <button type="submit" :aria-disabled="pending">
          {{ pending ? 'Kitle aranıyor…' : 'Kitleyi bul' }}
        </button>
        <p v-if="error" role="alert">{{ error }}</p>
      </form>
    </section>
  </main>
</template>
