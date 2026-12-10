<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  getDelivery,
  type DeliveryStatus,
  type JobCounts,
} from '../api/delivery'

const states: [keyof JobCounts, string][] = [
  ['queued', 'Kuyrukta'],
  ['processing', 'İşleniyor'],
  ['retrying', 'Yeniden deneme bekliyor'],
  ['sent', 'Gönderildi'],
  ['failed', 'Başarısız'],
  ['uncertain', 'Sonucu belirsiz'],
  ['skipped', 'Atlandı'],
]

const props = defineProps<{ initialStatus: DeliveryStatus }>()
const emit = defineEmits<{ back: [] }>()
const heading = ref<HTMLHeadingElement>()
const status = ref(props.initialStatus)
const error = ref(false)
const polling = ref(false)
const pending = computed(
  () => status.value.queued + status.value.processing + status.value.retrying,
)
const empty = computed(
  () =>
    pending.value +
      status.value.sent +
      status.value.failed +
      status.value.uncertain +
      status.value.skipped ===
    0,
)
const plan = computed(() =>
  status.value.scheduled_at ? new Date(status.value.scheduled_at) : undefined,
)
const localPlanFormat = new Intl.DateTimeFormat('tr-TR', {
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})
const timeZone = localPlanFormat.resolvedOptions().timeZone
const now = ref(Date.now())
const scheduled = computed(
  () => pending.value > 0 && plan.value && plan.value.getTime() > now.value,
)
const controller = new AbortController()
let timer: ReturnType<typeof setTimeout> | undefined

function schedulePoll() {
  if (pending.value > 0) timer = setTimeout(poll, 300)
}

async function poll() {
  if (polling.value || controller.signal.aborted) return
  now.value = Date.now()
  polling.value = true
  try {
    const current = await getDelivery(
      status.value.delivery_id,
      controller.signal,
    )
    if (controller.signal.aborted) return
    status.value = current
    error.value = false
    schedulePoll()
  } catch {
    if (!controller.signal.aborted) error.value = true
  } finally {
    polling.value = false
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
    <p v-if="plan">
      Planlanan zaman:
      <time :datetime="plan.toISOString()">{{
        localPlanFormat.format(plan)
      }}</time>
      · {{ timeZone }}
      <br />
      <small class="muted"
        >{{ plan.toISOString().slice(0, 16).replace('T', ' ') }} UTC</small
      >
    </p>
    <div role="status">
      <p v-if="scheduled">Zamanlandı</p>
      <template v-for="[state, label] in states" :key="state">
        <p v-if="state === 'queued' || state === 'sent' || status[state]">
          {{ label }}: {{ status[state] }}
        </p>
      </template>
      <table v-if="status.variant_counts" class="variant-delivery">
        <caption>
          Varyant bazında gönderim durumu
        </caption>
        <thead>
          <tr>
            <th scope="col">Durum</th>
            <th scope="col">A</th>
            <th scope="col">B</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="[state, label] in states" :key="state">
            <th scope="row">{{ label }}</th>
            <td>{{ status.variant_counts.A[state] }}</td>
            <td>{{ status.variant_counts.B[state] }}</td>
          </tr>
        </tbody>
      </table>
      <p v-if="empty">Bu kampanya için gönderime uygun alıcı yok.</p>
    </div>
    <p aria-live="polite">
      <template v-if="pending > 0 && status.worker_stalled">
        Gönderim durdu. Sunucu loglarını kontrol et.
      </template>
    </p>
    <p v-if="error" role="alert">
      Gönderim durumu güncellenemedi. Son bilinen sayaçlar gösteriliyor.
    </p>
    <button v-if="error" type="button" :disabled="polling" @click="retry">
      Durumu tekrar al
    </button>
    <button type="button" @click="emit('back')">Geri</button>
  </section>
</template>
