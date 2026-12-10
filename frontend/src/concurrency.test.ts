import { expect, test } from 'vitest'
import { runLimited } from './concurrency'

function deferred() {
  let resolve!: () => void
  let reject!: (error: Error) => void
  const promise = new Promise<void>((ok, fail) => {
    resolve = ok
    reject = fail
  })
  return { promise, resolve, reject }
}

const flush = () => new Promise((resolve) => setTimeout(resolve, 0))

test('runs at most the given number of tasks at once, in order', async () => {
  const gates = Array.from({ length: 5 }, deferred)
  const started: number[] = []
  const run = runLimited(
    gates.map((gate, i) => async () => {
      started.push(i)
      await gate.promise
    }),
    3,
  )
  await flush()
  expect(started).toEqual([0, 1, 2])
  gates[1].resolve()
  await flush()
  expect(started).toEqual([0, 1, 2, 3])
  gates[0].resolve()
  gates[2].resolve()
  gates[3].resolve()
  await flush()
  expect(started).toEqual([0, 1, 2, 3, 4])
  gates[4].resolve()
  await expect(run).resolves.toBeUndefined()
})

test('stops starting new tasks after a failure and waits for running ones', async () => {
  const gates = Array.from({ length: 4 }, deferred)
  const started: number[] = []
  let finished = 0
  const run = runLimited(
    gates.map((gate, i) => async () => {
      started.push(i)
      await gate.promise
      finished++
    }),
    2,
  )
  await flush()
  gates[0].reject(new Error('first failed'))
  await flush()
  expect(started).toEqual([0, 1])
  let settled = false
  void run.catch(() => (settled = true))
  await flush()
  expect(settled).toBe(false)
  gates[1].resolve()
  await expect(run).rejects.toThrow('first failed')
  expect(started).toEqual([0, 1])
  expect(finished).toBe(1)
})
