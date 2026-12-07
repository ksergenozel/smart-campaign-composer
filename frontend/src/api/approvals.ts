import type { AudiencePreview } from './audience'
import type { Draft } from './drafts'

export async function approveDraft(
  segment: AudiencePreview['segment'],
  draft: Draft,
): Promise<string> {
  const response = await fetch('/api/approvals', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ segment, draft }),
  })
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
