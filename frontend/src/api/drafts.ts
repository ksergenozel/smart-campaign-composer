import { LLMFailure } from './llm'
import { allChannels, type Channel } from '../channels'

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

const repairExhaustedCode = 'draft_repair_exhausted'

export class DraftRepairExhausted extends Error {
  constructor() {
    super('Could not validate a draft after repair')
    this.name = 'DraftRepairExhausted'
  }
}

export async function streamDraft(
  brief: string,
  target: DraftTarget,
  signal: AbortSignal,
  onDelta: (field: keyof Draft, text: string) => void,
  onReset: () => void,
  channels: readonly Channel[] = allChannels,
): Promise<Draft> {
  const response = await fetch('/api/drafts', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ brief, ...target, channels }),
    signal,
  })
  if (response.status === 502 || response.status === 503) {
    const failure = await response.json().catch(() => null)
    const llm = LLMFailure.fromCode(failure?.code)
    if (llm) throw llm
    if (failure?.code === repairExhaustedCode) throw new DraftRepairExhausted()
  }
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
          typeof event.text === 'string' &&
          channels.includes(fieldChannel(event.field))
        ) {
          onDelta(event.field, event.text)
        } else if (event?.type === 'reset') {
          onReset()
        } else if (event?.type === 'error') {
          if (event.code === repairExhaustedCode)
            throw new DraftRepairExhausted()
          throw (
            LLMFailure.fromCode(event.code) ??
            new Error('Invalid draft stream event')
          )
        } else if (event?.type === 'done' && isDraft(event.draft, channels)) {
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

function fieldChannel(field: keyof Draft): Channel {
  return field === 'sms' ? 'sms' : 'email'
}

function isDraft(value: unknown, channels: readonly Channel[]): value is Draft {
  if (!value || typeof value !== 'object') return false
  const fields = ['sms', 'email_subject', 'email_body'] as const
  return fields.every((field) => {
    const text = (value as Record<string, unknown>)[field]
    return (
      typeof text === 'string' &&
      (channels.includes(fieldChannel(field))
        ? text.trim() !== ''
        : text === '')
    )
  })
}
