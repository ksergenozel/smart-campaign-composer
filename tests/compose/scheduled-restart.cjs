const assert = require('node:assert/strict')
const { setTimeout: wait } = require('node:timers/promises')

async function request(path, status, body) {
  const response = await fetch(`http://web${path}`, {
    ...(body && {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }),
    signal: AbortSignal.timeout(3000),
  })
  assert.equal(response.status, status, path)
  return response.json()
}

async function ready() {
  for (let i = 0; i < 30; i++) {
    try {
      await request('/api/health', 200)
      return
    } catch (error) {
      if (i === 29) throw error
      await wait(300)
    }
  }
}

async function schedule() {
  assert.equal((await request('/api/workspace/config', 200)).mode, 'demo')
  // Only the Turkish recipient is included. The other languages are explicitly skipped.
  const preview = await request('/api/audience/preview', 200, {
    brief: "Antalya'daki kullanıcılara yeni koleksiyon için kısa bir tanıtım gönder.",
  })
  const { approval_id } = await request('/api/approvals', 201, {
    preview_id: preview.preview_id,
    routing: { direct_languages: ['tr'], remaining: 'skip' },
    drafts: [{ language: 'tr', draft: {
      sms: 'Merhaba {{first_name}}',
      email_subject: 'Yeni koleksiyon',
      email_body: 'Yeni koleksiyonu keşfet.',
    } }],
  })
  // Allow time for Docker to stop the API before the plan becomes due.
  const scheduled_at = new Date(Date.now() + 12_000).toISOString()
  const plan = await request('/api/deliveries', 202, { approval_id, scheduled_at })
  assert.ok(plan.delivery_id)
  assert.equal(Date.parse(plan.scheduled_at), Date.parse(scheduled_at))
  assert.deepEqual([plan.queued, plan.sent], [2, 0])
  console.log(plan.delivery_id)
}

async function verify(id) {
  const finishBy = Date.now() + 12_000
  let status
  do {
    status = await request(`/api/deliveries/${encodeURIComponent(id)}`, 200)
    assert.equal(status.delivery_id, id)
    assert.ok(Date.parse(status.scheduled_at) < Date.now())
    if (status.queued + status.processing + status.retrying === 0) {
      assert.deepEqual([status.sent, status.failed, status.skipped, status.uncertain], [2, 0, 0, 0])
      return
    }
    await wait(200)
  } while (Date.now() < finishBy)
  assert.fail(`Overdue delivery did not complete after API restart: ${JSON.stringify(status)}`)
}

async function main() {
  await ready()
  if (process.argv[2] === 'schedule') await schedule()
  else if (process.argv[2] === 'verify' && process.argv[3]) await verify(process.argv[3])
  else throw new Error('Usage: scheduled-restart.cjs schedule | verify <delivery-id>')
}

main().catch(error => { console.error(error.message); process.exitCode = 1 })
