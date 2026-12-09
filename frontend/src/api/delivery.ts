import {
  audienceCountError,
  personalizationError,
  routingChanged,
} from './approvals'

export type JobCounts = {
  queued: number
  processing: number
  retrying: number
  sent: number
  failed: number
  uncertain: number
  skipped: number
}

export type DeliveryStatus = JobCounts & {
  delivery_id: string
  worker_stalled?: boolean
  scheduled_at?: string
  variant_counts?: Record<'A' | 'B', JobCounts>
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
    const audienceError = audienceCountError(result.code)
    if (audienceError) throw new Error(audienceError)
    if (result.code === 'campaign_changed')
      throw new Error('Kampanya onayı değişti. Güncel kaydı aç.')
    if (result.code === 'language_routing_required')
      throw new Error(routingChanged)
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
