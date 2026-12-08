<script setup lang="ts">
import CampaignEditor from './CampaignEditor.vue'
import { stepLabels, useWorkspace } from './workspace'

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
</script>

<template>
  <header class="app-header">
    <div class="app-shell app-bar">
      <span class="brand">Smart Campaign Composer</span>
      <span class="mode" :class="{ live: mode === 'claude' }">{{
        mode === 'claude'
          ? 'Claude yapılandırıldı'
          : mode === 'demo'
            ? 'Anahtarsız demo'
            : 'Üretim modu okunuyor'
      }}</span>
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
          <p class="eyebrow">Çalışma alanı</p>
          <h1 id="campaigns-heading">Kampanyalar</h1>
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
            <strong>{{ item.title || 'Adsız kampanya' }}</strong>
            <p class="muted">
              {{
                item.delivery_id
                  ? 'Gönderim'
                  : item.approval_id
                    ? 'Onaylandı'
                    : 'Taslak'
              }}
              · {{ stepLabels[item.step] }} ·
              {{ new Date(item.updated_at).toLocaleString('tr-TR') }}
            </p>
          </div>
          <a :href="`/kampanyalar/${item.id}`" @click.prevent="open(item.id)">{{
            item.delivery_id ? 'Gönderimi izle' : 'Devam et'
          }}</a>
        </li>
      </ul>
      <p v-else class="panel">
        Henüz kampanya yok. Yeni bir kampanya oluşturarak başla.
      </p>
    </section>
  </main>
</template>
