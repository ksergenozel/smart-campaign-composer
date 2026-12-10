<script setup lang="ts">
import { computed } from 'vue'
import type { LanguageCount } from '../api/audience'
import {
  channelEligible,
  deliveryLanguage,
  generationTargets,
  languageLabel,
  languages,
  routedChannelCounts,
  type Routing,
} from '../languages'

const props = defineProps<{ groups: LanguageCount[]; routing: Routing }>()
const emit = defineEmits<{ change: [routing: Routing] }>()
const known = computed(() =>
  props.groups.filter(({ language }) => language !== null),
)
const unknown = computed(() =>
  props.groups.find(({ language }) => language === null),
)
const hasRemaining = computed(() =>
  known.value.some(
    (group) =>
      channelEligible(group) &&
      !props.routing.direct_languages.includes(group.language ?? ''),
  ),
)
const unknownEligible = computed(
  () => !!unknown.value && channelEligible(unknown.value),
)
const completeDistribution = computed(() =>
  props.groups.every((group) => Number.isInteger(group.match_count)),
)
const counts = computed(() =>
  routedChannelCounts(
    props.groups.map((group) => ({
      ...group,
      target_language: deliveryLanguage(group.language, props.routing),
    })),
  ),
)
const targets = computed(() =>
  generationTargets(props.routing).map(languageLabel).join(', '),
)

function changeDirect(code: string, selected: boolean) {
  const direct = props.routing.direct_languages.filter(
    (language) => language !== code,
  )
  if (selected) direct.push(code)
  const noRemainder =
    !unknownEligible.value &&
    known.value.every(
      (group) =>
        !channelEligible(group) || direct.includes(group.language ?? ''),
    )
  emit(
    'change',
    noRemainder
      ? { direct_languages: direct, remaining: 'skip', include_unknown: false }
      : { ...props.routing, direct_languages: direct },
  )
}

function changeRemaining(remaining: Routing['remaining']) {
  emit('change', {
    ...props.routing,
    remaining,
    fallback_language: undefined,
    include_unknown: false,
  })
}

function destination(group: LanguageCount) {
  if (!channelEligible(group)) return { text: 'Uygun kanal yok', tone: 'off' }
  const target = deliveryLanguage(group.language, props.routing)
  if (target)
    return target === group.language
      ? { text: `${languageLabel(target)} metin`, tone: 'own' }
      : { text: `Yedek: ${languageLabel(target)}`, tone: 'fallback' }
  if (group.language !== null && props.routing.remaining !== 'skip')
    return { text: 'Karar bekliyor', tone: 'pending' }
  return { text: 'Gönderilmeyecek', tone: 'off' }
}
</script>

<template>
  <section v-if="groups.length" aria-labelledby="language-plan-heading">
    <h3 id="language-plan-heading">Gönderim Dillerini Seç</h3>
    <p v-if="completeDistribution">
      <strong>{{ known.length }} farklı tercih dili</strong> ·
      {{ unknown?.match_count ?? 0 }} kişinin dili bilinmiyor.
    </p>
    <p v-else>
      Bu önizlemede kişi bazında dil dağılımı kayıtlı değil. Güncel dağılım için
      kitleyi yeniden bul.
    </p>
    <div
      class="language-table-wrap"
      tabindex="0"
      role="region"
      aria-label="Dil tablosu"
    >
      <table class="language-plan-table">
        <caption>
          Dil Dağılımı ve Gönderim Seçimi
        </caption>
        <thead>
          <tr>
            <th scope="col">Tercih dili</th>
            <th scope="col">Kişi</th>
            <th scope="col">SMS’e uygun</th>
            <th scope="col">E-postaya uygun</th>
            <th scope="col">Gönderim dili</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="group in groups" :key="group.language ?? ''">
            <th scope="row">
              <span class="language-name"
                ><span class="language-code" aria-hidden="true">{{
                  group.language?.toUpperCase() ?? '?'
                }}</span
                >{{ languageLabel(group.language) }}</span
              >
            </th>
            <td>{{ group.match_count ?? '—' }}</td>
            <td>{{ group.sms_eligible_count }}</td>
            <td>{{ group.email_eligible_count }}</td>
            <td>
              <div class="route-cell">
                <label
                  v-if="
                    group.language &&
                    Object.hasOwn(languages, group.language) &&
                    channelEligible(group)
                  "
                  class="option"
                >
                  <input
                    type="checkbox"
                    :aria-label="languageLabel(group.language)"
                    :checked="routing.direct_languages.includes(group.language)"
                    @change="
                      changeDirect(
                        group.language,
                        ($event.currentTarget as HTMLInputElement).checked,
                      )
                    "
                  />
                  Kendi dilinde
                </label>
                <small
                  v-if="
                    group.language &&
                    !Object.hasOwn(languages, group.language) &&
                    channelEligible(group)
                  "
                  class="muted"
                  >Bu dilde üretim yok</small
                >
                <span
                  class="route-badge"
                  :class="`route-${destination(group).tone}`"
                  >{{ destination(group).text }}</span
                >
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <fieldset v-if="hasRemaining || unknownEligible" class="remaining-choice">
      <legend>Seçilmeyen Gruplara Ne Yapalım?</legend>
      <div class="option-list">
        <label class="option"
          ><input
            type="radio"
            name="remaining-languages"
            :checked="routing.remaining === 'skip'"
            @change="changeRemaining('skip')"
          />
          Gönderme</label
        >
        <label class="option"
          ><input
            type="radio"
            name="remaining-languages"
            :checked="routing.remaining === 'fallback'"
            @change="changeRemaining('fallback')"
          />
          Yedek dilde gönder</label
        >
      </div>
      <div v-if="routing.remaining === 'fallback'" class="fallback-options">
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
        <label v-if="unknownEligible" class="option">
          <input
            type="checkbox"
            :disabled="!routing.fallback_language"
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
      </div>
    </fieldset>
  </section>
  <div v-if="groups.length" class="routing-result" aria-live="polite">
    <p>
      <strong>Üretilecek diller:</strong> {{ targets || 'Henüz seçilmedi' }}
    </p>
    <dl class="audience-counts" aria-label="Dil seçimine göre gönderim">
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
  </div>
</template>
