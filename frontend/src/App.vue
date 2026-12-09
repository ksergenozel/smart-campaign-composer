<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { deleteDraft, type CampaignSummary } from './api/campaigns'
import CampaignEditor from './CampaignEditor.vue'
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

const deleteTarget = ref<CampaignSummary>()
const deleteDialog = ref<HTMLDialogElement>()
const deleting = ref(false)
const deleteError = ref('')
const campaignsHeading = ref<HTMLHeadingElement>()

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
      <span class="brand">Smart Campaign Composer</span>
      <span
        class="mode"
        role="status"
        :class="{ live: mode === 'claude', inactive: mode === 'demo' }"
      >
        <span v-if="mode" class="mode-dot" aria-hidden="true"></span>
        {{
          mode === 'claude'
            ? 'Claude aktif'
            : mode === 'demo'
              ? 'Claude devre dışı'
              : 'Üretim modu okunuyor'
        }}
      </span>
    </div>
  </header>
  <main class="app-shell">
    <p v-if="loading" role="status">Kampanyalar yükleniyor…</p>
    <div v-else-if="error" class="panel">
      <p role="alert">{{ error }}</p>
      <button type="button" @click="readPath">Tekrar dene</button>
      <button type="button" class="secondary" @click="open()">
        Kampanyalara dön
      </button>
    </div>
    <CampaignEditor
      v-else-if="campaign"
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
            Kampanya hazırla, taslağına dön ve sahte gönderimleri takip et.
          </p>
        </div>
        <button type="button" @click="create">+ Yeni kampanya</button>
      </div>
      <ul v-if="campaigns.length" class="campaign-list">
        <li
          v-for="item in campaigns"
          :key="item.id"
          class="panel campaign-item"
        >
          <div>
            <h2>{{ item.title || 'Adsız kampanya' }}</h2>
            <span
              class="chip"
              :class="{
                'campaign-confirmed': item.approval_id || item.delivery_id,
              }"
            >
              {{
                item.delivery_id
                  ? 'Gönderim başlatıldı'
                  : item.approval_id
                    ? 'Onaylandı'
                    : 'Taslak'
              }}
            </span>
            <p>
              Adım {{ steps.indexOf(item.step) + 1 }}/{{ steps.length }} ·
              {{ stepLabels[item.step] }}
            </p>
            <dl class="campaign-dates muted">
              <div>
                <dt>Oluşturuldu</dt>
                <dd>
                  <time v-if="item.created_at" :datetime="item.created_at">{{
                    new Date(item.created_at).toLocaleString('tr-TR')
                  }}</time><span v-else>Kayıt yok</span>
                </dd>
              </div>
              <div>
                <dt>Son güncelleme</dt>
                <dd>
                  <time :datetime="item.updated_at">{{
                    new Date(item.updated_at).toLocaleString('tr-TR')
                  }}</time>
                </dd>
              </div>
            </dl>
          </div>
          <div class="campaign-actions">
            <a
              class="campaign-open"
              :href="`/kampanyalar/${item.id}`"
              @click.prevent="open(item.id)"
              >{{ item.delivery_id ? 'Gönderimi izle' : 'Devam et' }}</a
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
      <h2 id="delete-campaign-heading">Taslağı sil</h2>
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
