<script setup lang="ts">
import { describeSegment, type AudiencePreview } from '../api/audience'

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
  <p>
    Sayılar önizleme anına aittir. Gönderim başlarken izin ve iletişim bilgileri
    yeniden kontrol edilir.
  </p>
</template>
