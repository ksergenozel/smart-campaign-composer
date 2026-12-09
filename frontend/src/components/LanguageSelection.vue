<script setup lang="ts">
import { computed } from 'vue'
import type { LanguageCount } from '../api/audience'
import {
  deliveryLanguage,
  languageLabel,
  languages,
  routedChannelCounts,
  type Routing,
} from '../languages'

const props = defineProps<{ groups: LanguageCount[]; routing: Routing }>()
const emit = defineEmits<{ change: [routing: Routing] }>()
const directChoices = computed(() =>
  props.groups
    .map((group) => group.language)
    .filter(
      (language): language is string =>
        language !== null && Object.hasOwn(languages, language),
    ),
)
const singleDirect = computed(
  () => props.groups.length === 1 && directChoices.value.length === 1,
)
const hasRemaining = computed(() =>
  props.groups.some(
    ({ language }) =>
      language && !props.routing.direct_languages.includes(language),
  ),
)
const hasUnknown = computed(() =>
  props.groups.some(({ language }) => language === null),
)

const counts = computed(() =>
  routedChannelCounts(
    props.groups.map((group) => ({
      ...group,
      target_language: deliveryLanguage(group.language, props.routing),
    })),
  ),
)

function changeDirect(code: string, event: Event) {
  const selected = (event.currentTarget as HTMLInputElement).checked
  const direct = props.routing.direct_languages.filter(
    (language) => language !== code,
  )
  if (selected) direct.push(code)
  emit('change', { ...props.routing, direct_languages: direct })
}

function changeRemaining(event: Event) {
  const remaining = (event.currentTarget as HTMLSelectElement)
    .value as Routing['remaining']
  emit('change', {
    ...props.routing,
    remaining,
    fallback_language: undefined,
    include_unknown: false,
  })
}
</script>

<template>
  <p v-if="singleDirect">
    <strong>Gönderim dili:</strong> {{ languageLabel(directChoices[0]) }}
  </p>
  <fieldset v-else-if="directChoices.length">
    <legend>Kendi dilinde gönderilecek gruplar</legend>
    <label v-for="code in directChoices" :key="code" :for="`language-${code}`">
      <input
        :id="`language-${code}`"
        type="checkbox"
        :checked="routing.direct_languages.includes(code)"
        @change="changeDirect(code, $event)"
      />
      {{ languageLabel(code) }}
    </label>
  </fieldset>
  <template v-if="hasRemaining || hasUnknown || routing.remaining">
    <label for="remaining-languages">Seçilmeyen diller</label>
    <select
      id="remaining-languages"
      :value="routing.remaining"
      @change="changeRemaining"
    >
      <option value="">Karar seç</option>
      <option value="skip">Gönderme</option>
      <option value="fallback">Yedek dilde gönder</option>
    </select>
    <p v-if="hasUnknown">
      Dili bilinmeyen alıcılar varsayılan olarak kapsam dışıdır.
    </p>
    <template v-if="routing.remaining === 'fallback'">
      <label for="fallback-language">Yedek dil</label>
      <select
        id="fallback-language"
        :value="routing.fallback_language ?? ''"
        @change="
          emit('change', {
            ...routing,
            fallback_language: ($event.currentTarget as HTMLSelectElement)
              .value,
          })
        "
      >
        <option value="">Yedek dil seç</option>
        <option v-for="(label, code) in languages" :key="code" :value="code">
          {{ label }}
        </option>
      </select>
      <label v-if="hasUnknown" for="include-unknown">
        <input
          id="include-unknown"
          type="checkbox"
          :checked="routing.include_unknown"
          @change="
            emit('change', {
              ...routing,
              include_unknown: ($event.currentTarget as HTMLInputElement)
                .checked,
            })
          "
        />
        Dili bilinmeyen alıcıları yedek dile dahil et
      </label>
    </template>
  </template>
  <dl
    v-if="groups.length"
    class="audience-counts"
    aria-label="Dil seçimine göre gönderim"
    aria-live="polite"
  >
    <div>
      <dt>Gönderime dahil</dt>
      <dd>
        {{ counts.included.sms }} SMS · {{ counts.included.email }} e-posta
      </dd>
    </div>
    <div>
      <dt>Gönderim dışında</dt>
      <dd>
        {{ counts.excluded.sms }} SMS · {{ counts.excluded.email }} e-posta
      </dd>
    </div>
  </dl>
</template>
