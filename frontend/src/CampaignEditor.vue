<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import {
  approveDraft,
  ApprovalFieldError,
  checkDraft,
  type DraftCheck,
  type LanguageRoute,
  type RenderedLengths,
} from './api/approvals'
import {
  previewAudience,
  type AudiencePreview,
  type BriefExample,
} from './api/audience'
import {
  draftKey,
  DraftRepairExhausted,
  streamDraft,
  type Draft,
  type DraftTarget,
} from './api/drafts'
import { runLimited } from './concurrency'
import { LLMFailure } from './api/llm'
import { getDelivery, startDelivery, type DeliveryStatus } from './api/delivery'
import { type Campaign, type Step, steps } from './api/campaigns'
import { campaignPath, stepLabels, useCampaignSave } from './workspace'
import ApprovalStep from './components/ApprovalStep.vue'
import AudienceSummary from './components/AudienceSummary.vue'
import BriefExamples from './components/BriefExamples.vue'
import CampaignSummary from './components/CampaignSummary.vue'
import DeliveryStep from './components/DeliveryStep.vue'
import LanguageSelection from './components/LanguageSelection.vue'
import {
  allChannels,
  channelOptions,
  selectedChannelCounts,
  type Channel,
} from './channels'
import {
  channelEligible,
  generationTargets,
  languageLabel,
  languages,
  type Routing,
} from './languages'

const props = defineProps<{
  initial: Campaign
  requestedStep?: Step
  mode?: 'demo' | 'claude'
}>()
const emit = defineEmits<{ list: []; reload: [] }>()
const campaign = ref(props.initial)
const title = ref(props.initial.title)
const brief = ref(props.initial.draft.brief ?? '')
const preview = ref<AudiencePreview | undefined>(props.initial.draft.preview)
const step = ref<Step>(props.initial.step)
const briefInput = ref<HTMLTextAreaElement>()
const error = ref('')
const pending = ref(false)
const audienceElapsed = ref(0)
let audienceRequest: AbortController | undefined
let audienceTicker: number | undefined
let audienceDeadline: number | undefined
const contentHeading = ref<HTMLHeadingElement>()
const contentError = ref('')
// Drafts being written right now, keyed by draft key. Up to three stream at once.
type LiveDraft = {
  draft: Draft
  repairing: boolean
  field?: keyof Draft
}
const liveDrafts = ref<Record<string, LiveDraft>>({})
const draftConcurrency = 3
const completedDrafts = ref<Record<string, Draft>>(
  props.initial.draft.completed ?? {},
)
const editedDrafts = ref<Record<string, Draft> | undefined>(
  props.initial.draft.edited,
)
const routing = ref<Routing>(
  props.initial.draft.routing ?? {
    direct_languages: ['tr'],
    remaining: 'skip',
    include_unknown: false,
  },
)
const routingError = ref('')
const channelSelection = ref<Channel[] | undefined>(
  props.initial.draft.channels,
)
const channels = computed(() => channelSelection.value ?? allChannels)
const languageGroups = computed(() =>
  selectedChannelCounts(preview.value?.language_counts ?? [], channels.value),
)
const abTest = ref(props.initial.draft.abTest ?? false)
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

function draftState(target: DraftTarget) {
  const key = draftKey(target)
  if (completedDrafts.value[key]) return 'done'
  const live = liveDrafts.value[key]
  if (live) return live.repairing ? 'repairing' : 'writing'
  return 'waiting'
}
const writingTargets = computed(() =>
  targets.value.filter((target) => liveDrafts.value[draftKey(target)]),
)
const readyDraftCount = computed(
  () =>
    targets.value.filter((target) => completedDrafts.value[draftKey(target)])
      .length,
)

function shownDraft(target: DraftTarget) {
  const key = draftKey(target)
  return completedDrafts.value[key] ?? liveDrafts.value[key]?.draft
}
const approvalID = ref(props.initial.approval_id ?? '')
const approvalLengths = ref<RenderedLengths>()
const approvedRoutes = ref<LanguageRoute[]>()
const approvalError = ref('')
const approvalFieldError = ref<ApprovalFieldError>()
const approvalPending = ref(false)
const draftCheck = ref<DraftCheck>()
const checkPending = ref(false)
const checkError = ref('')
let checkRequest: AbortController | undefined
const deliveryPending = ref(false)
const deliveryStatus = ref<DeliveryStatus>()
const deliveryError = ref('')
const dispatchedApprovalID = ref(
  props.initial.delivery_id ? approvalID.value : '',
)
const delivered = computed(() => !!campaign.value.delivery_id)
const locked = computed(() => approvalPending.value || deliveryPending.value)
let activeStream: AbortController | undefined
let deliveryRequest: AbortController | undefined
const {
  state: saveState,
  error: saveError,
  queue: queueSave,
  flush: flushSave,
} = useCampaignSave(
  () => ({
    campaign: campaign.value,
    title: title.value,
    step: step.value,
    draft: {
      ...props.initial.draft,
      brief: brief.value,
      preview: preview.value,
      routing: routing.value,
      channels: channelSelection.value,
      abTest: abTest.value,
      completed: completedDrafts.value,
      edited: editedDrafts.value,
    },
  }),
  (saved) => {
    campaign.value = saved
  },
)

function canOpen(target: Step) {
  if (delivered.value) return target === 'delivery'
  switch (target) {
    case 'brief':
      return true
    case 'audience':
      return !!preview.value
    case 'content':
      return (
        channels.value.length > 0 &&
        !!preview.value &&
        (steps.indexOf(step.value) >= 2 ||
          Object.keys(completedDrafts.value).length > 0)
      )
    case 'approval':
      return !!preview.value && allDraftsReady.value && !!editedDrafts.value
    case 'delivery':
      return false
  }
}

function complete(target: Step) {
  switch (target) {
    case 'brief':
      return !!preview.value || delivered.value
    case 'audience':
      return (
        delivered.value ||
        (!!preview.value &&
          (allDraftsReady.value || steps.indexOf(step.value) >= 2))
      )
    case 'content':
      return allDraftsReady.value || delivered.value
    case 'approval':
      return !!approvalID.value || delivered.value
    case 'delivery':
      return delivered.value
  }
}

function stopStream() {
  activeStream?.abort()
  activeStream = undefined
  liveDrafts.value = {}
  contentError.value = ''
}

async function navigate(target: Step) {
  if (target !== 'brief') stopAudiencePreview()
  if (step.value === 'content' && target !== 'content') stopStream()
  if (target !== 'approval') clearCheck()
  step.value = target
  history.replaceState(null, '', campaignPath(campaign.value.id, target))
  if (!delivered.value) queueSave()
  await nextTick()
  document.querySelector<HTMLHeadingElement>('h2[data-step-heading]')?.focus()
}

function beforeUnload(event: BeforeUnloadEvent) {
  if (saveState.value !== 'saved') {
    event.preventDefault()
    event.returnValue = true
  }
}

async function leave() {
  if (locked.value) return
  stopAudiencePreview()
  if (await flushSave()) emit('list')
}
// The app bar link uses the same path so unsaved edits are flushed first.
defineExpose({ leave })

async function loadDelivery() {
  if (!campaign.value.delivery_id) return
  deliveryError.value = ''
  deliveryRequest?.abort()
  const request = new AbortController()
  deliveryRequest = request
  try {
    deliveryStatus.value = await getDelivery(
      campaign.value.delivery_id,
      request.signal,
    )
  } catch {
    if (!request.signal.aborted)
      deliveryError.value = 'Gönderim durumu okunamadı.'
  }
}

onMounted(() => {
  const requested = props.requestedStep
  if (requested && canOpen(requested)) step.value = requested
  history.replaceState(null, '', campaignPath(campaign.value.id, step.value))
  window.addEventListener('beforeunload', beforeUnload)
  if (delivered.value) void loadDelivery()
  else
    void nextTick(() =>
      document
        .querySelector<HTMLHeadingElement>('h2[data-step-heading]')
        ?.focus(),
    )
})
onUnmounted(() => {
  stopAudiencePreview()
  stopStream()
  clearCheck()
  deliveryRequest?.abort()
  window.removeEventListener('beforeunload', beforeUnload)
})

function changeBrief() {
  error.value = ''
  preview.value = undefined
  clearDrafts()
}

function chooseExample(example: BriefExample) {
  brief.value = example.brief
  if (!title.value.trim()) title.value = example.title
  changeBrief()
  briefInput.value?.focus()
}

function retrySave() {
  queueSave()
  void flushSave()
}

function finishAudiencePreview() {
  window.clearInterval(audienceTicker)
  window.clearTimeout(audienceDeadline)
  audienceRequest = undefined
  pending.value = false
}

function stopAudiencePreview() {
  audienceRequest?.abort()
  finishAudiencePreview()
}

async function cancelAudiencePreview(
  message = 'Kitle önizlemesi iptal edildi.',
) {
  stopAudiencePreview()
  error.value = message
  await nextTick()
  briefInput.value?.focus()
}

async function submit() {
  if (pending.value) return
  error.value = ''
  if (!brief.value.trim()) {
    error.value = 'Kampanya isteğini yaz.'
    briefInput.value?.focus()
    return
  }
  pending.value = true
  const request = new AbortController()
  audienceRequest = request
  audienceElapsed.value = 0
  const startedAt = performance.now()
  audienceTicker = window.setInterval(() => {
    audienceElapsed.value = Math.floor((performance.now() - startedAt) / 1000)
  }, 1000)
  audienceDeadline = window.setTimeout(() => {
    void cancelAudiencePreview(
      'Kitle önizlemesi 45 saniyede tamamlanmadı. Tekrar dene.',
    )
  }, 45_000)
  try {
    const result = await previewAudience(brief.value.trim(), request.signal)
    if (request.signal.aborted) return
    preview.value = result
    const suggested = allChannels.filter((id) =>
      result.requested_channels?.includes(id),
    )
    channelSelection.value = suggested.length ? suggested : [...allChannels]
    abTest.value = false
    const eligible = languageGroups.value.filter(channelEligible)
    const known = eligible
      .map((group) => group.language)
      .filter((language): language is string => language !== null)
    const supported = known.filter((language) =>
      Object.hasOwn(languages, language),
    )
    changeRouting({
      direct_languages:
        supported.length || eligible.length ? supported : ['tr'],
      remaining: 'skip',
      include_unknown: false,
    })
    finishAudiencePreview()
    await navigate('audience')
  } catch (cause) {
    if (request.signal.aborted) return
    error.value =
      cause instanceof Error
        ? cause.message
        : 'Kitle önizlemesi oluşturulamadı. Tekrar dene.'
  } finally {
    if (audienceRequest === request) finishAudiencePreview()
  }
  if (step.value === 'brief') briefInput.value?.focus()
}

function clearCheck() {
  approvalFieldError.value = undefined
  checkRequest?.abort()
  checkRequest = undefined
  checkPending.value = false
  draftCheck.value = undefined
  checkError.value = ''
}

function invalidateApproval() {
  clearCheck()
  approvalID.value = ''
  approvalLengths.value = undefined
  approvedRoutes.value = undefined
  approvalError.value = ''
}

function changeRouting(next: Routing) {
  routing.value = next
  clearDrafts()
}

function changeChannel(id: Channel, event: Event) {
  const checked = (event.currentTarget as HTMLInputElement).checked
  channelSelection.value = allChannels.filter((channel) =>
    channel === id ? checked : channels.value.includes(channel),
  )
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
  queueSave()
}

async function openContent() {
  if (!channels.value.length) {
    routingError.value = 'En az bir gönderim kanalı seç.'
    return
  }
  const plan = routing.value
  if (
    languageGroups.value.some(
      (group) =>
        channelEligible(group) &&
        group.language &&
        !plan.direct_languages.includes(group.language),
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
  await navigate('content')
  if (step.value === 'content' && !allDraftsReady.value) void generateContent()
}

async function generateContent() {
  if (activeStream || !channels.value.length) return
  const request = new AbortController()
  activeStream = request
  contentError.value = ''
  let failedTarget: DraftTarget | undefined
  const pending = targets.value.filter(
    (target) => !completedDrafts.value[draftKey(target)],
  )
  try {
    await runLimited(
      pending.map((target) => async () => {
        const key = draftKey(target)
        if (activeStream !== request) return
        liveDrafts.value[key] = {
          draft: { sms: '', email_subject: '', email_body: '' },
          repairing: false,
        }
        try {
          const result = await streamDraft(
            brief.value.trim(),
            target,
            request.signal,
            (field, text) => {
              const live = liveDrafts.value[key]
              if (activeStream !== request || !live) return
              live.draft[field] += text
              live.field = field
            },
            () => {
              const live = liveDrafts.value[key]
              if (activeStream !== request || !live) return
              live.draft = { sms: '', email_subject: '', email_body: '' }
              live.repairing = true
            },
            channels.value,
          )
          if (activeStream !== request) return
          completedDrafts.value[key] = result
          queueSave()
        } catch (cause) {
          failedTarget ??= target
          throw cause
        } finally {
          delete liveDrafts.value[key]
        }
      }),
      draftConcurrency,
    )
  } catch (cause) {
    if (activeStream === request && failedTarget) {
      const label = draftLabel(failedTarget)
      contentError.value =
        cause instanceof DraftRepairExhausted
          ? `${label} taslağını doğrulayamadık. Tamamlanan taslaklar korundu.`
          : cause instanceof LLMFailure
            ? cause.message
            : `${label} taslağı tamamlanamadı. Tekrar dene.`
    }
  } finally {
    if (activeStream === request) {
      activeStream = undefined
      liveDrafts.value = {}
      if (contentError.value) {
        await nextTick()
        if (step.value === 'content' && contentError.value)
          contentHeading.value?.focus()
      }
    }
  }
}

function backToAudience() {
  void navigate('audience')
}

function openApproval() {
  if (!allDraftsReady.value) return
  editedDrafts.value ??= Object.fromEntries(
    Object.entries(completedDrafts.value).map(([language, draft]) => [
      language,
      { ...draft },
    ]),
  )
  void navigate('approval')
}

function editDraft(key: string, field: keyof Draft, value: string) {
  const draft = editedDrafts.value?.[key]
  if (!draft || approvalPending.value || deliveryPending.value) return
  draft[field] = value
  invalidateApproval()
  queueSave()
}

async function checkPersonalization() {
  if (!preview.value || !editedDrafts.value || checkPending.value) return
  clearCheck()
  const request = new AbortController()
  checkRequest = request
  checkPending.value = true
  const drafts = editedDrafts.value
  try {
    const result = await checkDraft(
      preview.value.preview_id,
      routing.value,
      targets.value.map((target) => ({
        ...target,
        draft: drafts[draftKey(target)],
      })),
      abTest.value,
      channels.value,
      request.signal,
    )
    if (checkRequest === request) {
      draftCheck.value = result
      approvalFieldError.value = result.fieldError
      checkError.value = result.fieldError ? '' : (result.error ?? '')
    }
  } catch (cause) {
    if (checkRequest === request) {
      if (cause instanceof ApprovalFieldError) approvalFieldError.value = cause
      else
        checkError.value =
          cause instanceof Error ? cause.message : 'Uzunluklar hesaplanamadı.'
    }
  } finally {
    if (checkRequest === request) checkPending.value = false
  }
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
  approvalFieldError.value = undefined
  try {
    if (!(await flushSave())) return
    const result = await approveDraft(
      preview.value.preview_id,
      routing.value,
      targets.value.map((target) => ({
        ...target,
        draft: drafts[draftKey(target)],
      })),
      abTest.value,
      channels.value,
      { id: campaign.value.id, version: campaign.value.version },
    )
    if (result.campaign_version)
      campaign.value.version = result.campaign_version
    approvalID.value = result.approval_id
    approvalLengths.value = result
    approvedRoutes.value = result.language_routes
    approvalFieldError.value = result.fieldError
    approvalError.value = result.fieldError ? '' : (result.error ?? '')
  } catch (error) {
    if (error instanceof ApprovalFieldError) approvalFieldError.value = error
    else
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
    if (!(await flushSave()) || id !== approvalID.value) return
    deliveryStatus.value = await startDelivery(id, scheduledAt)
    campaign.value.delivery_id = deliveryStatus.value.delivery_id
    dispatchedApprovalID.value = id
    await navigate('delivery')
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
  approvalError.value = ''
  await navigate('content')
}
</script>

<template>
  <div>
    <button
      class="secondary back-to-list"
      type="button"
      :disabled="locked"
      @click="leave"
    >
      ← Kampanyalar
    </button>
    <div class="editor-title">
      <h1>{{ campaign.title || 'Adsız Kampanya' }}</h1>
      <p class="muted" role="status">
        {{
          delivered
            ? 'Sahte gönderim'
            : saveState === 'pending'
              ? 'Taslak kaydediliyor…'
              : saveState === 'saved'
                ? 'Taslak kaydedildi'
                : 'Taslak kaydedilemedi'
        }}
      </p>
    </div>
    <nav aria-label="Kampanya adımları" class="stepper">
      <ol>
        <li v-for="(item, i) in steps" :key="item">
          <button
            type="button"
            :aria-current="item === step ? 'step' : undefined"
            :disabled="locked || !canOpen(item)"
            @click="navigate(item)"
          >
            <span aria-hidden="true">{{
              item !== step && complete(item) ? '✓' : i + 1
            }}</span>
            {{ stepLabels[item] }}
          </button>
        </li>
      </ol>
    </nav>
    <div v-if="saveError" class="panel">
      <p role="alert">{{ saveError }}</p>
      <div class="form-actions">
        <button type="button" @click="retrySave">Kaydetmeyi Tekrar Dene</button>
        <button type="button" class="secondary" @click="emit('reload')">
          Güncel Kaydı Aç
        </button>
      </div>
    </div>
    <DeliveryStep
      v-if="step === 'delivery' && deliveryStatus"
      :initial-status="deliveryStatus"
    />
    <CampaignSummary
      v-if="step === 'delivery' && delivered"
      :brief="brief"
      :audience="preview"
      :routing="routing"
      :channels="channels"
      :targets="targets"
      :drafts="editedDrafts"
    />
    <section v-else-if="step === 'delivery'" class="panel">
      <h2>Gönderim</h2>
      <p v-if="deliveryError" role="alert">{{ deliveryError }}</p>
      <button v-if="deliveryError" type="button" @click="loadDelivery">
        Tekrar Dene
      </button>
      <p v-else role="status">Gönderim yükleniyor…</p>
    </section>
    <ApprovalStep
      v-else-if="step === 'approval' && preview && editedDrafts"
      :audience="preview"
      :drafts="editedDrafts"
      :targets="targets"
      :routing="routing"
      :channels="channels"
      :approved-routes="approvedRoutes"
      :pending="approvalPending"
      :draft-check="draftCheck"
      :check-pending="checkPending"
      :check-error="checkError"
      :approved="!!approvalID"
      :lengths="approvalLengths"
      :starting-delivery="deliveryPending"
      :dispatched="!!approvalID && dispatchedApprovalID === approvalID"
      :error="approvalError"
      :field-error="approvalFieldError"
      @edit="editDraft"
      @check="checkPersonalization"
      @approve="approve"
      @send="sendApproved"
      @back="backToContent"
    />
    <section
      v-else-if="step === 'content'"
      class="panel"
      aria-labelledby="content-heading"
    >
      <p class="eyebrow">Adım 3 / 5</p>
      <h2
        id="content-heading"
        ref="contentHeading"
        data-step-heading
        tabindex="-1"
      >
        İçerik
      </h2>
      <div class="generation-progress">
        <p role="status">
          {{
            allDraftsReady
              ? 'Taslaklar doğrulandı.'
              : writingTargets.length
                ? `${writingTargets.map(draftLabel).join(', ')} ${writingTargets.length > 1 ? 'taslakları' : 'taslak'} oluşturuluyor. Metin geçici.`
                : ''
          }}
        </p>
        <p class="muted progress-count" aria-hidden="true">
          {{ readyDraftCount }}/{{ targets.length }} taslak hazır
          <span v-if="writingTargets.length">
            · Aynı anda en fazla {{ draftConcurrency }} taslak yazılır</span
          >
        </p>
      </div>
      <p v-if="contentError" role="alert">
        {{ contentError }}
      </p>
      <div class="draft-grid">
        <section
          v-for="target in targets"
          :key="draftKey(target)"
          class="draft-card"
          :class="[
            `draft-${draftState(target)}`,
            target.variant && `variant-${target.variant.toLowerCase()}`,
          ]"
          :lang="target.language"
        >
          <div class="draft-card-heading" lang="tr">
            <h3>
              <span v-if="target.variant" class="variant-badge">{{
                target.variant
              }}</span>
              {{ languageLabel(target.language) }}
            </h3>
            <span class="draft-state">{{
              {
                done: 'Hazır',
                writing: 'Yazılıyor',
                repairing: 'Düzeltiliyor',
                waiting: 'Sırada',
              }[draftState(target)]
            }}</span>
          </div>
          <div v-if="shownDraft(target)" class="draft-channels">
            <section v-if="channels.includes('sms')" class="draft-channel">
              <h4 class="draft-channel-title" lang="tr">SMS</h4>
              <p
                class="draft-text"
                :class="{
                  typing:
                    draftState(target) === 'writing' &&
                    liveDrafts[draftKey(target)]?.field === 'sms',
                }"
              >
                {{ shownDraft(target)?.sms }}
              </p>
            </section>
            <section v-if="channels.includes('email')" class="draft-channel">
              <h4 class="draft-channel-title" lang="tr">E-posta</h4>
              <dl>
                <dt lang="tr">Konu</dt>
                <dd
                  :class="{
                    typing:
                      draftState(target) === 'writing' &&
                      liveDrafts[draftKey(target)]?.field === 'email_subject',
                  }"
                >
                  {{ shownDraft(target)?.email_subject }}
                </dd>
                <dt lang="tr">Gövde</dt>
                <dd
                  :class="{
                    typing:
                      draftState(target) === 'writing' &&
                      liveDrafts[draftKey(target)]?.field === 'email_body',
                  }"
                >
                  {{ shownDraft(target)?.email_body }}
                </dd>
              </dl>
            </section>
          </div>
          <p v-else-if="draftState(target) === 'repairing'" class="muted hint">
            Claude çıktıyı düzeltiyor…
          </p>
          <p v-else class="muted hint">Sırası gelince başlar.</p>
        </section>
      </div>
      <div class="step-actions">
        <button v-if="allDraftsReady" type="button" @click="openApproval">
          Önizlemeye Geç
        </button>
        <button
          v-if="!allDraftsReady && !writingTargets.length"
          type="button"
          @click="generateContent"
        >
          {{ contentError ? 'Bu Taslağı Tekrar Dene' : 'Üretime Devam Et' }}
        </button>
        <button type="button" class="secondary" @click="backToAudience">
          {{ contentError ? 'Kitleye Dön' : 'Geri' }}
        </button>
      </div>
    </section>
    <section
      v-else-if="step === 'audience' && preview"
      class="panel"
      aria-labelledby="audience-heading"
    >
      <p class="eyebrow">Adım 2 / 5</p>
      <h2 id="audience-heading" data-step-heading tabindex="-1">Kitle</h2>
      <div class="step-section">
        <AudienceSummary :audience="preview" />
      </div>
      <div class="step-section">
        <fieldset class="plain">
          <legend><h3>Gönderim Kanalları</h3></legend>
          <p v-if="preview.requested_channels?.length" class="muted">
            Brief’ten önerilen kanallar:
            {{
              channelOptions
                .filter(({ id }) => preview?.requested_channels?.includes(id))
                .map(({ label }) => label)
                .join(', ')
            }}. Seçimi değiştirebilirsin.
          </p>
          <div class="option-list">
            <label
              v-for="option in channelOptions"
              :key="option.id"
              class="option"
            >
              <input
                type="checkbox"
                :checked="channels.includes(option.id)"
                @change="changeChannel(option.id, $event)"
              />
              {{ option.label }}
            </label>
          </div>
        </fieldset>
      </div>
      <div class="step-section">
        <LanguageSelection
          :groups="languageGroups"
          :routing="routing"
          @change="changeRouting"
        />
      </div>
      <div class="step-section">
        <h3>Varyantlar</h3>
        <label for="ab-test" class="option">
          <input
            id="ab-test"
            type="checkbox"
            :checked="abTest"
            @change="changeABTest"
          />
          A/B varyantları oluştur
        </label>
        <p class="muted hint">
          Her dil için iki farklı metin üretilir. Alıcılar her dil grubunda A ve
          B arasında dengeli dağıtılır.
        </p>
      </div>
      <p v-if="routingError" role="alert">{{ routingError }}</p>
      <div class="step-actions">
        <button type="button" @click="openContent">İçeriği Oluştur</button>
        <button type="button" class="secondary" @click="navigate('brief')">
          Geri
        </button>
      </div>
    </section>
    <section v-else class="panel" aria-labelledby="brief-heading">
      <p class="eyebrow">Adım 1 / 5</p>
      <h2 id="brief-heading" data-step-heading tabindex="-1">
        Kampanya İsteği
      </h2>
      <p v-if="mode === 'demo'" class="notice">
        Anahtarsız demo: Kitle örnek veriden hesaplanır, taslaklar hazır
        şablonlardan üretilir ve Claude çağrılmaz.
      </p>
      <BriefExamples
        :selected="brief"
        :disabled="pending"
        @choose="chooseExample"
      />
      <p class="muted hint">Kampanya isteğine kişisel veri ekleme.</p>
      <form @submit.prevent="submit">
        <label for="campaign-title">Kampanya adı</label>
        <input
          id="campaign-title"
          placeholder="Örn. Sepet hatırlatması"
          v-model="title"
          maxlength="120"
          :readonly="pending"
          @input="queueSave"
        />
        <label for="brief">Kampanya isteği</label>
        <textarea
          id="brief"
          ref="briefInput"
          v-model="brief"
          rows="5"
          :readonly="pending"
          @input="changeBrief"
        />
        <p v-if="pending" role="status">
          {{
            mode === 'claude'
              ? 'Hedef kitle hazırlanıyor ve doğrulanıyor.'
              : 'Eşleşmeler ve kanal uygunluğu hesaplanıyor.'
          }}
        </p>
        <p v-if="pending">Geçen süre: {{ audienceElapsed }} sn</p>
        <div class="form-actions">
          <button type="submit" :disabled="pending">
            {{
              pending
                ? 'Kitle Hesaplanıyor…'
                : error
                  ? 'Tekrar Dene'
                  : 'Kitleyi Bul'
            }}
          </button>
          <button
            v-if="pending"
            type="button"
            class="secondary"
            @click="cancelAudiencePreview()"
          >
            İptal Et
          </button>
        </div>
        <p v-if="error" role="alert">{{ error }}</p>
      </form>
    </section>
  </div>
</template>
