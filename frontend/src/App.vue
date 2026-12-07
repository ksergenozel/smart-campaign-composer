<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { approveDraft, type RenderedLengths } from './api/approvals'
import {
  describeSegment,
  previewAudience,
  type AudiencePreview,
} from './api/audience'
import { streamDraft, type Draft } from './api/drafts'
import { startDelivery, type DeliveryStatus } from './api/delivery'
import ApprovalStep from './components/ApprovalStep.vue'
import DeliveryStep from './components/DeliveryStep.vue'

const brief = ref('')
const preview = ref<AudiencePreview>()
const briefInput = ref<HTMLTextAreaElement>()
const audienceHeading = ref<HTMLHeadingElement>()
const error = ref('')
const pending = ref(false)
const showContent = ref(false)
const contentHeading = ref<HTMLHeadingElement>()
const contentError = ref(false)
const partialDraft = ref<Draft>()
const completedDraft = ref<Draft>()
const showApproval = ref(false)
const editedDraft = ref<Draft>()
const approvalID = ref('')
const approvalLengths = ref<RenderedLengths>()
const approvalError = ref('')
const approvalPending = ref(false)
const deliveryPending = ref(false)
const deliveryStatus = ref<DeliveryStatus>()
const dispatchedApprovalID = ref('')
let draftKey = ''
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
    const key = JSON.stringify([brief.value.trim(), result.segment])
    if (key !== draftKey) {
      completedDraft.value = undefined
      editedDraft.value = undefined
    }
    draftKey = key
    approvalID.value = ''
    approvalLengths.value = undefined
    approvalError.value = ''
    preview.value = result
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

async function openContent() {
  showContent.value = true
  await nextTick()
  contentHeading.value?.focus()
  if (showContent.value && !completedDraft.value) void generateContent()
}

async function generateContent() {
  if (activeStream) return
  const request = new AbortController()
  activeStream = request
  contentError.value = false
  const partial = { sms: '', email_subject: '', email_body: '' }
  partialDraft.value = partial
  try {
    const result = await streamDraft(
      brief.value.trim(),
      request.signal,
      (field, text) => {
        if (activeStream === request && partialDraft.value)
          partialDraft.value[field] += text
      },
    )
    if (activeStream === request) completedDraft.value = result
  } catch {
    if (activeStream === request) contentError.value = true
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
  contentError.value = false
  showContent.value = false
  await nextTick()
  audienceHeading.value?.focus()
}

function openApproval() {
  if (!completedDraft.value) return
  editedDraft.value ??= { ...completedDraft.value }
  showApproval.value = true
}

function editDraft(field: keyof Draft, value: string) {
  if (!editedDraft.value || approvalPending.value || deliveryPending.value)
    return
  editedDraft.value[field] = value
  approvalID.value = ''
  approvalLengths.value = undefined
  approvalError.value = ''
}

async function approve() {
  if (
    !preview.value ||
    !editedDraft.value ||
    approvalPending.value ||
    deliveryPending.value ||
    approvalID.value
  )
    return
  approvalPending.value = true
  approvalError.value = ''
  try {
    const result = await approveDraft(
      preview.value.preview_id,
      editedDraft.value,
    )
    approvalID.value = result.approval_id
    approvalLengths.value = result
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

async function sendApproved() {
  const id = approvalID.value
  if (!id || approvalPending.value || deliveryPending.value) return
  deliveryPending.value = true
  approvalError.value = ''
  try {
    deliveryStatus.value = await startDelivery(id)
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
      v-else-if="showApproval && preview && editedDraft"
      :audience="preview"
      :draft="editedDraft"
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
          completedDraft
            ? 'Taslak doğrulandı.'
            : partialDraft
              ? 'Taslak oluşturuluyor. Metin geçici.'
              : ''
        }}
      </p>
      <p v-if="contentError" role="alert">Taslak tamamlanamadı. Tekrar dene.</p>
      <dl v-if="completedDraft || partialDraft">
        <dt>SMS</dt>
        <dd>{{ (completedDraft || partialDraft)?.sms }}</dd>
        <dt>E-posta konusu</dt>
        <dd>{{ (completedDraft || partialDraft)?.email_subject }}</dd>
        <dt>E-posta gövdesi</dt>
        <dd>{{ (completedDraft || partialDraft)?.email_body }}</dd>
      </dl>
      <button v-if="completedDraft" type="button" @click="openApproval">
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
      <dl>
        <dt>Segment</dt>
        <dd>
          {{ describeSegment(preview.segment) }}
        </dd>
        <dt>Eşleşen kişi sayısı</dt>
        <dd>{{ preview.match_count }}</dd>
      </dl>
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
