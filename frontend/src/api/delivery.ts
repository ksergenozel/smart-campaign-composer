export type DeliveryStatus = {
  delivery_id: string
  queued: number
  sent: number
  failed: number
  skipped: number
}

export async function startDelivery(
  approvalID: string,
): Promise<DeliveryStatus> {
  const response = await fetch('/api/deliveries', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ approval_id: approvalID }),
  })
  if (response.status === 409)
    throw new Error(
      'Eski onayla gönderim başlatılamaz. Brief’e dön, kitleyi yeniden bul ve tekrar onayla.',
    )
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
