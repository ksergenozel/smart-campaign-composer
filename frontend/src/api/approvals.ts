import type { Routing } from '../languages'
import type { LanguageCount } from './audience'
import type { DraftEntry } from './drafts'

export type LanguageRoute = LanguageCount & { target_language: string | null }

export const routingChanged =
  'Kitle dil dağılımı değişti veya eski onay dil seçimi içermiyor. Kitleyi yeniden bulup tekrar onayla.'

export type RenderedLengths = {
  max_sms_chars: number | null
  max_email_subject_chars: number | null
}

export function personalizationError(code: unknown): string {
  switch (code) {
    case 'missing_name':
      return 'Uygun bir alıcıda kullanılan ad veya soyad eksik. Yer tutucuyu kaldırıp tekrar onayla.'
    case 'length_limit':
      return 'Kişiselleştirilmiş SMS veya e-posta konusu sınırı aşıyor. Metni kısaltıp tekrar onayla.'
    default:
      return 'Kişiselleştirme doğrulanamadı. Metni kontrol et.'
  }
}

export type DraftCheck = RenderedLengths & {
  lengths_by_draft?: Record<string, RenderedLengths>
  error?: string
}
type ApprovalResult = DraftCheck & {
  approval_id: string
  campaign_version?: number
  language_routes?: LanguageRoute[]
}

export function checkDraft(
  previewID: string,
  routing: Routing,
  drafts: DraftEntry[],
  abTest: boolean,
  signal: AbortSignal,
) {
  return requestApproval(
    '/api/approvals/check',
    previewID,
    routing,
    drafts,
    abTest,
    undefined,
    signal,
  )
}

export function approveDraft(
  previewID: string,
  routing: Routing,
  drafts: DraftEntry[],
  abTest: boolean,
  campaign?: { id: string; version: number },
) {
  return requestApproval(
    '/api/approvals',
    previewID,
    routing,
    drafts,
    abTest,
    campaign,
  )
}

async function requestApproval(
  path: '/api/approvals' | '/api/approvals/check',
  previewID: string,
  routing: Routing,
  drafts: DraftEntry[],
  abTest: boolean,
  campaign?: { id: string; version: number },
  signal?: AbortSignal,
): Promise<ApprovalResult> {
  const response = await fetch(path, {
    signal,
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      preview_id: previewID,
      routing,
      drafts,
      ab_test: abTest || undefined,
      campaign_id: campaign?.id,
      campaign_version: campaign?.version,
    }),
  })
  if (response.status === 404)
    throw new Error(
      'Kitle önizlemesi bulunamadı. Brief’e dönüp kitleyi yeniden bul.',
    )
  if (response.status === 409) {
    const result = await response.json()
    throw new Error(
      result.code === 'campaign_changed'
        ? 'Kampanya değişti. Güncel kaydı aç.'
        : routingChanged,
    )
  }
  if (response.status === 400) {
    const result = await response.json()
    if (result.code === 'name_placeholder_boundary') {
      const field =
        result.field === 'sms'
          ? 'SMS'
          : result.field === 'email_subject'
            ? 'E-posta konusu'
            : 'E-posta gövdesi'
      const variant = result.variant ? ` / ${result.variant}` : ''
      throw new Error(
        `${field} (${result.language}${variant}): Ad ve soyad yer tutucularına ek getirme. Örnek: Merhaba {{first_name}},`,
      )
    }
    if (result.code === 'identical_variants')
      throw new Error('A ve B aynı. Bu dilde en az bir alanı değiştir.')
    throw new Error(
      'Dil seçimini, metinleri ve yer tutucuları kontrol et. SMS 160, e-posta konusu 80 karakteri aşamaz.',
    )
  }
  if (response.status === 413)
    throw new Error('Taslak çok büyük. Metni kısaltıp tekrar dene.')
  if (!response.ok && response.status !== 422)
    throw new Error('Onay kaydedilemedi. Tekrar dene.')
  const result = await response.json()
  if (response.status === 422)
    return {
      ...result,
      approval_id: '',
      error: personalizationError(result.code),
    }
  if (
    path === '/api/approvals' &&
    (typeof result?.approval_id !== 'string' || !result.approval_id)
  )
    throw new Error('Onay kaydedilemedi. Tekrar dene.')
  return result
}
