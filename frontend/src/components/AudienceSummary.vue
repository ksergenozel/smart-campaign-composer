<script setup lang="ts">
import { describeSegment, type AudiencePreview } from '../api/audience'

defineProps<{ audience: AudiencePreview }>()
</script>

<template>
  <p v-if="audience.source === 'demo'" class="notice">
    Anahtarsız demo · Bu örnek segmentin sonuçları sahte kullanıcı verisinden
    hesaplandı.
  </p>
  <h3>Segment koşulları</h3>
  <ul class="chips" aria-label="Birlikte uygulanan segment koşulları">
    <li
      v-for="(condition, i) in describeSegment(audience.segment)"
      :key="i"
      class="chip"
    >
      {{ condition }}
    </li>
  </ul>
  <dl class="audience-counts">
    <div>
      <dt>Eşleşen kişi</dt>
      <dd>{{ audience.match_count }}</dd>
    </div>
    <div>
      <dt>SMS’e uygun</dt>
      <dd>{{ audience.sms_eligible_count }}</dd>
    </div>
    <div>
      <dt>E-postaya uygun</dt>
      <dd>{{ audience.email_eligible_count }}</dd>
    </div>
  </dl>
  <p>
    Bir kişi iki kanalda sayılabilir. Sayılar önizleme anına aittir. Gönderim
    başlarken dil, izin ve iletişim bilgileri yeniden kontrol edilir.
  </p>
</template>
