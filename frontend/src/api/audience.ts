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

export type BriefExample = {
  id: string
  title: string
  summary: string
  brief: string
}

export async function listBriefExamples(): Promise<BriefExample[]> {
  const response = await fetch('/api/audience/examples')
  if (!response.ok) return []
  const result = await response.json()
  return result.examples ?? []
}

export type SegmentCondition = {
  kind: 'city' | 'include' | 'exclude'
  title: string
  value: string
  detail: string
}

export function describeSegment(
  segment: AudiencePreview['segment'],
): SegmentCondition[] {
  return segment.conditions.map((condition) => {
    if ('field' in condition) {
      const value = condition.values.join(' veya ')
      return {
        kind: 'city',
        title: 'Konum',
        value,
        detail:
          condition.values.length > 1
            ? 'Kayıtlı şehri bu listedeki kişiler'
            : `Kayıtlı şehri ${value} olanlar`,
      }
    }
    const cart = condition.event === 'cart_add'
    const exists = condition.op === 'exists'
    const days = condition.window.days
    return {
      kind: exists ? 'include' : 'exclude',
      title: cart ? 'Sepete ekleme' : 'Satın alma',
      value: `Son ${days} günde ${exists ? 'var' : 'yok'}`,
      detail: exists
        ? `Bu sürede en az bir kez ${cart ? 'sepete ürün ekleyenler' : 'satın alma yapanlar'}`
        : `Bu sürede ${cart ? 'sepete ürün ekleyenler' : 'satın alma yapanlar'} dışarıda kalır`,
    }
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
