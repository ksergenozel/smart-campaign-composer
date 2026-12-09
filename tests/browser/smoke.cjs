const assert = require('node:assert/strict')
const { chromium, expect } = require('@playwright/test')

async function main() {
  const browser = await chromium.launch()
  try {
    const page = await browser.newPage({ baseURL: 'http://web' })
    const button = (name) => page.getByRole('button', { name, exact: true })
    const activate = (name) => button(name).press('Enter')
    const metrics = async () => {
      const response = await page.request.get('/api/metrics')
      assert.equal(response.status(), 200)
      const { sms, email } = await response.json()
      return [sms.reserved_attempts, email.reserved_attempts, sms.sent, email.sent]
    }

    await page.goto('/')
    await expect(page.getByText('Anahtarsız demo', { exact: true })).toBeVisible()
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
    for (const language of ['Fransızca', 'İtalyanca', 'Almanca']) {
      await page.getByRole('checkbox', { name: language, exact: true }).press('Space')
    }
    await page.getByLabel('Seçilmeyen diller').selectOption('skip')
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
    await activate('Mesajı düzenle')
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

    await activate('Gönderimi başlat')
    await expect(page.getByRole('heading', { name: 'Gönderim', exact: true })).toBeFocused()
    await expect(page.getByText('Gönderildi: 44', { exact: true })).toBeVisible({ timeout: 60_000 })
    assert.deepEqual(await metrics(), [21, 23, 21, 23], 'each eligible channel job is sent once')
    console.log('Browser smoke passed: draft, approval, and 44 mock deliveries.')
  } finally {
    await browser.close()
  }
}

main().catch((error) => {
  console.error(error)
  process.exitCode = 1
})
