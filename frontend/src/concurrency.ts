// Runs tasks in order with at most `limit` in flight. After the first failure
// no new task starts; running tasks finish, then the first error is thrown.
export async function runLimited(
  tasks: (() => Promise<void>)[],
  limit: number,
): Promise<void> {
  let next = 0
  let failure: unknown
  let failed = false
  async function worker() {
    while (!failed && next < tasks.length) {
      const task = tasks[next++]
      try {
        await task()
      } catch (error) {
        if (!failed) {
          failed = true
          failure = error
        }
      }
    }
  }
  await Promise.all(
    Array.from({ length: Math.min(limit, tasks.length) }, worker),
  )
  if (failed) throw failure
}
