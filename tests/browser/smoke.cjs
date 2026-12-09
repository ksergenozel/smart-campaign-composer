const assert = require('node:assert/strict')
const { chromium, expect } = require('@playwright/test')

async function main() {
  const browser = await chromium.launch()
  try {
    const page = await browser.newPage({ baseURL: 'http://web', timezoneId: 'Europe/Istanbul' })
    const button = (name) => page.getByRole('button', { name, exact: true })
    const activate = (name) => button(name).press('Enter')
    const metrics = async () => {
      const response = await page.request.get('/api/metrics')
      assert.equal(response.status(), 200)
      const { sms, email } = await response.json()
      return [sms.reserved_attempts, email.reserved_attempts, sms.sent, email.sent]
    }

    await page.goto('/')
    await expect(page.getByText('Claude devre dışı', { exact: true })).toBeVisible()
    await expect(page.getByText('Çalışma alanı', { exact: true })).toHaveCount(0)
    await activate('+ Yeni kampanya')
    await page.getByLabel('Kampanya adı', { exact: true }).fill('Tarayıcı provası')
    await page.getByRole('textbox', { name: 'Kampanya isteği' }).fill('Yeni koleksiyon için kısa bir tanıtım hazırla.')
    const brief = page.getByRole('textbox', { name: 'Kampanya isteği' })
    const previewURL = '**/api/audience/preview'
    let releasePreview
    const release = new Promise((resolve) => { releasePreview = resolve })
    await page.route(previewURL, async (route) => {
      await release
      await route.abort()
    })
    try {
      await activate('Kitleyi bul')
      await expect(page.getByText('Geçen süre: 1 sn', { exact: true })).toBeVisible()
      await activate('İptal et')
      await expect(brief).toBeFocused()
      await expect(brief).toHaveValue('Yeni koleksiyon için kısa bir tanıtım hazırla.')
      await expect(page.getByText('Kitle önizlemesi iptal edildi.', { exact: true })).toBeVisible()
      await page.clock.install()
      await activate('Tekrar dene')
      await expect(page.getByText('Geçen süre: 0 sn', { exact: true })).toBeVisible()
      await page.clock.fastForward(45_000)
      await expect(page.getByRole('alert')).toHaveText('Kitle önizlemesi 45 saniyede tamamlanmadı. Tekrar dene.')
      await expect(brief).toBeFocused()
      await expect(button('İptal et')).toHaveCount(0)
    } finally {
      releasePreview()
      await page.unrouteAll({ behavior: 'wait' })
    }
    await activate('Tekrar dene')
    await expect(page.getByRole('heading', { name: 'Kitle', exact: true })).toBeFocused()
    await expect(page.getByText('144', { exact: true })).toBeVisible()
    await expect(page.getByText('4 farklı tercih dili', { exact: false })).toBeVisible()
    await expect(page.getByRole('table', { name: 'Dil dağılımı ve gönderim seçimi' }).getByRole('row', { name: /Dili bilinmeyen/ })).toBeVisible()
    for (const language of ['Fransızca', 'İtalyanca', 'Almanca']) {
      await page.getByRole('checkbox', { name: language, exact: true }).press('Space')
    }
    await page.getByRole('radio', { name: 'Yedek dilde gönder', exact: true }).check()
    await page.getByLabel('Yedek dil', { exact: true }).selectOption('tr')
    const included = page.locator('dl[aria-label="Dil seçimine göre gönderim"] dd').first()
    const beforeUnknown = await included.textContent()
    await page.getByRole('checkbox', { name: 'Dili bilinmeyen alıcıları yedek dile dahil et' }).press('Space')
    await expect(included).not.toHaveText(beforeUnknown)
    await page.getByRole('checkbox', { name: 'Dili bilinmeyen alıcıları yedek dile dahil et' }).press('Space')
    await expect(included).toHaveText(beforeUnknown)
    await page.getByRole('radio', { name: 'Gönderme', exact: true }).check()
    await expect(page.getByText('Üretilecek diller: Türkçe', { exact: true })).toBeVisible()
    await activate('İçeriği oluştur')
    await expect(page.getByText(/taslak oluşturuluyor\. Metin geçici\./)).toBeVisible()
    await expect(page.getByText('Yeni koleksiyon yayında. Favorilerini keşfet!', { exact: true })).toBeVisible()
    await expect(page.getByText('Taslaklar doğrulandı.', { exact: true })).toBeVisible()
    await activate('Önizlemeye geç')
    await expect(page.getByText('Taslak kaydedildi', { exact: true })).toBeVisible()
    await page.reload()
    await expect(page.getByText('Yeni koleksiyon yayında. Favorilerini keşfet!', { exact: true })).toBeVisible()
    await expect(button('Gönderimi başlat')).toHaveCount(0)
    await activate('SMS')
    await activate('Düzenle')
    const sms = page.getByRole('textbox', { name: 'SMS', exact: true })
    await sms.fill("Merhaba {{first_name}}'e")
    await activate('Onayla')
    await expect(sms).toHaveAttribute('aria-invalid', 'true')
    await expect(sms).toHaveAccessibleDescription(/Ad ve soyad yer tutucularına ek getirme/)
    await expect(sms).toBeFocused()
    await expect(button('Gönderimi başlat')).toHaveCount(0)
    await sms.fill('Merhaba,')
    await sms.press('Home')
    for (let i = 0; i < 7; i++) await sms.press('ArrowRight')
    await activate('SMS alanına ad ekle')
    await expect(sms).toHaveValue('Merhaba {{first_name}},')
    await activate('Onayla')
    await expect(button('Gönderimi başlat')).toBeVisible()
    assert.deepEqual(await metrics(), [0, 0, 0, 0], 'approval must not send messages')

    await activate('Zaman seç')
    const schedule = page.getByLabel(/Gönderim tarihi ve saati.*Europe\/Istanbul/)
    await expect(schedule).not.toHaveValue('')
    await expect(schedule).toHaveAttribute('min', await schedule.inputValue())
    await schedule.fill('2020-01-01T12:00')
    await activate('Gönderimi zamanla')
    await expect(page.getByRole('alert')).toContainText('Gelecekte bir tarih ve saat seç')
    assert.deepEqual(await metrics(), [0, 0, 0, 0])
    const future = new Date(Date.now() + 3_600_000)
    future.setUTCSeconds(0, 0)
    const localFuture = new Date(future.getTime() + 3 * 3_600_000).toISOString().slice(0, 16)
    let scheduledPayload
    await page.route('**/api/deliveries', async (route) => {
      scheduledPayload = route.request().postDataJSON()
      await route.abort()
    })
    try {
      await schedule.fill(localFuture)
      await activate('Gönderimi zamanla')
      await expect(page.getByRole('alert')).toBeVisible()
      assert.equal(new Date(scheduledPayload.scheduled_at).toISOString(), future.toISOString())
      assert.deepEqual(await metrics(), [0, 0, 0, 0])
    } finally {
      await page.unrouteAll({ behavior: 'wait' })
    }
    await activate('Zamanlamayı kapat')
    await activate('Gönderimi başlat')
    await expect(page.getByRole('heading', { name: 'Gönderim', exact: true })).toBeFocused()
    await expect(page.getByText('Gönderildi: 44', { exact: true })).toBeVisible({ timeout: 60_000 })
    assert.deepEqual(await metrics(), [21, 23, 21, 23], 'each eligible channel job is sent once')
    await page.goto('/')
    const card = page.getByRole('listitem').filter({ hasText: 'Tarayıcı provası' })
    await expect(card.getByText('Gönderim başlatıldı', { exact: true })).toBeVisible()
    await expect(card.getByText('Adım 5/5 · Gönderim')).toBeVisible()
    await expect(card.locator('time')).toHaveCount(2)
    await expect(card.getByRole('link', { name: 'Gönderimi izle' })).toBeVisible()
    await expect(card.getByRole('button', { name: 'Sil' })).toHaveCount(0)
    console.log('Browser smoke passed: draft, approval, and 44 mock deliveries.')
  } finally {
    await browser.close()
  }
}

main().catch((error) => {
  console.error(error)
  process.exitCode = 1
})
