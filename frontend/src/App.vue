<script setup lang="ts">
import { ref } from 'vue'
import { generateDraft, type Draft } from './api/drafts'

const brief = ref('')
const draft = ref<Draft>()
const error = ref('')
const pending = ref(false)

async function submit() {
  draft.value = undefined
  error.value = ''
  if (!brief.value.trim()) {
    error.value = 'Kampanya isteğini yaz.'
    return
  }
  pending.value = true
  try {
    draft.value = await generateDraft(brief.value.trim())
  } catch {
    error.value = 'Taslak oluşturulamadı. Tekrar dene.'
  } finally {
    pending.value = false
  }
}
</script>

<template>
  <main>
    <header>
      <p class="eyebrow">Demo · Sahte dil modeli</p>
      <h1>Smart Campaign Composer</h1>
      <p>Kampanya isteğinden SMS ve e-posta taslağı oluştur. Gerçek mesaj gönderilmez.</p>
    </header>
    <form @submit.prevent="submit">
      <label for="brief">Kampanya isteği</label>
      <textarea id="brief" v-model="brief" rows="5" :disabled="pending" />
      <button type="submit" :disabled="pending">{{ pending ? 'Oluşturuluyor…' : 'Taslak oluştur' }}</button>
      <p v-if="error" role="alert">{{ error }}</p>
    </form>
    <section aria-live="polite" aria-label="Taslak sonucu">
      <template v-if="draft">
        <h2>Taslak</h2>
        <dl>
          <dt>SMS</dt><dd>{{ draft.sms }}</dd>
          <dt>E-posta konusu</dt><dd>{{ draft.email_subject }}</dd>
          <dt>E-posta gövdesi</dt><dd>{{ draft.email_body }}</dd>
        </dl>
      </template>
    </section>
  </main>
</template>
