<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { getDelivery, type DeliveryStatus } from '../api/delivery'

const props = defineProps<{ initialStatus: DeliveryStatus }>()
const emit = defineEmits<{ back: [] }>()
const heading = ref<HTMLHeadingElement>()
const status = ref(props.initialStatus)
const error = ref(false)
const controller = new AbortController()
let timer: ReturnType<typeof setTimeout> | undefined

function schedulePoll() {
  if (status.value.queued > 0) timer = setTimeout(poll, 300)
}

async function poll() {
  error.value = false
  try {
    status.value = await getDelivery(
      status.value.delivery_id,
      controller.signal,
    )
    if (!controller.signal.aborted) schedulePoll()
  } catch {
    if (!controller.signal.aborted) error.value = true
  }
}

async function retry() {
  heading.value?.focus()
  await poll()
}

onMounted(() => {
  heading.value?.focus()
  schedulePoll()
})
onUnmounted(() => {
  clearTimeout(timer)
  controller.abort()
})
</script>

<template>
  <section aria-labelledby="delivery-heading">
    <p>Adım 5 / 5</p>
    <h2 id="delivery-heading" ref="heading" tabindex="-1">Gönderim</h2>
    <p>Bu bir sahte gönderimdir. Gerçek mesaj gönderilmez.</p>
    <div role="status">
      <p>Kuyrukta: {{ status.queued }}</p>
      <p>Gönderildi: {{ status.sent }}</p>
      <p v-if="status.failed">Başarısız: {{ status.failed }}</p>
      <p v-if="status.skipped">Atlandı: {{ status.skipped }}</p>
      <p
        v-if="
          !status.queued && !status.sent && !status.failed && !status.skipped
        "
      >
        Bu kampanya için gönderime uygun alıcı yok.
      </p>
    </div>
    <p v-if="error" role="alert">Gönderim durumu alınamadı.</p>
    <button v-if="error" type="button" @click="retry">Tekrar dene</button>
    <button type="button" @click="emit('back')">Geri</button>
  </section>
</template>
