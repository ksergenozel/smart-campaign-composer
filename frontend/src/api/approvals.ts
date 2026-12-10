import type { Routing } from '../languages'
import type { LanguageCount } from './audience'
import type { Draft, DraftEntry } from './drafts'
import type { Channel } from '../channels'

export class ApprovalFieldError extends Error {
  constructor(
    message: string,
    readonly field: keyof Draft,
    readonly language: string,
    readonly variant?: 'A' | 'B',
  ) {
    super(message)
  }
}

function fieldError(result: Record<string, unknown>, message: string) {
  const { field, language, variant } = result
  if (
    (field === 'sms' || field === 'email_subject' || field === 'email_body') &&
    typeof language === 'string'
  )
    return new ApprovalFieldError(
      message,
      field,
      language,
      variant === 'A' || variant === 'B' ? variant : undefined,
    )
}

export type LanguageRoute = LanguageCount & { target_language: string | null }

export const routingChanged =
  'Kitle dil dağılımı değişti veya eski onay dil seçimi içermiyor. Kitleyi yeniden bulup tekrar onayla.'

export function audienceCountError(code: unknown): string | undefined {
  if (code === 'audience_growth')
    return 'SMS veya e-posta kitlesi önizlemeden beri büyüdü. Brief’e dönüp kitleyi yeniden bul.'
  if (code === 'audience_refresh_required')
    return 'Bu önizlemede kanal sayıları kayıtlı değil. Brief’e dönüp kitleyi yeniden bul.'
}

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
  fieldError?: ApprovalFieldError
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
  channels: Channel[],
  signal: AbortSignal,
) {
  return requestApproval(
    '/api/approvals/check',
    previewID,
    routing,
    drafts,
    abTest,
    channels,
    undefined,
    signal,
  )
}

export function approveDraft(
  previewID: string,
  routing: Routing,
  drafts: DraftEntry[],
  abTest: boolean,
  channels: Channel[],
  campaign?: { id: string; version: number },
) {
  return requestApproval(
    '/api/approvals',
    previewID,
    routing,
    drafts,
    abTest,
    channels,
    campaign,
  )
}

async function requestApproval(
  path: '/api/approvals' | '/api/approvals/check',
  previewID: string,
  routing: Routing,
  drafts: DraftEntry[],
  abTest: boolean,
  channels: Channel[],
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
      channels,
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
      audienceCountError(result.code) ??
        (result.code === 'campaign_changed'
          ? 'Kampanya değişti. Güncel kaydı aç.'
          : routingChanged),
    )
  }
  if (response.status === 400) {
    const result = await response.json()
    if (
      result.code === 'name_placeholder_boundary' ||
      result.code === 'invalid_template'
    ) {
      const message =
        result.code === 'name_placeholder_boundary'
          ? 'Ad ve soyad yer tutucularına ek getirme. Örnek: Merhaba {{first_name}},'
          : 'Metni boş bırakma; uzunluk sınırını ve ad veya soyad yer tutucularını kontrol et.'
      throw fieldError(result, message) ?? new Error(message)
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
      fieldError: fieldError(result, personalizationError(result.code)),
    }
  if (
    path === '/api/approvals' &&
    (typeof result?.approval_id !== 'string' || !result.approval_id)
  )
    throw new Error('Onay kaydedilemedi. Tekrar dene.')
  return result
}
