import { afterEach, expect, test, vi } from 'vitest'
import { streamDraft } from './drafts'

const draft = {
  sms: 'Yeni koleksiyon',
  email_subject: 'Yeni ürünler',
  email_body: 'Koleksiyonu keşfet.',
}

function respond(chunks: string[]) {
  const encoder = new TextEncoder()
  const body = new ReadableStream<Uint8Array>({
    pull(controller) {
      const chunk = chunks.shift()
      if (chunk === undefined) controller.close()
      else controller.enqueue(encoder.encode(chunk))
    },
  })
  vi.stubGlobal('fetch', async () => new Response(body))
}

afterEach(() => vi.unstubAllGlobals())

test.each([
  [
    'llm_rejected',
    502,
    'Claude ayarı hatalı (anahtar veya model). Yöneticiye bildir.',
  ],
  [
    'llm_unavailable',
    503,
    "Claude'a şu an ulaşılamıyor. Biraz sonra tekrar dene.",
  ],
])('shows safe guidance for %s', async (code, status, message) => {
  for (const source of ['http', 'stream']) {
    if (source === 'stream')
      respond([JSON.stringify({ type: 'error', code }) + '\n'])
    else vi.stubGlobal('fetch', async () => Response.json({ code }, { status }))
    await expect(
      streamDraft(
        'Brief',
        { language: 'tr' },
        new AbortController().signal,
        () => {},
        () => {},
      ),
    ).rejects.toThrow(message)
  }
})

test('joins a delta split across response chunks before reading done', async () => {
  respond([
    '{"type":"delta","field":"sms","text":"Yeni ',
    `koleksiyon"}\n${JSON.stringify({ type: 'done', draft })}\n`,
  ])
  const deltas: string[][] = []
  const result = await streamDraft(
    'Brief',
    { language: 'tr' },
    new AbortController().signal,
    (field, text) => {
      deltas.push([field, text])
    },
    () => {},
  )
  expect(deltas).toEqual([['sms', 'Yeni koleksiyon']])
  expect(result).toEqual(draft)
})

test('resets all provisional fields before repaired deltas arrive', async () => {
  respond([
    '{"type":"delta","field":"sms","text":"Invalid"}\n{"type":"delta","field":"email_subject","text":"Old"}\n{"type":"re',
    `set"}\n${Object.entries(draft)
      .map(([field, text]) => JSON.stringify({ type: 'delta', field, text }))
      .join('\n')}\n${JSON.stringify({ type: 'done', draft })}\n`,
  ])
  let shown = { sms: '', email_subject: '', email_body: '' }
  let resets = 0
  await expect(
    streamDraft(
      'Brief',
      { language: 'fr', variant: 'B' },
      new AbortController().signal,
      (field, text) => {
        shown[field] += text
      },
      () => {
        expect(shown.sms).toBe('Invalid')
        shown = { sms: '', email_subject: '', email_body: '' }
        resets++
      },
    ),
  ).resolves.toEqual(draft)
  expect(shown).toEqual(draft)
  expect(resets).toBe(1)
})

test.each(['stream', 'http'])(
  'recognizes the safe repair exhaustion code from %s',
  async (source) => {
    if (source === 'stream')
      respond(['{"type":"error","code":"draft_repair_exhausted"}\n'])
    else
      vi.stubGlobal('fetch', async () =>
        Response.json({ code: 'draft_repair_exhausted' }, { status: 502 }),
      )
    await expect(
      streamDraft(
        'Brief',
        { language: 'tr' },
        new AbortController().signal,
        () => {},
        () => {},
      ),
    ).rejects.toHaveProperty('name', 'DraftRepairExhausted')
  },
)

test.each([
  [
    'stream without done',
    '{"type":"delta","field":"sms","text":"Yeni"}\n',
    'Draft stream ended before validation',
  ],
  ['unknown event', '{"type":"unknown"}\n', 'Invalid draft stream event'],
  [
    'invalid draft',
    '{"type":"done","draft":{"sms":" ","email_subject":"Subject","email_body":"Body"}}\n',
    'Invalid draft stream event',
  ],
])('rejects %s', async (_, body, message) => {
  respond([body])
  await expect(
    streamDraft(
      'Brief',
      { language: 'tr' },
      new AbortController().signal,
      () => {},
      () => {},
    ),
  ).rejects.toThrow(message)
})
