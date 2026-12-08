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
  )
  expect(deltas).toEqual([['sms', 'Yeni koleksiyon']])
  expect(result).toEqual(draft)
})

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
    ),
  ).rejects.toThrow(message)
})
