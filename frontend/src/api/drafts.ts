export type Draft = {
  sms: string
  email_subject: string
  email_body: string
}

export async function generateDraft(brief: string): Promise<Draft> {
  const response = await fetch('/api/drafts', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ brief }),
  })
  if (!response.ok) throw new Error('Draft request failed')
  return response.json()
}
