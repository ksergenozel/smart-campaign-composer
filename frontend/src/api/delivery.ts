import { personalizationError } from './approvals'

export type DeliveryStatus = {
  delivery_id: string
  scheduled_at?: string
  queued: number
  processing: number
  retrying: number
  sent: number
  failed: number
  uncertain: number
  skipped: number
}

export async function startDelivery(
  approvalID: string,
  scheduledAt?: string,
): Promise<DeliveryStatus> {
  const response = await fetch('/api/deliveries', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      approval_id: approvalID,
      scheduled_at: scheduledAt,
    }),
  })
  if (response.status === 400) {
    const result = await response.json()
    if (result.code === 'invalid_schedule')
      throw new Error('Gelecekte bir UTC tarih ve saat gir.')
  }
  if (response.status === 422) {
    const result = await response.json()
    throw new Error(personalizationError(result.code))
  }
  if (response.status === 409) {
    const result = await response.json()
    if (result.code === 'template_approval_required')
      throw new Error('Kişiselleştirme için taslağı yeniden onayla.')
    throw new Error(
      'Eski onayla gönderim başlatılamaz. Brief’e dön, kitleyi yeniden bul ve tekrar onayla.',
    )
  }
  if (response.status === 404) {
    throw new Error('Onay bulunamadı. Yeniden onaylamak için taslağı düzenle.')
  }
  if (!response.ok) throw new Error('Gönderim başlatılamadı. Tekrar dene.')
  return response.json()
}

export async function getDelivery(
  id: string,
  signal: AbortSignal,
): Promise<DeliveryStatus> {
  const response = await fetch(`/api/deliveries/${encodeURIComponent(id)}`, {
    signal,
  })
  if (!response.ok) throw new Error('Delivery status unavailable')
  return response.json()
}
