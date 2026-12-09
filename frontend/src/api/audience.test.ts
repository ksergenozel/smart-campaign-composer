import { afterEach, expect, test, vi } from 'vitest'
import { previewAudience } from './audience'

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
