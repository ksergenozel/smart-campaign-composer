<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { previewAudience, type AudiencePreview } from './api/audience'

const brief = ref('')
const preview = ref<AudiencePreview>()
const briefInput = ref<HTMLTextAreaElement>()
const audienceHeading = ref<HTMLHeadingElement>()
const error = ref('')
const pending = ref(false)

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
    preview.value = await previewAudience(brief.value.trim())
  } catch {
    error.value = 'Kitle önizlemesi oluşturulamadı. Tekrar dene.'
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
</script>

<template>
  <main>
    <header>
      <p class="eyebrow">Demo · Sahte dil modeli</p>
      <h1>Smart Campaign Composer</h1>
      <p>Kampanya isteğinden hedef kitleyi önizle. Gerçek mesaj gönderilmez.</p>
    </header>
    <section v-if="preview" aria-labelledby="audience-heading">
      <p>Adım 2 / 5</p>
      <h2 id="audience-heading" ref="audienceHeading" tabindex="-1">Kitle</h2>
      <dl>
        <dt>Segment</dt>
        <dd>{{ preview.segment.city }} · Son {{ preview.segment.lookback_days }} günde sepete ekleyip satın almayanlar</dd>
        <dt>Eşleşen kişi sayısı</dt><dd>{{ preview.match_count }}</dd>
      </dl>
      <button type="button" @click="goBack">Geri</button>
    </section>
    <section v-else aria-labelledby="brief-heading">
      <p>Adım 1 / 5</p>
      <h2 id="brief-heading">Kampanya isteği</h2>
      <form @submit.prevent="submit">
        <label for="brief">Kampanya isteği</label>
        <textarea id="brief" ref="briefInput" v-model="brief" rows="5" :readonly="pending" />
        <button type="submit" :aria-disabled="pending">{{ pending ? 'Kitle aranıyor…' : 'Kitleyi bul' }}</button>
        <p v-if="error" role="alert">{{ error }}</p>
      </form>
    </section>
  </main>
</template>
