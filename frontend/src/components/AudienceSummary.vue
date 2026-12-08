<script setup lang="ts">
import { describeSegment, type AudiencePreview } from '../api/audience'
import { languageLabel } from '../languages'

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
  <table v-if="audience.language_counts.length">
    <caption>
      Tercih edilen dile göre kanal uygunluğu
    </caption>
    <thead>
      <tr>
        <th scope="col">Dil</th>
        <th scope="col">SMS</th>
        <th scope="col">E-posta</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="group in audience.language_counts" :key="group.language ?? ''">
        <th scope="row">{{ languageLabel(group.language) }}</th>
        <td>{{ group.sms_eligible_count }}</td>
        <td>{{ group.email_eligible_count }}</td>
      </tr>
    </tbody>
  </table>
  <p>
    Bir kişi iki kanalda sayılabilir. Sayılar önizleme anına aittir. Gönderim
    başlarken dil, izin ve iletişim bilgileri yeniden kontrol edilir.
  </p>
</template>
