export type AudiencePreview = {
  segment: { city: string; lookback_days: number }
  match_count: number
}

export async function previewAudience(brief: string): Promise<AudiencePreview> {
  const response = await fetch('/api/audience/preview', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ brief }),
  })
  if (!response.ok) throw new Error('Audience preview request failed')
  return response.json()
}
