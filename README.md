# Smart Campaign Composer

Insider One case çalışması. Pazarlamacının brief’inden hedef kitle ve SMS/e-posta taslakları üretir. Pazarlamacı metinleri düzenleyip onaylar, sonra gönderimi başlatır ve canlı durumu izler. **Alıcılar sentetiktir; gerçek SMS veya e-posta gönderilmez.**

[Hızlı başlangıç](#hızlı-başlangıç) · [Demo](#beş-adımda-dene) · [Testler](#testler) · [Mimari](#mimari) · [Claude ve eval](#gerçek-claude-ile-dene) · [Sınırlamalar](#bilinen-sınırlamalar)

## Hızlı başlangıç

Docker ve Docker Compose çalışıyorken, klonladığın deponun kökünde:

```sh
docker compose up
```

[localhost:8080](http://localhost:8080) adresini aç. İlk açılış şemayı kurar, **3.000 sahte kullanıcıyı** ve alışveriş olaylarını ekler. Yerel Go, Node, PostgreSQL veya Claude anahtarı gerekmez. Anahtarsız mod için `.env` oluşturma. Ortamda anahtar varsa `ANTHROPIC_API_KEY= docker compose up` ile bu çalıştırmada devre dışı bırakabilirsin.

Sayfa açılmazsa `docker compose ps` ve `docker compose logs api db web` komutlarına bak. `docker compose down` servisi durdurur ve veriyi korur. `docker compose down -v` demo verisini siler; yalnız sıfırdan başlamak istiyorsan kullan.

## Beş adımda dene

**+ Yeni kampanya** seç. Üst çubukta **Claude devre dışı** anahtarsız modu, **Claude aktif** yapılandırılmış Claude modunu gösterir. Aktif rozeti anahtarın geçerli olduğunu doğrulamaz.

> Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.

| Adım | Ne yapacaksın? |
| --- | --- |
| **1. Brief** | Kampanyaya ad ver, örnek brief’i yapıştır ve **Kitleyi bul** seç. |
| **2. Kitle** | Taze kurulumun ilk gününde İstanbul örneği **23 kişi, 9 SMS, 16 e-posta** gösterir. Bu kanal sayılarının toplamı kişi sayısı değildir. Dil tablosundan kendi dilinde içerik alacak grupları seç; diğer uygun grupları hariç tut veya yedek dile yönlendir. **İçeriği oluştur** ile ilerle. |
| **3. İçerik** | SMS, e-posta konusu ve gövdesi ekranda parça parça görünür. **Taslaklar doğrulandı** yazısından sonra **Önizlemeye geç**. |
| **4. Önizleme ve onay** | Dil ve kanal seç, **Düzenle** ile metni değiştir. **+ Ad** veya **+ Soyad** ile yer tutucu ekleyebilirsin. **Onayla** metni doğrular ve kaydeder; gönderim başlatmaz. |
| **5. Gönderim** | **Gönderimi başlat** ile sahte gönderimi kuyruğa al. Kampanyalar ekranındaki **Gönderimi izle** aynı gönderime döner; yeni iş oluşturmaz. |

`Tab` ve `Enter` ile ilerleyebilirsin. **Taslak kaydedildi** durumunda sayfayı yenile veya listeden **Devam et** ile geri dön. Onaylanmamış taslak **Sil** ile kaldırılabilir. Mevcut veritabanındaki kullanıcılar ve kayan 30 günlük pencere nedeniyle örnek sayılar zamanla değişebilir.

### Bir de şunları dene

- **Geçersiz metin:** SMS’e `{{city}}` yazıp onayla. Hata ilgili alanda görünür, gönderim açılamaz. Metni düzeltip yeniden onayla.
- **Dil ve A/B:** Anahtarsız modda `Yeni koleksiyon için kısa bir tanıtım hazırla.` brief’i Kocaeli örneğini açar. Türkçe ve Fransızcayı seç, diğerleri için İngilizceyi yedek yap. **A/B varyantları oluştur** açıkken üç dilde toplam altı taslak oluşur. Dili bilinmeyenler ayrıca dahil edilmedikçe kapsam dışıdır.
- **Zamanlama:** Onaydan sonra **Zaman seç** ile gelecek bir yerel saat seç ve **Gönderimi zamanla** düğmesini kullan. Durum ekranı planı UTC olarak gösterir. Plan yeniden başlatmada korunur.
- **Retry ve kalıcı ret:** Uygulamayı durdurup `ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=retry-and-reject docker compose up` ile aç. Yeni onayda SMS metnini ve e-posta konusunu değiştir ki önceki kabul kayıtlarıyla eşleşmesin. SMS `429` sonrası yeniden denenir; e-posta kalıcı olarak reddedilir. **Hatasız demo** için `MOCK_DELIVERY_SCENARIO=none` kullan. Varsayılan modda geçici hata ve gecikme vardır; küçük kampanyada hata görünmesi garanti değildir.

## Testler

Yerelde Docker dışında Go veya Node kurulumu ve API anahtarı gerekmez.

| Komut | Kapsam |
| --- | --- |
| `make test` | Vitest ve gerçek PostgreSQL üzerinde Go testleri. Claude yerine yerel HTTP/SSE test sunucusu kullanır. |
| `make check` | Testlere ek olarak biçim, lint, tip ve derleme kontrolleri. |
| `make test-browser` | Yalıtılmış Docker Chromium ile brief → kitle → taslak → onay → sahte gönderim. Çalışan demo verisine ve portuna dokunmaz. |

CI teslimatın tamamlanmasını, tek denemeyi ve kanal limitlerini sınar. Makineye bağlı asgari hız hedefi ayrı ölçülür: `sh tests/compose/delivery-throughput.sh`.

[Hata yolları ve test kanıtları](docs/VERIFICATION.md) · [Case gereksinim haritası](docs/README.md) · [GitHub Actions workflow’u](.github/workflows/check.yml)

<details>
<summary>Make olmadan Go testleri ve ayrı kod kontrolleri</summary>

```sh
docker compose -f compose.test.yaml -p scc-review-test up --build --exit-code-from test --no-attach db
docker compose -f compose.test.yaml -p scc-review-test down --volumes
```

Bu yol Go/PostgreSQL süitini çalıştırır; Vitest’i içermez. İkinci komutu test başarısız olsa da çalıştır. `scc-review-test` adlı proje zaten varsa iki komutta da farklı bir ad kullan. Tarayıcı provası Make olmadan `sh tests/browser/run.sh` ile çalışır.

### Kod kontrolleri

`make lint`, `make typecheck` ve `make format-check` kontrolleri ayrı ayrı çalıştırır. `make test-frontend` yalnız frontend birim testlerini çalıştırır.

</details>

## Mimari

```text
Tarayıcı → Nginx / Vue → Go API → PostgreSQL
                            ├─ Claude veya anahtarsız üretici
                            └─ Kuyruk işçisi → sahte SMS/e-posta sağlayıcısı
```

| Sınır | Uygulama |
| --- | --- |
| **Claude çıktısı** | [Go bağdaştırıcısı](backend/internal/claude/) yapılandırılmış JSON alır. [Kitle doğrulayıcısı](backend/internal/audience/) desteklenen alanları parametreli PostgreSQL sorgusuna çevirir. Geçersiz tamamlanmış çıktıya en fazla iki düzeltme yapılır; ağ hatası, ret ve iptal bu döngüye girmez. |
| **İnsan onayı** | [Onay](backend/internal/approval/) metni ve yer tutucuları kontrol eder. Alıcıya özel son SMS en fazla **160**, konu en fazla **80** karakter olabilir. Önizlemeye göre SMS veya e-posta kitlesi büyürse yeniden önizleme gerekir. |
| **Teslimat** | [Kuyruk](backend/internal/delivery/) her işte son metni saklar ve sağlayıcı çağrısı öncesi kanal iznini yeniden kontrol eder. PostgreSQL kilidi tek aktif işçi sağlar. Kanal başına en fazla **32 eşzamanlı çağrı** ve kayan saniyede **100 çağrı başlangıcı**, iş başına en fazla **3 deneme**. Aynı işin denemeleri aynı anahtarı kullanır; daha önce kabul edilen aynı alıcı, kanal ve son içerik yeniden gönderilmez. |
| **Takip** | `/api/health` PostgreSQL erişimini ve işçi heartbeat’ini, `/api/metrics` kalıcı kanal sayaçlarını gösterir. Kampanya ekranı aynı kuyruğun canlı durumunu izler. |

[Kararlar ve alternatifler](docs/DECISIONS.md) · [Teslim kontrol listesi](docs/handoff/TASKS.md) · [AI oturum kayıtları](ai-sessions/README.md) · [Case](docs/CASE.md) · [Teslim e-postası](docs/EMAIL.md)

## Gerçek Claude ile dene

`.env.example` dosyasını `.env` olarak kopyala, `ANTHROPIC_API_KEY` değerini doldur ve `docker compose up` çalıştır. `.env` Git’e eklenmez. Varsayılan **`claude-haiku-5-5` / `low`**; `ANTHROPIC_MODEL` ve `ANTHROPIC_EFFORT` ile değiştirilebilir. Effort için `low`, `medium` ve `high` kabul edilir. Claude’a brief ve sistem yönergeleri gider; alıcı kayıtları gitmez. Yalnız sentetik brief kullan. Gönderim bu modda da sahtedir.

[Canlı API provasında](docs/VERIFICATION.md#canlı-claude-provaları) İstanbul brief’i **23 / 9 / 16** verdi; Türkçe bir taslak 7 parça ve doğrulanmış `done` ile tamamlandı. Geçersiz çıktı düzeltmesi canlı provada gerekmedi; yerel HTTP/SSE testleriyle ayrı sınandı.

### Eval

`make eval` API’ye bağlanmadan planı ve tahmini maliyeti gösterir. Bilinçli olarak gerçek çağrı yapmak için `.env` anahtarıyla `YES=1 EVAL_MAX_USD=1 make eval` çalıştır. `EVAL_MODELS` ile model/effort çiftlerini, `EVAL_LABEL` ile sonuç etiketini seçebilirsin.

[26 brief’lik canlı sonuçta](eval/results/2026-12-09-complex-catalog.md) Haiku low ve medium **43/44**, Sonnet low **44/44** geçti. 132 çağrının token kullanımından hesaplanan toplam maliyet **$0,184949**. Haiku low en düşük maliyetli seçenek olduğu için varsayılan kaldı. Sonnet’in tek farkı, desteklenen bir brief’te gereksiz açıklama istememesiydi. [İlk koşu](eval/results/2026-12-09-catalog.md) · [Yöntem ve örnekler](docs/content/PLAN.md#karmaşık-brief-katalog-evali)

## Bilinen sınırlamalar

- **Kitle sözlüğü dar:** Şehir veya şehir listesi ve son 1–365 gündeki sepet/satın alma davranışı desteklenir. Yaş, takvim ayı ve gruplar arası VEYA kapsam dışıdır. Anahtarsız mod yalnız bilinen katalog kurallarını veya Kocaeli örneğini kullanır; serbest brief’i Claude yorumlar.
- **Mock teslimat:** Ölçülen hız gerçek sağlayıcı garantisi değildir. Gerçek sağlayıcı, kullanıcı hesabı ve çok kiracılı çalışma yok. `429` yanıtı alındıktan hemen sonra süreç zorla öldürülürse henüz yazılmamış bekleme süresi kaybolabilir. Sonucu öğrenilemeyen son deneme **Belirsiz** kalır.
- **Mesaj biçimi:** SMS sınırı Unicode kod noktasıyla ölçülür; gerçek operatörün GSM-7/UCS-2 parça sayısı ve ücreti hesaplanmaz. Taslağın dilini ve pazarlama kalitesini insan kontrol eder.
- **Bonus sınırları:** Tek bir yedek dil seçilebilir. Zamanlanmış gönderim iptal edilemez veya yeniden planlanamaz. A/B tablosu teslimat durumunu sayar; etkileşim veya kazanan ölçmez. JSON metrikleri zaman serisi veya harici uyarı üretmez.
