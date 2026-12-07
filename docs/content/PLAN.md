# İçerik uygulama planı

**Hedef:** Kitleden içeriğe klavyeyle geç ve API anahtarı olmadan akan, sonunda doğrulanan bir taslak gör.

[Görevler](TASKS.md) · [Onaylanan gereksinimler](SPEC.md) · [Akış biçimi](DECISIONS.md)

## Değişecek dosyalar

- `backend/internal/draft/handler.go` ve `handler_test.go`: Mevcut `POST /api/drafts` yanıtını NDJSON akışına çevir. Mevcut brief ayrıştırmasını ve nihai taslak doğrulamasını yeniden kullan. `backend/internal/draft/mock.go`: Sahte sağlayıcı üç alanın her biri için birden çok parça üretir; demo temposu burada kalır. Sağlayıcı imzası: `func(context.Context, string, func(field, text string) error) error`.
- `frontend/src/api/drafts.ts`: `streamDraft(brief: string, signal: AbortSignal, onDelta: (field: keyof Draft, text: string) => void): Promise<Draft>`. Mevcut `Draft` alanları `sms`, `email_subject`, `email_body` olarak kalır.
- `frontend/src/App.vue`: İçerik adımı, klavye odağı, geçici ve tamamlanmış taslak durumları. `frontend/nginx.conf`: Yalnızca taslak rotasında ara belleğe almayı kapat. `README.md`: Demo adımlarını ve sınırlarını güncelle.

## Kırmızı

- [x] `TestDraftResponse` testini yeni sözleşmeye taşı: gerçek HTTP yanıt akışından, sahte sağlayıcı sonraki parçaları bırakmadan önce ilk `delta` satırı okunur. Üç alanın parçaları birikir; en son satır `done` ve doğrulanmış taslaktır. `make test` ilk çalıştırmada mevcut tek JSON yanıtı akış sözleşmesini karşılamadığı için başarısız olmalı. Testte sabit uyku yerine sağlayıcı sınırında kanal, takılmayı önlemek için süre sınırlı istek kullan.
- [x] Mevcut geçersiz brief, sağlayıcı hatası ve uzunluk testlerini yeni sözleşmede koru. Boş brief: `400`; ilk parçadan önce sağlayıcı hatası: `502`; parça çıktıktan sonra hata, boş alan veya 160/80 sınırı aşımı: son olay `error`, hiç `done` yok. Tanımsız alanı reddet. İstek iptal edilince sağlayıcının bağlamı kapanır. 160 ve 80 Unicode karakterlik sınır örnekleri geçer.
- [x] Mevcut demoda klavyeyle Kitle adımına kadar ilerleyen bir Chromium kontrolü yaz. **İçeriği oluştur** bulunmadığı için kontrol kırmızı olmalı. Aynı kontrolü yeşil aşamada aşağıdaki tarayıcı senaryolarına genişlet.

## Yeşil

- [x] Go, parçaları yalnızca üç taslak alanında biriktirir ve her satırı hemen iletir. Sözleşme: `application/x-ndjson`, UTF-8, satır başına bir JSON nesnesi. `{"type":"delta","field":"sms","text":"…"}`; doğrulanmış son öğe `{"type":"done","draft":{…}}`; akış başladıktan sonraki hata `{"type":"error"}`. İstek iptali veya yazma hatasında üretim durur. `make test` ile testleri yeşile getir.
- [x] Vue istemcisi ağ parçalarının satır veya karakter sınırına denk geldiğini varsaymaz. Yarım satırı ve çok baytlı karakterleri korur. Sadece geçerli `done` ile tamamlar; `done` olmadan bağlantının kapanmasını, bozuk satırı ve `error` olayını hata sayar. Taslak alanlarını metin olarak gösterir.
- [x] **İçeriği oluştur** içeriğe geçer ve başlığa odaklanır. **Geri**, etkin isteği iptal edip Kitle başlığına odaklanır. Sadece güncel istek arayüzü değiştirebilir. Tamamlanan taslak aynı brief ve segmentle yeniden açılır; brief veya segment değişince sıfırlanır. Hata sonrası **Tekrar dene**, temiz bir geçici taslakla başlar.

## Doğrulama

- [x] `make test` Docker’da geçer. `docker compose -p scc-keyless up --build -d` ile Go ve Vue derlenir. Nginx üzerinden ilk parça, son olaydan önce tarayıcıda görünür; üç alan da tamamlanır.
- [x] Docker Chromium’da klavyeyle İçerik’e gir, akış bitmeden Geri dön ve geç yanıtın ekranı değiştirmediğini doğrula. Tamamla, geri dön ve aynı taslağı yeni istek olmadan aç. Brief’i değiştir ve yeni istek gönderildiğini doğrula.
- [x] Tarayıcı akışını sahte ağ cevabı vermeden kontrol et: ayrı, geçici bir test kurulumunda gerçek akışı kes ve geri gelince **Tekrar dene** ile tamamla. Hata sırasında brief ve kitle kalır, geçici metin tamamlanmış görünmez. Uygulama testlerinde yanlış veya kesilmiş akışın `done` yerine hata verdiğini de doğrula.
- [x] Sonuçları bu dosyaya kaydet. Ancak kontroller geçerse [görevi](TASKS.md) kapat ve içerik dalına commit et.

**Kapsam:** Yeni paket, servis veya ayrı takip dizini yok. Gerçek Claude, kişiselleştirme ve önizleme/onay sonraki çekirdek işlerdir.

**Sonuç:** `make test` mevcut tek JSON yanıtıyla önce başarısız oldu, akış eklendikten sonra geçti. Docker Chromium, Nginx üzerinden üç alanda geçici metni, klavye odağını, akış iptalini, doğrulanmış taslağın yeniden kullanımını ve brief değişince yeni üretimi gösterdi. Dış portu olmayan ayrı Compose kurulumunda Go servisi ilk parçadan sonra durduruldu. Arayüz geçici taslağı temizledi; servis yeniden çalışınca klavyeyle yeniden deneme başarılı oldu. Ana demo çalışmaya devam etti.
