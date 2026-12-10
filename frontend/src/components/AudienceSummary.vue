<script setup lang="ts">
import { computed } from 'vue'
import { describeSegment, type AudiencePreview } from '../api/audience'

const props = defineProps<{ audience: AudiencePreview }>()
const conditions = computed(() => describeSegment(props.audience.segment))
const kindLabels = { city: '', include: 'Dahil', exclude: 'Hariç' }
</script>

<template>
  <p v-if="audience.source === 'demo'" class="notice">
    Anahtarsız demo · Bu örnek segmentin sonuçları sahte kullanıcı verisinden
    hesaplandı.
  </p>
  <h3>Segment Koşulları</h3>
  <p class="muted hint">
    {{
      conditions.length > 1
        ? `${conditions.length} koşulun hepsini sağlayan kişiler seçilir.`
        : 'Bu koşulu sağlayan kişiler seçilir.'
    }}
  </p>
  <div class="segment-rules-frame">
    <ol class="segment-rules" aria-label="Birlikte uygulanan segment koşulları">
      <li
        v-for="(condition, i) in conditions"
        :key="i"
        class="segment-rule"
        :class="`rule-${condition.kind}`"
      >
        <span v-if="i > 0" class="rule-and">VE</span>
        <span class="rule-index" aria-hidden="true">{{ i + 1 }}</span>
        <div>
          <p class="rule-title">
            {{ condition.title }}
            <span v-if="kindLabels[condition.kind]" class="rule-kind">{{
              kindLabels[condition.kind]
            }}</span>
          </p>
          <p class="rule-value">{{ condition.value }}</p>
          <p class="rule-detail muted">{{ condition.detail }}</p>
        </div>
      </li>
    </ol>
  </div>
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
  <p class="muted hint">
    Bir kişi iki kanalda sayılabilir. Sayılar önizleme anına aittir. Gönderim
    başlarken dil, izin ve iletişim bilgileri yeniden kontrol edilir.
  </p>
</template>
