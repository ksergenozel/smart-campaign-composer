import type { Draft } from './drafts'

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

export async function approveDraft(
  previewID: string,
  draft: Draft,
): Promise<RenderedLengths & { approval_id: string; error?: string }> {
  const response = await fetch('/api/approvals', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ preview_id: previewID, draft }),
  })
  if (response.status === 404)
    throw new Error(
      'Kitle önizlemesi bulunamadı. Brief’e dönüp kitleyi yeniden bul.',
    )
  if (response.status === 400) {
    throw new Error(
      'Alanları ve yer tutucuları kontrol et. SMS 160, e-posta konusu 80 karakteri aşamaz.',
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
  if (typeof result?.approval_id !== 'string' || !result.approval_id)
    throw new Error('Onay kaydedilemedi. Tekrar dene.')
  return result
}
