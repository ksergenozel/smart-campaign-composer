import { afterEach, expect, test, vi } from 'vitest'
import { describeSegment, previewAudience } from './audience'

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
  vi.stubGlobal('fetch', async () => Response.json({ code }, { status }))
  await expect(previewAudience('Demo brief')).rejects.toThrow(message)
})

test.each([
  [
    502,
    { code: 'audience_repair_exhausted' },
    'Geçerli bir hedef kitle oluşturamadık. Kampanya isteğin korundu.',
  ],
  [
    422,
    { error: 'Clarify the audience brief.' },
    'Bu brief desteklenmiyor veya belirsiz. Hedef kitleyi daha açık yaz.',
  ],
  [
    502,
    { code: 'provider_error', error: 'PRIVATE_PROVIDER_DETAIL' },
    'Kitle önizlemesi oluşturulamadı. Tekrar dene.',
  ],
])('maps HTTP %i to safe guidance', async (status, body, message) => {
  vi.stubGlobal('fetch', async () => Response.json(body, { status }))
  await expect(previewAudience('Demo brief')).rejects.toThrow(message)
})

test('explains each segment condition in plain language', () => {
  expect(
    describeSegment({
      conditions: [
        { field: 'city', op: 'in', values: ['Ankara', 'İzmir'] },
        {
          event: 'cart_add',
          op: 'exists',
          window: { type: 'last_days', days: 30 },
        },
        {
          event: 'purchase',
          op: 'not_exists',
          window: { type: 'last_days', days: 30 },
        },
      ],
    }),
  ).toEqual([
    {
      kind: 'city',
      title: 'Konum',
      value: 'Ankara veya İzmir',
      detail: 'Kayıtlı şehri bu listedeki kişiler',
    },
    {
      kind: 'include',
      title: 'Sepete ekleme',
      value: 'Son 30 günde var',
      detail: 'Bu sürede en az bir kez sepete ürün ekleyenler',
    },
    {
      kind: 'exclude',
      title: 'Satın alma',
      value: 'Son 30 günde yok',
      detail: 'Bu sürede satın alma yapanlar dışarıda kalır',
    },
  ])
})

test('describes a single city without a list', () => {
  expect(
    describeSegment({
      conditions: [{ field: 'city', op: 'eq', values: ['Kocaeli'] }],
    })[0],
  ).toMatchObject({ value: 'Kocaeli', detail: 'Kayıtlı şehri Kocaeli olanlar' })
})

test('cancels the preview at the HTTP boundary', async () => {
  vi.stubGlobal('fetch', (_path: string, init: RequestInit) => {
    return new Promise((_resolve, reject) => {
      if (!init.signal) {
        reject(new Error('Missing request signal'))
        return
      }
      const signal = init.signal
      signal.addEventListener('abort', () => reject(signal.reason), {
        once: true,
      })
    })
  })
  const controller = new AbortController()
  const result = previewAudience('Demo brief', controller.signal)
  controller.abort()
  await expect(result).rejects.toHaveProperty('name', 'AbortError')
})
