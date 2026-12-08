# Smart Campaign Composer

Kampanya isteğinden hedef kitleye, akan taslağa, açık onaya ve sahte gönderime klavyeyle ilerleyebildiğin demo. Gerçek mesaj göndermez.

## Çalıştırma

Docker ve Docker Compose gerekir. Proje kökünde:

```sh
docker compose up
```

[http://localhost:8080](http://localhost:8080) adresini aç. [Örnek kampanya isteğini](docs/CASE.md) yaz, `Tab` ile **Kitleyi bul** düğmesine geç ve `Enter` ile gönder. İlk kurulumda arayüz segmenti, eşleşen iki kişiyi ve SMS ile e-postaya uygun birer kişiyi gösterir. Aynı önizleme sayıları onay adımında da görünür. Gönderim başlarken izin ve iletişim bilgileri yeniden kontrol edilir. Başka desteklenen istekler [örnek brief kataloğunda](backend/internal/audience/testdata/briefs.json) bulunur. `Tab` ve `Enter` ile **İçeriği oluştur** düğmesini etkinleştir; SMS, e-posta konusu ve gövdesi parça parça görünür. Taslak doğrulanınca **Önizlemeye geç**. Kitleyi kontrol et, SMS ve e-postayı düzenle ve **Onayla** düğmesini açıkça etkinleştir. Ardından **Gönderimi başlat** düğmesini etkinleştir. İlk gönderimde bir SMS ve bir e-posta işinin kuyruktan **Gönderildi** durumuna geçtiğini gör. Aynı içeriği yeni bir onayla gönderirsen, daha önce kabul edilmiş işler **Atlandı** olarak görünür. **Geri** önceki adıma döndürür; başlayan işleri durdurmaz. Go, Node veya API anahtarı kurman gerekmez.

### Kişiselleştirme

Önizlemede SMS, e-posta konusu veya gövdesine `{{first_name}}` ve `{{last_name}}` ekleyebilirsin. Onay kontrolü uygun alıcıların kendi ad ve soyadıyla oluşan en uzun SMS’i ve e-posta konusunu gösterir. Bir alıcının kullanılan adı veya soyadı eksikse, ya da sınır aşılırsa, metni düzeltip tekrar onayla. Gönderim başlatılırken aynı kontrol güncel verilerle tekrarlanır; başarısızsa hiçbir iş açılmaz. Son metin iş kaydında sabit kalır ve tekrar denemede değişmez.

Durdurmak için `docker compose down` çalıştır. PostgreSQL verileri `campaign-db` adlı Docker volume’da kalır. Başlangıç verisi mevcut volume’a tekrar eklenmez. `docker compose down -v` bu verileri siler.

### Gönderim hatasını ve yeniden denemeyi göster

```sh
ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=retry-and-reject docker compose up --build
```

Örnek brief’le mesajları onayla ve **Gönderimi başlat**. İlk SMS denemesi `429` alır. Canlı ekranda **Yeniden deneme bekliyor: 1**, ardından **Gönderildi: 1** ve **Başarısız: 1** görünür. SMS ikinci denemede kabul edilir; e-posta kalıcı olarak reddedilir. `/api/metrics`, bu gönderim için iki SMS ve bir e-posta denemesi ekler.

Daha önce aynı SMS kabul edildiyse uygulama onu **Atlandı** olarak gösterir. Senaryoyu görmek için yeni bir SMS metni onayla. Varsayılan anahtarsız başarı moduna dönmek için çalışan komutu `Ctrl+C` ile durdur ve `ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO= docker compose up` çalıştır. Veritabanını silmen gerekmez.

### Claude ile çalıştırma

Anahtarsız mod katalogdaki brief’leri ve sabit taslağı kullanır. Claude’u etkinleştirmek için `.env.example` dosyasını `.env` olarak kopyala ve `ANTHROPIC_API_KEY` değerini doldur. Ardından `docker compose up --build` çalıştır. `.env` Git’e eklenmez; anahtar yalnız Go servisine iletilir. Brief’e kişisel veri ekleme: Claude’a brief ile ilgili sistem yönergesi gider, alıcı kayıtları ve kanal izinleri gitmez. Gönderim yine sahtedir.

Claude Haiku 5.5 (`low`) kitle kuralını ve akan taslağı üretir. Sağlayıcı hatasında uygulama sahte sonuca geçmez; kullanıcı tekrar deneyebilir.

**Canlı doğrulama:** İzole Docker Compose kurulumunda, [katalogdaki `case` brief’i](backend/internal/audience/testdata/briefs.json) için Nginx ve Go üzerinden bir kitle ve bir taslak isteği çalıştırıldı. Kitle, beklenen İstanbul ve son 30 günlük sepet/satın alma kurallarıyla 2 sahte kullanıcı buldu. Taslak akışında 13 `delta` olayı `done` olayından önce geldi. Birleştirilen parçalar nihai taslakla aynıydı: SMS 110, e-posta konusu 47, gövde 163 karakter. Bu tek çalıştırmada ilk parça yaklaşık 5,7 saniyede, `done` yaklaşık 6,2 saniyede geldi. Onay veya gönderim isteği yapılmadı. Bu kontrol bir model karşılaştırması değildir.

## Test

```sh
make test
```

Testler ayrı bir Compose projesinde gerçek, geçici bir PostgreSQL başlatır ve bitince kaldırır. Çalışan demo veritabanı kullanılmaz. Sahte sağlayıcı gecikme, geçici hata, kalıcı ret, `429` ve kabulden sonra yanıt kaybı senaryolarıyla doğrulanır. Claude bağdaştırıcısı yerel HTTP test sunucusuyla test edilir. Yerel Go, Node veya API anahtarı gerekmez.

## Kod kontrolleri

Aşağıdaki komutlar Go veya Node kurmadan Docker içinde çalışır:

| Komut | Arayüz | Sunucu |
| --- | --- | --- |
| `make lint` | Vue ve TypeScript için ESLint; uyarılar hata sayılır | `go vet` |
| `make format-check` | Prettier ile biçimi kontrol eder | `gofmt` ile biçimi kontrol eder |
| `make format` | Prettier kaynak dosyalarını biçimlendirir | `gofmt` kaynak dosyalarını biçimlendirir |
| `make typecheck` | `vue-tsc` ile Vue şablonlarını ve TypeScript’i denetler | `go build ./...` ile tüm paketleri derler |
| `make check` | Biçim, lint ve tip denetimini çalıştırır | Biçim, lint, derleme ve testleri çalıştırır |

## Mimari

Nginx, derlenmiş Vue arayüzünü sunar ve `/api/` isteklerini Go servisine iletir. Go servisi girdiyi ve model çıktısını doğrular. Taslak parçaları tek HTTP yanıtında satır satır JSON olarak akar. Sunucu, SMS için 160 ve e-posta konusu için 80 karakter sınırını kontrol ettikten sonra tamamlanma olayı gönderir. Gönderim işçisi onaylı metni kullanır, kanal izinlerini uygular ve işleri sahte sağlayıcıya iletir. Onaylar, kuyruk, deneme bilgileri ve sahte sağlayıcının kabul kayıtları PostgreSQL’de saklanır. SMS ve e-posta, yeniden denemeler dahil ayrı ayrı saniyede en fazla 100 çağrı başlatır. Geçici hatalar en fazla iki kez yeniden denenir; `429` daha uzun bekleme istiyorsa o süreye uyulur. Arayüz durum sayaçlarını sunucudan alır. Bkz. [altyapı kararları](docs/infra/DECISIONS.md) ve [gönderim kararları](docs/delivery/DECISIONS.md).

## Sağlık ve gönderim ölçümleri

```sh
curl -fsS http://localhost:8080/api/health
curl -fsS http://localhost:8080/api/metrics
```

`/api/health`, Go servisinin PostgreSQL’e erişimini ölçer; Claude’a veya sahte sağlayıcıya çağrı yapmaz. `/api/metrics`, SMS ve e-posta için ayrı JSON nesneleri döndürür. `queued` ilk denemeyi bekleyen, `processing` işlenen, `retrying` otomatik yeniden deneme bekleyen işleri sayar. `sent`, `failed`, `uncertain` ve `skipped` birbiriyle örtüşmeyen sonuçlardır. `reserved_attempts` ayrılan sağlayıcı denemelerini sayar; kabul edilen mesajların sayısı değildir. Sayaçlar PostgreSQL’den okunur ve servis yeniden başlatıldığında sıfırlanmaz. PostgreSQL erişilemezse iki uç nokta da `503` döndürür.

Gönderim ekranı durum okunamadığında son bilinen sayaçları korur. **Durumu tekrar al** yalnızca aynı gönderimin durumunu okur. Yeni gönderim başlatmaz.

## Bilinen sınırlamalar

- Sahte segment üreticisi katalogdaki örnek brief’leri tanır ve belirsiz veya desteklenmeyen istek için açıklama ister. Sahte içerik üreticisi sabit taslak verir. PostgreSQL’deki 3.000 sahte alıcı ve alışveriş olayları aynı kuralla önizlenir ve gönderim için seçilir. Seed olayları ilk kurulum anına göre tarihlenir; zaman penceresi ilerledikçe örnek eşleşme sayısı değişebilir.
- Gönderim kuyruğunu tek Go işçisi işler. Saniyede 100 çağrı kanal başına üst sınırdır; işçi bu hızı garanti etmez. Yükseltme öncesinden kalan belirsiz işler otomatik gönderilmez. Birebir aynı mesaj için bilinçli tekrar gönderim seçeneği henüz yoktur. Sağlık kontrolü işçinin ilerlediğini ölçmez. Ölçüm uç noktası anlık toplamları verir; zaman serisi ve uyarı sistemi yoktur.
