// Creates the README demo campaigns through the real UI with Claude, records
// the main flow and writes six screenshots. Run by tests/journey/run.sh.
const fs = require('node:fs')
const { chromium, expect } = require('@playwright/test')

const out = '/out'
// The GIF is built from the 1280x800 window; stills use the same window at 2x.
const viewport = { width: 1280, height: 800 }
// Claude calls take a few seconds each; keep generous but bounded waits.
const claudeTimeout = 120_000

async function main() {
  const browser = await chromium.launch()
  try {
    const context = await browser.newContext({ baseURL: 'http://web', viewport, deviceScaleFactor: 2, timezoneId: 'Europe/Istanbul', locale: 'tr-TR' })
    const page = await context.newPage()
    await expect(async () => {
      await page.goto('/')
      await expect(page.getByText('Claude: Aktif', { exact: true })).toBeVisible()
    }).toPass({ timeout: 30_000 })

    const cards = page.locator('.campaign-item')
    await expect(cards).toHaveCount(0)
    // The list shows the most recently updated campaign first, so the draft
    // is created first and the recorded campaign ends up leftmost.
    await draftCampaign(page, 'Yeni koleksiyon lansmanı', /Yeni koleksiyon lansmanı/)
    await startCampaign(page, 'Sadık müşteriye erken erişim', /Sadık müşteriye erken erişim/)
    await generateDrafts(page)
    await scheduleCampaign(page)
    await page.goto('/')
    await expect(page.locator('.campaign-item .chip')).toHaveText(['Zamanlandı', 'Taslak'])
    await page.addStyleTag({ content: `
      main.app-shell:has(.stepper) { zoom: .9; }
      main.app-shell:has(#content-heading, #approval-heading) { padding-bottom: 180px; }
    ` })
    await recordMainFlow(page)
  } finally {
    await browser.close()
  }
}

async function startCampaign(page, title, example) {
  await page.goto('/')
  await page.getByRole('button', { name: '+ Yeni Kampanya', exact: true }).click()
  await page.getByLabel('Kampanya adı', { exact: true }).fill(title)
  await page.getByRole('button', { name: example }).click()
  await page.getByRole('button', { name: 'Kitleyi Bul', exact: true }).click()
  await audienceWithOneRetry(page)
}

// Claude occasionally asks for clarification on a brief it accepted before.
// Retry once through the UI, as a marketer would, and log it.
async function audienceWithOneRetry(page) {
  const heading = page.getByRole('heading', { name: 'Kitle', exact: true })
  const rejected = page.getByRole('alert')
  await expect(heading.or(rejected)).toBeVisible({ timeout: claudeTimeout })
  if (await heading.isVisible()) return
  console.log(`journey: Claude rejected the brief once (${(await rejected.textContent()).trim()}); retrying`)
  await page.getByRole('button', { name: 'Tekrar Dene', exact: true }).click()
  await expect(heading).toBeVisible({ timeout: claudeTimeout })
}

async function generateDrafts(page) {
  await page.getByRole('button', { name: 'İçeriği Oluştur', exact: true }).click()
  await expect(page.getByText('Taslaklar doğrulandı.', { exact: true })).toBeVisible({ timeout: claudeTimeout })
  await page.getByRole('button', { name: 'Önizlemeye Geç', exact: true }).click()
}

async function draftCampaign(page, title, example) {
  await startCampaign(page, title, example)
  await expect(page.getByText('Taslak kaydedildi', { exact: true })).toBeVisible()
}

async function scheduleCampaign(page) {
  await page.getByRole('button', { name: 'Onayla', exact: true }).click()
  await expect(page.locator('.check-result.is-approved')).toBeVisible({ timeout: 30_000 })
  await page.getByRole('button', { name: 'Zaman Seç', exact: true }).click()
  // Tomorrow 10:00 in the browser's zone.
  const tomorrow = new Date(Date.now() + 24 * 3_600_000)
  const day = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Europe/Istanbul', year: 'numeric', month: '2-digit', day: '2-digit' }).format(tomorrow)
  await page.getByLabel(/Gönderim tarihi ve saati/).fill(`${day}T10:00`)
  await page.getByRole('button', { name: 'Gönderimi Zamanla', exact: true }).click()
  await expect(page.getByText(/Planlanan zaman:/)).toBeVisible()
}

async function waitForDelivery(page) {
  for (const state of ['queued', 'processing', 'retrying']) {
    await expect(page.locator(`.stat-${state} .stat-value`)).toHaveText('0', { timeout: 120_000 })
  }
}

// Bring controls into view before Playwright clicks them, without auto-scroll jumps.
async function reveal(page, locator) {
  await locator.evaluate((el) => {
    const { top, bottom } = el.getBoundingClientRect()
    if (top < 36 || bottom > window.innerHeight - 36) {
      window.scrollBy({ top: top < 36 ? top - 36 : bottom - window.innerHeight + 80, behavior: 'smooth' })
    }
  })
  await expect(locator).toBeInViewport({ ratio: 1 })
  await page.waitForTimeout(450)
}

// Scrolls smoothly until the element's top sits just below the window edge.
async function scrollToTop(page, locator, gap = 12) {
  await locator.evaluate((el, gap) => window.scrollBy({ top: el.getBoundingClientRect().top - gap, behavior: 'smooth' }), gap)
  await page.waitForTimeout(800)
}

// Records every repaint as a lossless PNG through the Chrome DevTools
// Protocol. Playwright's own recorder encodes VP8 at 1 Mbit/s, which blurs
// small UI text and adds noise that bloats the GIF.
async function startRecording(page) {
  fs.mkdirSync(`${out}/frames`)
  const cdp = await page.context().newCDPSession(page)
  const frames = []
  cdp.on('Page.screencastFrame', ({ data, metadata, sessionId }) => {
    const file = `frames/${String(frames.length).padStart(5, '0')}.png`
    fs.writeFileSync(`${out}/${file}`, Buffer.from(data, 'base64'))
    frames.push({ file, at: metadata.timestamp })
    cdp.send('Page.screencastFrameAck', { sessionId }).catch(() => {})
  })
  await cdp.send('Page.startScreencast', { format: 'png', maxWidth: viewport.width, maxHeight: viewport.height })
  return async () => {
    await cdp.send('Page.stopScreencast')
    const end = Date.now() / 1000
    if (frames.length < 100) throw new Error(`only ${frames.length} frames were recorded`)
    // ffmpeg's concat format: each frame lasts until the next one arrived.
    const lines = ['ffconcat version 1.0']
    frames.forEach(({ file, at }, i) => lines.push(`file ${file}`, `duration ${((frames[i + 1]?.at ?? end) - at).toFixed(3)}`))
    lines.push(`file ${frames.at(-1).file}`)
    fs.writeFileSync(`${out}/frames.txt`, `${lines.join('\n')}\n`)
    fs.writeFileSync(`${out}/duration.txt`, (end - frames[0].at).toFixed(2))
    console.log(`journey: recorded ${frames.length} frames over ${(end - frames[0].at).toFixed(1)} s`)
  }
}

async function recordMainFlow(page) {
  const button = (name) => page.getByRole('button', { name, exact: true })
  const pause = (ms = 850) => page.waitForTimeout(ms)
  const shoot = async (name) => {
    if (name !== 'list') {
      const chrome = await page.locator('.app-header, .editor-title, .stepper').evaluateAll((elements) =>
        Math.max(...elements.map((el) => el.getBoundingClientRect().bottom)),
      )
      expect(chrome, `${name} must exclude the page header`).toBeLessThanOrEqual(0)
    }
    await page.screenshot({ path: `${out}/${name}.png` })
  }
  const click = async (locator) => {
    await reveal(page, locator)
    await locator.click()
  }

  await page.evaluate(() => document.fonts.ready)
  const stopRecording = await startRecording(page)
  await pause(2700)
  await button('+ Yeni Kampanya').click()
  await pause(900)
  const title = page.getByLabel('Kampanya adı', { exact: true })
  await reveal(page, title)
  await title.pressSequentially('Çok dilli sepet hatırlatması', { delay: 55 })
  await click(page.getByRole('button', { name: /Çok dilli sepet hatırlatması/ }))
  await pause(1500)
  await click(button('Kitleyi Bul'))
  await expect(page.getByRole('heading', { name: 'Kitle', exact: true })).toBeVisible({ timeout: claudeTimeout })
  await expect(page.locator('.segment-rule')).toHaveCount(4)
  await pause(900)
  await scrollToTop(page, page.getByRole('region', { name: 'Kitle', exact: true }))
  await pause(500)
  await shoot('segment')
  await reveal(page, page.getByRole('heading', { name: 'Gönderim Dillerini Seç' }))
  await pause(500)
  for (const language of ['İtalyanca', 'Almanca']) {
    const option = page.getByRole('checkbox', { name: language, exact: true })
    await reveal(page, option)
    await option.uncheck()
  }
  const variants = page.getByRole('checkbox', { name: 'A/B varyantları oluştur' })
  await reveal(page, variants)
  await variants.check()
  await click(button('İçeriği Oluştur'))
  await expect(page.locator('.draft-writing').first()).toBeVisible({ timeout: claudeTimeout })
  const content = page.getByRole('region', { name: 'İçerik', exact: true })
  await scrollToTop(page, content)
  await expect(page.getByText('Taslaklar doğrulandı.', { exact: true })).toBeVisible({ timeout: claudeTimeout })
  await expect(page.locator('.draft-done')).toHaveCount(4)
  await expect(page.locator('.draft-writing, .typing')).toHaveCount(0)
  await pause(600)
  await scrollToTop(page, content)
  await shoot('drafts')
  await pause(1000)
  await click(button('Önizlemeye Geç'))
  await pause(1000)
  const language = page.getByLabel('Önizleme dili', { exact: true })
  await reveal(page, language)
  await language.selectOption('tr')
  await click(button('Düzenle: varyant A'))
  const sms = page.getByRole('textbox', { name: 'SMS', exact: true })
  await reveal(page, sms)
  const claudeSMS = await sms.inputValue()
  if (claudeSMS.includes('{{first_name}}')) {
    console.log('journey: Claude already addressed the recipient by name; leaving the SMS as written')
  } else {
    // Keep Claude's text and only greet the recipient by name in front of it.
    await sms.focus()
    await sms.evaluate((el) => el.setSelectionRange(0, 0))
    await page.keyboard.type('Merhaba ', { delay: 70 })
    await click(button('SMS alanına ad ekle'))
    await page.keyboard.type('!', { delay: 70 })
    await expect(sms).toHaveValue(`Merhaba {{first_name}}! ${claudeSMS}`)
  }
  await pause(700)
  await click(button('Önizlemeye Dön'))
  await expect(page.locator('.preview-message').getByText(/Ahmet/)).toBeVisible()
  await pause(900)
  await click(button('Uzunlukları Önceden Kontrol Et'))
  await expect(page.locator('.check-result.is-checked')).toBeVisible({ timeout: 30_000 })
  await pause(600)
  await scrollToTop(page, page.getByRole('region', { name: 'Önizleme ve Onay', exact: true }))
  await shoot('preview')
  await pause(1000)
  await click(button('Onayla'))
  await expect(page.locator('.check-result.is-approved')).toBeVisible({ timeout: 30_000 })
  await pause(900)
  await click(button('Gönderimi Başlat'))
  await expect(page.locator('.stat-sent .stat-value')).toHaveText(/^[1-9]\d*$/, { timeout: 30_000 })
  await waitForDelivery(page)
  for (const state of ['failed', 'uncertain', 'skipped']) {
    await expect(page.locator(`.stat-${state} .stat-value`)).toHaveText('0')
  }
  await pause(1250)
  await scrollToTop(page, page.getByRole('region', { name: 'Gönderim', exact: true }))
  await shoot('delivery')
  const summary = page.getByRole('region', { name: 'Kampanya Özeti' })
  await scrollToTop(page, summary)
  await pause(500)
  await shoot('summary')
  await click(page.getByRole('link', { name: 'Smart Campaign Composer' }))
  await expect(page.locator('.campaign-item .chip')).toHaveText(['Tamamlandı', 'Zamanlandı', 'Taslak'])
  await pause(800)
  await shoot('list')
  await pause(1700)
  await stopRecording()
}

main().catch((error) => {
  console.error(error)
  process.exit(1)
})
