export type Draft = {
  sms: string
  email_subject: string
  email_body: string
}

export type DraftTarget = { language: string; variant?: 'A' | 'B' }
export type DraftEntry = DraftTarget & { draft: Draft }

export function draftKey(target: DraftTarget): string {
  return target.variant
    ? `${target.language}-${target.variant}`
    : target.language
}

export async function streamDraft(
  brief: string,
  target: DraftTarget,
  signal: AbortSignal,
  onDelta: (field: keyof Draft, text: string) => void,
): Promise<Draft> {
  const response = await fetch('/api/drafts', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ brief, ...target }),
    signal,
  })
  if (!response.ok || !response.body) throw new Error('Draft request failed')

  const reader = response.body
    .pipeThrough(new TextDecoderStream('utf-8', { fatal: true }))
    .getReader()
  let pending = ''
  try {
    while (true) {
      const { done, value } = await reader.read()
      if (done) throw new Error('Draft stream ended before validation')
      const lines = (pending + value).split('\n')
      pending = lines.pop() ?? ''
      for (const line of lines) {
        const event = JSON.parse(line)
        if (
          event?.type === 'delta' &&
          isDraftField(event.field) &&
          typeof event.text === 'string'
        ) {
          onDelta(event.field, event.text)
        } else if (event?.type === 'done' && isDraft(event.draft)) {
          return event.draft
        } else {
          throw new Error('Invalid draft stream event')
        }
      }
    }
  } finally {
    await reader.cancel().catch(() => {})
    reader.releaseLock()
  }
}

function isDraftField(value: unknown): value is keyof Draft {
  return value === 'sms' || value === 'email_subject' || value === 'email_body'
}

function isDraft(value: unknown): value is Draft {
  if (!value || typeof value !== 'object') return false
  return ['sms', 'email_subject', 'email_body'].every((field) => {
    const text = (value as Record<string, unknown>)[field]
    return typeof text === 'string' && text.trim() !== ''
  })
}
