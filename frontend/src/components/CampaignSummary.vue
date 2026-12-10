<script setup lang="ts">
import { computed } from 'vue'
import type { AudiencePreview } from '../api/audience'
import { draftKey, type Draft, type DraftTarget } from '../api/drafts'
import { channelOptions, type Channel } from '../channels'
import { languageLabel, type Routing } from '../languages'
import AudienceSummary from './AudienceSummary.vue'
import SampleText from './SampleText.vue'

// Read-only record of what was approved, so a finished campaign can still be reviewed.
const props = defineProps<{
  brief: string
  audience?: AudiencePreview
  routing: Routing
  channels: Channel[]
  targets: DraftTarget[]
  drafts?: Record<string, Draft>
}>()

const sampleRecipient = { firstName: 'Ahmet', lastName: 'Yılmaz' }
const channelNames = computed(() =>
  channelOptions
    .filter(({ id }) => props.channels.includes(id))
    .map(({ label }) => label)
    .join(', '),
)
const fallback = computed(() =>
  props.routing.remaining === 'fallback' && props.routing.fallback_language
    ? languageLabel(props.routing.fallback_language)
    : '',
)
</script>

<template>
  <section
    class="panel campaign-summary"
    aria-labelledby="campaign-summary-heading"
  >
    <h2 id="campaign-summary-heading">Kampanya Özeti</h2>
    <p class="muted">Brief, kitle, gönderim ayarları ve onaylanan metinler.</p>
    <div class="step-section">
      <h3>Brief</h3>
      <p class="summary-brief">{{ brief || 'Brief kaydı yok.' }}</p>
    </div>
    <div v-if="audience" class="step-section">
      <AudienceSummary :audience="audience" />
    </div>
    <div class="step-section">
      <h3>Gönderim Ayarları</h3>
      <dl class="summary-settings">
        <div>
          <dt>Kanallar</dt>
          <dd>{{ channelNames }}</dd>
        </div>
        <div>
          <dt>Kendi dilinde</dt>
          <dd>
            {{
              routing.direct_languages.map(languageLabel).join(', ') || 'Yok'
            }}
          </dd>
        </div>
        <div>
          <dt>Seçilmeyen gruplar</dt>
          <dd>{{ fallback ? `Yedek dil: ${fallback}` : 'Gönderilmedi' }}</dd>
        </div>
      </dl>
    </div>
    <div v-if="drafts" class="step-section">
      <h3>Onaylanan Metinler</h3>
      <div class="draft-grid">
        <section
          v-for="target in targets"
          :key="draftKey(target)"
          class="draft-card"
          :class="target.variant && `variant-${target.variant.toLowerCase()}`"
          :lang="target.language"
        >
          <div class="draft-card-heading" lang="tr">
            <h4>
              <span v-if="target.variant" class="variant-badge">{{
                target.variant
              }}</span>
              {{ languageLabel(target.language) }}
            </h4>
          </div>
          <div v-if="drafts[draftKey(target)]" class="draft-channels">
            <section v-if="channels.includes('sms')" class="draft-channel">
              <h5 class="draft-channel-title" lang="tr">SMS</h5>
              <p class="draft-text">
                <SampleText
                  :text="drafts[draftKey(target)].sms"
                  v-bind="sampleRecipient"
                />
              </p>
            </section>
            <section v-if="channels.includes('email')" class="draft-channel">
              <h5 class="draft-channel-title" lang="tr">E-posta</h5>
              <dl>
                <dt lang="tr">Konu</dt>
                <dd>
                  <SampleText
                    :text="drafts[draftKey(target)].email_subject"
                    v-bind="sampleRecipient"
                  />
                </dd>
                <dt lang="tr">Gövde</dt>
                <dd>
                  <SampleText
                    :text="drafts[draftKey(target)].email_body"
                    v-bind="sampleRecipient"
                  />
                </dd>
              </dl>
            </section>
          </div>
        </section>
      </div>
      <p class="muted hint">
        Örnek alıcı: {{ sampleRecipient.firstName }}
        {{ sampleRecipient.lastName }}. Her alıcıya kendi adıyla gönderildi.
      </p>
    </div>
  </section>
</template>
