import { LLMFailure } from './llm'
import type { Channel } from '../channels'

export type LanguageCount = {
  language: string | null
  match_count: number
  sms_eligible_count: number
  email_eligible_count: number
}

export type AudiencePreview = {
  preview_id: string
  segment: {
    conditions: (
      | { field: 'city'; op: 'eq' | 'in'; values: string[] }
      | {
          event: 'cart_add' | 'purchase'
          op: 'exists' | 'not_exists'
          window: { type: 'last_days'; days: number }
        }
    )[]
  }
  match_count: number
  sms_eligible_count: number
  email_eligible_count: number
  language_counts: LanguageCount[]
  source?: 'demo'
  requested_channels?: Channel[]
}

export function describeSegment(segment: AudiencePreview['segment']): string[] {
  return segment.conditions.map((condition) => {
    if ('field' in condition) return `Şehir: ${condition.values.join(' veya ')}`
    const event =
      condition.event === 'cart_add' ? 'Sepete ekleme' : 'Satın alma'
    return `${event} ${condition.op === 'exists' ? 'var' : 'yok'} · Son ${condition.window.days} gün`
  })
}

export async function previewAudience(
  brief: string,
  signal?: AbortSignal,
): Promise<AudiencePreview> {
  const response = await fetch('/api/audience/preview', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ brief }),
    signal,
  })
  if (response.status === 422)
    throw new Error(
      'Bu brief desteklenmiyor veya belirsiz. Hedef kitleyi daha açık yaz.',
    )
  if (response.status === 502 || response.status === 503) {
    const failure = await response.json().catch(() => null)
    const llm = LLMFailure.fromCode(failure?.code)
    if (llm) throw llm
    if (failure?.code === 'audience_repair_exhausted')
      throw new Error(
        'Geçerli bir hedef kitle oluşturamadık. Kampanya isteğin korundu.',
      )
  }
  if (!response.ok)
    throw new Error('Kitle önizlemesi oluşturulamadı. Tekrar dene.')
  return response.json()
}
