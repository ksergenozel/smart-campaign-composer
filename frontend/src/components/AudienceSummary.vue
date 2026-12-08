<script setup lang="ts">
import { describeSegment, type AudiencePreview } from '../api/audience'
import { languageLabel } from '../languages'

defineProps<{ audience: AudiencePreview }>()
</script>

<template>
  <dl>
    <dt>Segment</dt>
    <dd>{{ describeSegment(audience.segment) }}</dd>
    <dt>Eşleşen kişi sayısı</dt>
    <dd>{{ audience.match_count }}</dd>
    <dt>SMS’e uygun kişi sayısı</dt>
    <dd>{{ audience.sms_eligible_count }}</dd>
    <dt>E-postaya uygun kişi sayısı</dt>
    <dd>{{ audience.email_eligible_count }}</dd>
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
    Sayılar önizleme anına aittir. Gönderim başlarken dil, izin ve iletişim
    bilgileri yeniden kontrol edilir.
  </p>
</template>
