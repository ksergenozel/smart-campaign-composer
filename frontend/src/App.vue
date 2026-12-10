<script setup lang="ts">
import { nextTick, ref } from 'vue'
import {
  deleteDraft,
  type CampaignStatus,
  type CampaignSummary,
} from './api/campaigns'
import CampaignEditor from './CampaignEditor.vue'
import DateTimeStamp from './components/DateTimeStamp.vue'
import { stepLabels, useWorkspace } from './workspace'
import { steps } from './api/campaigns'

const {
  campaign,
  campaigns,
  mode,
  loading,
  error,
  requestedStep,
  open,
  create,
  readPath,
} = useWorkspace()

const statusLabels: Record<CampaignStatus, string> = {
  draft: 'Taslak',
  approved: 'Onaylandı',
  scheduled: 'Zamanlandı',
  sending: 'Gönderiliyor',
  completed: 'Tamamlandı',
  completed_with_issues: 'Sorunlarla Tamamlandı',
}

const deleteTarget = ref<CampaignSummary>()
const deleteDialog = ref<HTMLDialogElement>()
const deleting = ref(false)
const deleteError = ref('')
const campaignsHeading = ref<HTMLHeadingElement>()
const editor = ref<InstanceType<typeof CampaignEditor>>()

function goHome() {
  if (editor.value) void editor.value.leave()
  else open()
}

async function confirmDelete(item: CampaignSummary) {
  deleteTarget.value = item
  deleteError.value = ''
  await nextTick()
  deleteDialog.value?.showModal()
}

async function removeDraft() {
  const item = deleteTarget.value
  if (!item || deleting.value) return
  deleting.value = true
  deleteError.value = ''
  try {
    await deleteDraft(item)
    deleteDialog.value?.close()
    await readPath()
    await nextTick()
    campaignsHeading.value?.focus()
  } catch (cause) {
    deleteError.value =
      cause instanceof Error ? cause.message : 'Taslak silinemedi.'
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <header class="app-header">
    <div class="app-shell app-bar">
      <a class="brand" href="/" @click.prevent="goHome"
        >Smart Campaign Composer</a
      >
      <span
        class="mode"
        role="status"
        :class="{ live: mode === 'claude', inactive: mode === 'demo' }"
      >
        <span v-if="mode" class="mode-dot" aria-hidden="true"></span>
        {{
          mode === 'claude'
            ? 'Claude: Aktif'
            : mode === 'demo'
              ? 'Claude: Devre Dışı'
              : 'Claude: Okunuyor'
        }}
      </span>
    </div>
  </header>
  <main class="app-shell">
    <p v-if="loading" role="status">Kampanyalar yükleniyor…</p>
    <div v-else-if="error" class="panel">
      <p role="alert">{{ error }}</p>
      <div class="form-actions">
        <button type="button" @click="readPath">Tekrar Dene</button>
        <button type="button" class="secondary" @click="open()">
          Kampanyalara Dön
        </button>
      </div>
    </div>
    <CampaignEditor
      v-else-if="campaign"
      ref="editor"
      :key="campaign.id"
      :initial="campaign"
      :requested-step="requestedStep"
      :mode="mode"
      @list="open()"
      @reload="readPath"
    />
    <section v-else aria-labelledby="campaigns-heading">
      <div class="section-title">
        <div>
          <h1 id="campaigns-heading" ref="campaignsHeading" tabindex="-1">
            Kampanyalar
          </h1>
          <p class="muted">
            Kampanyalarını oluştur, onayla ve gönderim sonuçlarını takip et.
          </p>
        </div>
        <button type="button" @click="create">+ Yeni Kampanya</button>
      </div>
      <ul v-if="campaigns.length" class="campaign-list">
        <li
          v-for="item in campaigns"
          :key="item.id"
          class="panel campaign-item"
        >
          <div>
            <h2>{{ item.title || 'Adsız Kampanya' }}</h2>
            <div class="campaign-meta">
              <span class="chip" :class="`status-${item.status}`">
                {{ statusLabels[item.status] }}
              </span>
              <!-- Only drafts need the step; later states already say where the campaign is. -->
              <span v-if="item.status === 'draft'" class="muted">
                Adım {{ steps.indexOf(item.step) + 1 }}/{{ steps.length }} ·
                {{ stepLabels[item.step] }}
              </span>
            </div>
            <dl class="campaign-dates muted">
              <div>
                <dt>Oluşturuldu</dt>
                <dd>
                  <DateTimeStamp
                    v-if="item.created_at"
                    :value="item.created_at"
                  /><span v-else>Kayıt yok</span>
                </dd>
              </div>
              <div>
                <dt>Son güncelleme</dt>
                <dd>
                  <DateTimeStamp :value="item.updated_at" />
                </dd>
              </div>
            </dl>
          </div>
          <div class="campaign-actions">
            <a
              class="campaign-open"
              :href="`/kampanyalar/${item.id}`"
              @click.prevent="open(item.id)"
              >{{ item.delivery_id ? 'Gönderimi İzle' : 'Devam Et' }}</a
            >
            <button
              v-if="!item.approval_id && !item.delivery_id"
              type="button"
              class="secondary danger"
              @click="confirmDelete(item)"
            >
              Sil
            </button>
          </div>
        </li>
      </ul>
      <p v-else class="panel">
        Henüz kampanya yok. Yeni bir kampanya oluşturarak başla.
      </p>
    </section>
    <dialog
      ref="deleteDialog"
      aria-labelledby="delete-campaign-heading"
      aria-describedby="delete-campaign-description"
      @cancel="deleting && $event.preventDefault()"
      @close="deleteTarget = undefined"
    >
      <h2 id="delete-campaign-heading">Taslağı Sil</h2>
      <p id="delete-campaign-description">
        “{{ deleteTarget?.title || 'Adsız kampanya' }}” silinsin mi? Bu işlem
        geri alınamaz.
      </p>
      <p v-if="deleteError" role="alert">{{ deleteError }}</p>
      <div class="campaign-actions">
        <button
          type="button"
          class="secondary"
          autofocus
          :disabled="deleting"
          @click="deleteDialog?.close()"
        >
          Vazgeç
        </button>
        <button
          type="button"
          class="danger"
          :disabled="deleting"
          @click="removeDraft"
        >
          {{ deleting ? 'Siliniyor…' : 'Sil' }}
        </button>
      </div>
    </dialog>
  </main>
</template>
