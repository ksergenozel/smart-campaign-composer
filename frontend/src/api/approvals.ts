import type { Draft } from './drafts'

export async function approveDraft(
  previewID: string,
  draft: Draft,
): Promise<string> {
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
      'Alanları boş bırakma. SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir.',
    )
  }
  if (response.status === 413)
    throw new Error('Taslak çok büyük. Metni kısaltıp tekrar dene.')
  if (!response.ok) throw new Error('Onay kaydedilemedi. Tekrar dene.')
  const result = await response.json()
  if (typeof result?.approval_id !== 'string' || !result.approval_id)
    throw new Error('Onay kaydedilemedi. Tekrar dene.')
  return result.approval_id
}
