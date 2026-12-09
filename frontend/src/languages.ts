import type { LanguageCount } from './api/audience'

export const languages: Record<string, string> = {
  tr: 'Türkçe',
  en: 'İngilizce',
  fr: 'Fransızca',
  it: 'İtalyanca',
  de: 'Almanca',
}

export type Routing = {
  direct_languages: string[]
  remaining: '' | 'skip' | 'fallback'
  fallback_language?: string
  include_unknown: boolean
}

export function languageLabel(code: string | null): string {
  return code === null ? 'Dili bilinmeyen' : (languages[code] ?? code)
}

export function generationTargets(routing: Routing): string[] {
  const fallback =
    routing.remaining === 'fallback' ? routing.fallback_language : undefined
  return [
    ...new Set([...routing.direct_languages, ...(fallback ? [fallback] : [])]),
  ]
}

export function channelEligible(group: LanguageCount): boolean {
  return group.sms_eligible_count > 0 || group.email_eligible_count > 0
}

export function routedChannelCounts(
  groups: (LanguageCount & { target_language: string | null })[],
) {
  const counts = {
    included: { sms: 0, email: 0 },
    excluded: { sms: 0, email: 0 },
  }
  for (const group of groups) {
    const total =
      group.target_language === null ? counts.excluded : counts.included
    total.sms += group.sms_eligible_count
    total.email += group.email_eligible_count
  }
  return counts
}

export function deliveryLanguage(
  language: string | null,
  routing: Routing,
): string | null {
  if (language && routing.direct_languages.includes(language)) return language
  if (!language && !routing.include_unknown) return null
  return routing.remaining === 'fallback'
    ? (routing.fallback_language ?? null)
    : null
}
