import { afterEach, expect, test, vi } from 'vitest'
import { createRenderer } from 'vue'
import type { Campaign } from './api/campaigns'
import { useCampaignSave } from './workspace'

let cleanup: (() => void) | undefined

afterEach(() => {
  cleanup?.()
  cleanup = undefined
  vi.unstubAllGlobals()
})

function mountSave() {
  let campaign: Campaign = {
    id: 'demo',
    title: '',
    step: 'brief',
    version: 1,
    created_at: null,
    updated_at: '',
    draft: {},
  }
  let title = ''
  let save!: ReturnType<typeof useCampaignSave>
  const renderer = createRenderer<object, object>({
    insert() {},
    remove() {},
    patchProp() {},
    createElement: () => ({}),
    createText: () => ({}),
    createComment: () => ({}),
    setText() {},
    setElementText() {},
    parentNode: () => null,
    nextSibling: () => null,
  })
  const app = renderer.createApp({
    setup() {
      save = useCampaignSave(
        () => ({ campaign, title, step: 'brief', draft: { brief: title } }),
        (next) => {
          campaign = next
        },
      )
      return () => null
    },
  })
  app.mount({})
  cleanup = () => app.unmount()
  return {
    save,
    edit(value: string) {
      title = value
      save.queue()
    },
  }
}

function pendingResponse() {
  let resolve!: (response: Response) => void
  const promise = new Promise<Response>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

test('waits for the active save and uses its version for the next edit', async () => {
  const requests: { title: string; version: number }[] = []
  const replies = [pendingResponse(), pendingResponse()]
  vi.stubGlobal('fetch', (_url: string, options: RequestInit) => {
    const index = requests.length
    const { title, version } = JSON.parse(String(options.body))
    requests.push({ title, version })
    return replies[index].promise
  })
  const { edit, save } = mountSave()
  edit('First')
  const first = save.flush()
  edit('Second')
  const second = save.flush()
  expect(requests).toEqual([{ title: 'First', version: 1 }])
  expect(save.state.value).toBe('pending')

  replies[0].resolve(Response.json({ version: 2 }))
  await vi.waitFor(() =>
    expect(requests).toEqual([
      { title: 'First', version: 1 },
      { title: 'Second', version: 2 },
    ]),
  )
  replies[1].resolve(Response.json({ version: 3 }))
  await expect(Promise.all([first, second])).resolves.toEqual([true, true])
  expect(save.state.value).toBe('saved')
})

test('reports a failed save and lets the next queued edit recover', async () => {
  vi.stubGlobal('fetch', async () => new Response(null, { status: 503 }))
  const { edit, save } = mountSave()
  edit('Draft')
  await expect(save.flush()).resolves.toBe(false)
  expect(save.state.value).toBe('error')
  expect(save.error.value).not.toBe('')

  vi.stubGlobal('fetch', async () => Response.json({ version: 2 }))
  edit('Retry draft')
  await expect(save.flush()).resolves.toBe(true)
  expect(save.state.value).toBe('saved')
  expect(save.error.value).toBe('')
})
