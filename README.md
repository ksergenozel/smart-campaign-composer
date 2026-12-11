# Smart Campaign Composer

Pazarlamacı bir kampanya brief’i yazar; uygulama hedef kitleyi önizler, SMS ve e-posta taslaklarını oluşturur, insan onayından sonra gönderimi kuyruğa alır ve sonucu canlı gösterir. **Alıcılar sentetiktir; gerçek SMS veya e-posta gönderilmez.**

![Zamanlanmış ve taslak kampanyaların olduğu listeden yeni kampanya açılır. Claude dört koşullu segmenti çıkarır ve iki dilde A/B taslakları yazar. Kullanıcı kişiselleştirilmiş SMS’i inceler, onaylar ve 63 sahte gönderimin sonucunu izler. Liste tamamlanan, zamanlanan ve taslak kampanyalarla biter.](docs/assets/journey.gif)

<sub>Claude açıkken tek kampanya baştan sona kaydedildi.</sub>

<table>
<tr>
<td width="33%"><img src="docs/assets/list.png" alt="Kampanya listesi, soldan sağa: çok dilli sepet hatırlatması tamamlandı, erken erişim zamanlandı, yeni koleksiyon lansmanı taslak"></td>
<td width="33%"><img src="docs/assets/segment.png" alt="Kocaeli ve üç davranış koşulunu sağlayan 81 kişilik kitle; 69 kişi SMS’e, 81 kişi e-postaya uygun"></td>
<td width="33%"><img src="docs/assets/drafts.png" alt="Dört taslak hazır; Fransızca A ve B kartları SMS ve e-posta metinlerini yan yana gösteriyor"></td>
</tr>
<tr>
<td><b>Kampanyalar.</b> Durum onay, plan saati ve iş sonuçlarından sunucuda hesaplanır.</td>
<td><b>Segment.</b> Sunucu Claude’un önerdiği kuralları doğrular ve eşleşen 81 kişiyi PostgreSQL’den sayar.</td>
<td><b>Taslaklar.</b> Her dil ve varyant ayrı akışla yazılır ve sunucuda doğrulanır; GIF yazım anını gösterir.</td>
</tr>
<tr>
<td><img src="docs/assets/preview.png" alt="Önizleme ve onay: dil yönlendirmesi tablosu ve Türkçe SMS önizlemesi; A varyantı örnek alıcıya Ahmet diye hitap ediyor"></td>
<td><img src="docs/assets/delivery.png" alt="Gönderim ekranında 63 sahte mesaj gönderildi; başarısız, belirsiz ve atlanan iş sayısı sıfır"></td>
<td><img src="docs/assets/summary.png" alt="Kampanya özeti: brief, dört segment koşulu ve eşleşen kişi sayıları, gönderimden sonra salt okunur"></td>
</tr>
<tr>
<td><b>Önizleme ve onay.</b> Uzunluklar her alıcının adıyla oluşan son metinde ölçülür.</td>
<td><b>Canlı gönderim.</b> Kuyruk kanal başına 100/sn sınırla çalışır; A/B sonuçları ayrı izlenir.</td>
<td><b>Kampanya özeti.</b> Gönderilen kampanyanın brief’i, kitlesi, ayarları ve onaylanan metinleri salt okunur kalır.</td>
</tr>
</table>

[Hızlı başlangıç](#hızlı-başlangıç) · [Demo](#beş-adımda-dene) · [Mimari](#mimari) · [LLM modları](#llm-modları) · [Testler](#testler) · [Eval ve ölçümler](#eval-ve-ölçümler) · [Sınırlamalar](#bilinen-sınırlamalar) · [Belge rehberi](#belge-rehberi)

## Case ne istiyor?

[Case metni](docs/CASE.md) ürün beklentilerini, [teslim e-postası](docs/EMAIL.md) teslim biçimini ve değerlendirme ölçütlerini tanımlar. Çekirdek beklenti, Claude’un önerisini kontrollü bir gönderime dönüştürmektir:

1. Brief’ten yapılandırılmış bir segment çıkar, sunucuda doğrula ve eşleşen kişi sayısını göster.
2. SMS ve e-posta taslaklarını ekrana akıt. Düzenleme, kişiselleştirme, karakter sınırları ve açık insan onayı sağla.
3. Yalnız izinli kanallara, tekrarları engelleyen ve kanal başına saniyede en fazla 100 çağrı başlatan bir kuyrukla sahte gönderim yap. Durumu, sağlık kontrolünü ve metrikleri göster.

Çözüm Vue, Go ve Claude API kullanır. Kurulum tek Compose komutuyla açılır; testler API anahtarı olmadan çalışır. Zamanlama, dil yönlendirmesi, A/B varyantları ve CI da değerlendirmeye hazırdır.

## Hızlı başlangıç

Docker ve Docker Compose çalışıyorken, klonladığın deponun kökünde:

```sh
docker compose up
```

[localhost:8080](http://localhost:8080) adresini aç. İlk açılış şemayı kurar, **5.000 sentetik kullanıcıyı** ve alışveriş olaylarını ekler. Yerel Go, Node, PostgreSQL veya Claude anahtarı gerekmez. Anahtarsız mod için `.env` oluşturma. Ortamda anahtar varsa `ANTHROPIC_API_KEY= docker compose up` ile bu çalıştırmada devre dışı bırakabilirsin.

Sayfa açılmazsa `docker compose ps` ve `docker compose logs api db web` komutlarına bak. `docker compose down` servisi durdurur ve veriyi korur. `docker compose down -v` demo verisini siler; yalnız sıfırdan başlamak istiyorsan kullan.

## Beş adımda dene

**+ Yeni Kampanya** seç. Brief ekranındaki **Örnek Brief’ler** listesinden **Sepet hatırlatması** kartını seç ya da aşağıdaki case brief’ini kendin yaz. Üst çubuktaki **Claude: Devre Dışı** rozeti anahtarsız demoyu, **Claude: Aktif** rozeti Claude için bir anahtar ayarlandığını gösterir. Rozet bir bağlantı testi değildir.

> Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.

| Adım | Ne yapacaksın? |
| --- | --- |
| **1. Brief** | Kampanyaya ad ver, bir örnek seç veya brief’i yaz ve **Kitleyi Bul** seç. Örnek seçildiğinde kampanya adı boşsa örneğin adı kullanılır. |
| **2. Kitle** | Taze kurulumun ilk gününde İstanbul örneği **23 kişi, 9 SMS, 16 e-posta** gösterir. Bu kanal sayılarının toplamı kişi sayısı değildir. SMS ve e-posta seçeneklerinden en az birini seç. Claude brief’te istenen kanalları önerebilir; son seçim sana aittir. Dil tablosundan kendi dilinde içerik alacak grupları seç; seçilmeyen gruplara varsayılan olarak gönderim yapılmaz. İstersen onları yedek dile yönlendir. **İçeriği Oluştur** ile ilerle. |
| **3. İçerik** | Yalnız seçilen kanalların taslak alanları ekranda parça parça görünür. Her dil/varyant ayrı istekle yazılır; aynı anda en fazla üç taslak yazılır, diğerleri **Sırada** bekler. **Taslaklar doğrulandı** yazısından sonra **Önizlemeye Geç**. |
| **4. Önizleme ve Onay** | Dil ve kanal seç, **Düzenle** ile metni değiştir. **+ Ad** veya **+ Soyad** ile yer tutucu ekleyebilirsin. **Onayla** seçilen kanalları ve metinlerini doğrular ve kaydeder; gönderim başlatmaz. |
| **5. Gönderim** | **Gönderimi Başlat** ile sahte gönderimi kuyruğa al. Yedi durum sayacı sabit kalır; değeri 0 olanlar soluk görünür. Kampanya kartındaki **Gönderimi İzle** aynı gönderime döner; yeni iş oluşturmaz. |

`Tab` ve `Enter` ile ilerleyebilirsin. **Taslak kaydedildi** durumunda sayfayı yenile veya kampanya kartından **Devam Et** ile geri dön. Kartlar ekran genişliğine göre üç, iki veya tek sütunda görünür. Kart durumu **Taslak**, **Onaylandı**, **Zamanlandı**, **Gönderiliyor**, **Tamamlandı** veya **Sorunlarla Tamamlandı** olur; sunucu bunu onay, plan saati ve iş durumlarından hesaplar. Onaylanmamış taslağı **Sil** ile kaldırabilirsin. Mevcut veritabanındaki kullanıcılar ve kayan 30 günlük pencere nedeniyle örnek sayılar zamanla değişebilir.

### Bir de şunları dene

- **Geniş kitle:** Anahtarsız modda `Samsun’daki müşterilere yeni koleksiyonu duyur.` brief’ini yaz. Taze kurulum **350 kişi** eşleştirir: **250 SMS**, **300 e-posta**. Türkçeyi ve iki kanalı seçtiğinde kuyruk **550 sahte mesaj** işler. Bir kişi iki kanala da uygun olabilir. Bu uçtan uca demo, aşağıdaki 2.000 işlik yük ölçümünden ayrıdır.
- **Dil ve A/B:** **Çok dilli sepet hatırlatması** örneği Kocaeli’de sepetini unutan, beş dil grubuna dağılmış bir kitle açar (4 koşul). Türkçe ve Fransızcayı seç, diğerleri için İngilizceyi yedek yap. **A/B varyantları oluştur** seçiliyken üç dilde toplam altı taslak oluşur. Dili bilinmeyenler ayrıca dahil edilmedikçe kapsam dışıdır.
- **Diğer örnekler:** **Kayıp müşteriyi geri kazan** üç şehri ve dört davranış koşulunu birleştirir (5 koşul: son 90 günde alan, son 30 günde almayan, son 45 günde sepete ekleyen, son 7 günde sepete dönmeyen). **Sadık müşteriye erken erişim** son 30 günde hem alışveriş hem sepet hareketi olanları, **Yeni koleksiyon lansmanı** yakın zamanda alışveriş veya sepet hareketi olmayan geniş Samsun kitlesini seçer. Her örnek anahtarsız modda kendi kuralını ve taslak şablonunu açar; Claude modunda brief’i Claude yorumlar.
- **Zamanlama:** Onaydan sonra **Zaman Seç** ile tarayıcının saat diliminde bir gelecek tarih ve saat gir. Saat dilimi giriş etiketinde görünür. **Gönderimi Zamanla** seçtiğinde tarayıcı `POST /api/deliveries` isteğinde `approval_id` ve UTC’ye çevrilmiş `scheduled_at` gönderir. Örneğin, İstanbul’da `10 Aralık 2026 12:45`, API’ye `2026-12-10T09:45:00.000Z` olarak gider; durum ekranında önce `10.12.2026 12:45 · Europe/Istanbul`, altında `2026-12-10 09:45 UTC` görünür.
  - Sunucu, yeni planın gelecekte olduğunu PostgreSQL saatiyle doğrular. Alıcıları ve kişiselleştirilmiş metinleri planlama anında belirler; planı ve işlerin ilk deneme zamanını `timestamptz` olarak aynı işlemde kaydeder. İşçi planlanan andan önce işe başlamaz ve her denemeden önce kanal iznini yeniden kontrol eder. API kapalıyken saat geçerse bekleyen işler yeniden başlatıldıktan sonra işlenir. [Zamanlama kuralları](docs/delivery/SPEC.md#bonus-tek-seferlik-zamanlanmış-gönderim) · [Yeniden başlatma provası](tests/compose/scheduled-restart.sh).
- **Hata provası:** [Geçersiz metin ve sağlayıcı hatası örnekleri](#hata-senaryoları) onay ve teslimatın nasıl davrandığını gösterir.

## Mimari

[Docker Compose](compose.yaml) üç servis başlatır: `web` (Nginx), `api` (Go) ve `db` (PostgreSQL). Nginx, Vue uygulamasını sunar ve `/api` isteklerini Go’ya iletir. Go HTTP API’si, kuyruk işçisi ve sahte gönderim sağlayıcısı aynı süreçte çalışır. PostgreSQL hem uygulama verisini hem teslimat kuyruğunu tutar.

```mermaid
flowchart TB
    Vue["Tarayıcı · Vue uygulaması"]
    Web["web · Nginx"]
    DB[("db · PostgreSQL")]
    Claude["Harici Claude API"]

    subgraph Backend [api · Go süreci]
        API["Go HTTP API"]
        Demo["Anahtarsız demo üreticisi"]
        Adapter["Claude bağdaştırıcısı"]
        Worker["Kuyruk işçisi"]
        Mock["Sahte SMS ve e-posta sağlayıcısı"]
    end

    Vue <-->|"Arayüz ve API"| Web
    Web <-->|"HTTP ve NDJSON taslak akışı"| API
    API -->|"Anahtar yoksa"| Demo
    API -->|"Anahtar varsa"| Adapter
    Adapter <-->|"HTTPS; taslak için SSE"| Claude
    API <-->|"Kitle, kampanya, onay ve kuyruk"| DB
    Worker <-->|"İşleri alır ve durumu yazar"| DB
    Worker -->|"Onaylı mesaj"| Mock
    Mock -->|"Kabul kaydı"| DB
```

| Sınır | Nasıl çalışır? |
| --- | --- |
| **Kitle ve taslak** | [Kitle doğrulayıcısı](backend/internal/audience/) desteklenen kuralları parametreli PostgreSQL sorgusuna çevirir. Model çıktısı SQL olarak çalıştırılmaz. [Taslak API’si](backend/internal/draft/) içerik parçalarını NDJSON ile iletir ve yalnız doğrulanmış taslağı tamamlanmış olarak işaretler. |
| **İnsan onayı** | [Onay](backend/internal/approval/) seçilen kanalları saklar ve yalnız bu kanalların yer tutucularını ve kişiselleştirilmiş metin sınırlarını kontrol eder: SMS **160**, e-posta konusu **80** karakter. Kanal kitlesi önizlemeye göre büyürse yeniden önizleme gerekir. Onay gönderim başlatmaz; kullanıcı ayrıca başlatır veya zamanlar. |
| **Kuyruk ve teslimat** | [Kuyruk](backend/internal/delivery/) alıcıya özel son metni saklar. Tek aktif işçi sağlayıcı çağrısından önce kanal iznini tekrar kontrol eder. Kanal başına sınır **32 eşzamanlı çağrı** ve kayan bir saniyede **100 çağrı başlangıcı**; iş başına en fazla **3 deneme**. Aynı iş aynı anahtarı kullanır. Daha önce kabul edilen aynı alıcı, kanal ve içerik yeniden gönderilmez. |
| **Takip** | Vue, `/api/deliveries/{id}` adresini periyodik sorgular. `/api/health` veritabanı erişimini ve işçinin güncelliğini, `/api/metrics` kanal sayaçlarını gösterir. |

### Kod haritası

- **Frontend:** [Kampanya listesi](frontend/src/App.vue) düzenleyiciyi açar. [Kampanya düzenleyicisi](frontend/src/CampaignEditor.vue) beş adımı yönetir; ekran parçaları [`components/`](frontend/src/components/), API istemcileri [`api/`](frontend/src/api/) altındadır. [Taslak istemcisi](frontend/src/api/drafts.ts) NDJSON akışını okur.
- **Backend:** [API giriş noktası](backend/cmd/api/main.go) HTTP uçlarını kaydeder ve kuyruk işçisini başlatır. İş kuralları [`audience/`](backend/internal/audience/) (kitle), [`draft/`](backend/internal/draft/) (taslak akışı), [`approval/`](backend/internal/approval/) (onay) ve [`delivery/`](backend/internal/delivery/) (kuyruk, işçi ve sahte gönderim) paketlerindedir. [Claude bağdaştırıcısı](backend/internal/claude/) harici model çağrılarını yönetir.

## LLM modları

| Davranış | Anahtarsız demo | Gerçek Claude |
| --- | --- | --- |
| **Seçim** | `ANTHROPIC_API_KEY` boş. Go içinde yerel üretim çalışır. | `ANTHROPIC_API_KEY` dolu. Go, Anthropic API’sine bağlanır. |
| **Kitle** | Bilinen brief’leri katalog kurallarına eşler. Katalog dışı istek Kocaeli örneğine döner. Kişi sayısı PostgreSQL’den hesaplanır; kanal önerisi üretilmez. | Brief’i desteklenen koşullara çevirir; açıkça istenen kanalları ayrı önerebilir. Go, kuralı doğrular ve kişi sayısını PostgreSQL’den hesaplar. Öneri eşleşmeyi değiştirmez. |
| **SMS ve e-posta** | Brief’e göre hazır metin seçer ve parça parça iletir. | Brief, hedef dil ve varyanta göre metin üretir. Go, Claude’un SSE akışından metin parçalarını ayıklar ve tarayıcıya NDJSON olayları olarak gönderir. |

İki modda da onay, kişiselleştirme, kuyruk ve teslimat kuralları aynıdır. **Her iki modda da SMS ve e-posta sağlayıcısı sahtedir.** Go entegrasyon testlerindeki yerel HTTP/SSE sunucusu ise anahtarsız demo üreticisinden ayrıdır: gerçek Claude bağdaştırıcısını dış API’ye çıkmadan sınar.

### Gerçek Claude ile dene

[`.env.example`](.env.example) dosyasını `.env` olarak kopyala. Kendi Claude API anahtarını yerel dosyaya gir ve `docker compose up` çalıştır. `.env` Git’e eklenmez. Örneğin:

```dotenv
ANTHROPIC_API_KEY=<kendi-api-anahtarın>
ANTHROPIC_MODEL=claude-haiku-5-5
ANTHROPIC_EFFORT=low
```

Varsayılan model **Haiku 5.5**, effort **`low`**. Modeli değiştirmek için `ANTHROPIC_MODEL` değerine hesabının erişebildiği bir model kimliği yaz (ör. `claude-sonnet-5-5`). `ANTHROPIC_EFFORT` için `low`, `medium` veya `high` seç ve Compose’u yeniden başlat. [Varsayılanın gerekçesi](#eval-ve-ölçümler) ölçüm sonuçlarında.

**Mesaj dili ayrı bir seçimdir.** Uygulamada kitle önizlemesinden sonra **Gönderim Dillerini Seç** bölümünden Türkçe, İngilizce, Fransızca, İtalyanca veya Almancayı seç. Kalan grupları hariç tutabilir ya da bir yedek dile yönlendirebilirsin. Dil kampanyaya göre belirlenir; `.env` ile ayarlanmaz.

Claude’a brief ve üretim yönergeleri gider; alıcı kayıtları gönderilmez. Canlı denemede sentetik brief kullan.

### README görselleri

Baştaki GIF ve altı ekran görüntüsü `make journey` ile üretilir. Komut `.env` içindeki anahtarla portsuz, geçici bir Compose projesi kurar. Arayüzden üç kampanya oluşturur ve birinin brief’ten gönderime kadar olan akışını kaydeder. Görseller yalnız tüm kontroller geçerse [`docs/assets/`](docs/assets/) altında yenilenir. Anahtar yoksa komut açık hatayla durur. Örnek kampanyalar ürünün başlangıç verisine eklenmez; çalışan demo değişmez.

## Testler

Testler Docker içinde ve API anahtarı olmadan çalışır. Aşağıdaki komutlar için `make` gerekir; yerelde Go veya Node kurulumu gerekmez.

| Komut | Kapsam |
| --- | --- |
| `make test` | Vitest ve gerçek PostgreSQL üzerinde Go testleri. Claude entegrasyonu yerel HTTP/SSE yanıtlarıyla sınanır. |
| `make check` | Testlere ek olarak biçim, lint, tip ve derleme kontrolleri. GitHub Actions bu komutu çalıştırır. |
| `make test-browser` | Yalıtılmış Docker Chromium ile brief → kitle → taslak → onay → sahte gönderim. Yerel plan saatini, duyarlı kampanya kartlarını ve 550 mesajlık demoyu da kapsar. Çalışan demo verisine ve portuna dokunmaz. |
| `make journey` | [README görsellerini](#readme-görselleri) Claude açıkken yeniden üretir. Anahtar ister; test değildir. |

CI, gönderimin tamamlanmasını, hatasız yük senaryosunda işlerin tek denemede bitmesini ve kanal limitlerini sınar. Makineye bağlı asgari hız hedefi ayrı ölçülür: `sh tests/compose/delivery-throughput.sh`.

[Hata yolları ve test kanıtları](docs/VERIFICATION.md) · [Case gereksinim haritası](docs/README.md) · [GitHub Actions workflow’u](.github/workflows/check.yml)

### Make olmadan test

```sh
# Go ve PostgreSQL
project="scc-review-test-$$"
docker compose -f compose.test.yaml -p "$project" up --build --exit-code-from test --no-attach db
docker compose -f compose.test.yaml -p "$project" down --volumes

# Vitest
docker build --target source -t smart-campaign-composer-frontend-tools frontend
docker run --rm smart-campaign-composer-frontend-tools npm test
```

Go testleri başarısız olsa da `down --volumes` komutuyla geçici test projesini temizle. Tarayıcı provası Make olmadan `sh tests/browser/run.sh` ile çalışır.

### Kod kontrolleri

`make lint`, `make typecheck` ve `make format-check` kontrolleri ayrı ayrı çalıştırır. `make test-frontend` yalnız frontend birim testlerini çalıştırır.

## Eval ve ölçümler

### Brief kataloğu

- [Anahtarsız demo kataloğu](backend/internal/audience/testdata/briefs.json): Hazır brief’ler ve beklenen segmentler. Demo, bu örnekleri ve [ayrı Samsun brief’ini](#bir-de-şunları-dene) eşler; kitleyi PostgreSQL’de hesaplar.
- [Eval’e eklenen brief’ler](backend/cmd/eval/testdata/briefs.json): İlk kataloğa karmaşık kitle koşulları, desteklenmeyen istekler ve brief dışı teklif vakaları ekler. Eval, beklenen kitle kuralını veya açıklama isteğini ve taslak kontrollerini ölçer. Pazarlama kalitesini ölçmez.

### Model karşılaştırması

[26 brief’lik canlı eval](eval/results/2026-12-09-complex-catalog.md) her ayar için 26 kitle ve 18 taslak işlemi çalıştırdı:

| Model | Effort | Kitle | Taslak | Token maliyeti |
| --- | --- | ---: | ---: | ---: |
| **Haiku 5.5** | **low** | 25/26 | 18/18 | 0,013854 USD |
| Haiku 5.5 | medium | 25/26 | 18/18 | 0,017541 USD |
| Sonnet 5.5 | low | 26/26 | 18/18 | 0,153554 USD |

İki Haiku ayarı aynı desteklenen brief için gereksiz açıklama istedi; Sonnet beklenen kuralı çıkardı. Haiku medium bu koşuda ek doğruluk sağlamadı. **Haiku low** ölçülen en düşük maliyetle aynı Haiku skorunu verdiği için varsayılan kaldı. 132 çağrının toplam token maliyeti 0,184949 USD; bu fatura tutarı veya genel kalite garantisi değildir. [İlk koşu](eval/results/2026-12-09-catalog.md) · [Yöntem ve beklenen sonuçlar](docs/content/PLAN.md#karmaşık-brief-katalog-evali)

```sh
make eval                         # Anahtarsız plan ve maliyet tahmini
YES=1 EVAL_MAX_USD=1 make eval     # .env anahtarıyla ücretli çağrılara izin verir
```

`EVAL_MODELS` ile karşılaştırılacak model/effort çiftlerini, `EVAL_LABEL` ile sonuç etiketini seçebilirsin. Eval bütçesi çağrı öncesi tahmine dayanır; kesin fatura sınırı değildir.

### Uygulama provaları

| Prova | Gözlenen sonuç |
| --- | --- |
| [Canlı Claude API](docs/VERIFICATION.md#canlı-claude-provaları) | Beş örnek brief, anahtarsız modla aynı kuralları ve sayıları verdi (İstanbul **23 kişi / 9 SMS / 16 e-posta**). Kocaeli’de Fransızca ve Türkçe A/B taslakları 17 sn’de üretildi; 10 Claude çağrısının hepsi ilk denemede geçerliydi. Onaydan sonra **91 sahte teslimat** tamamlandı. |
| [Geniş demo](docs/audience/PLAN.md#geniş-demo-kitlesi) | Chromium, 350 kişilik segmentten **250 SMS ve 300 e-posta** teslimatını doğruladı. Her iş tek denemede tamamlandı. |
| [Sahte sağlayıcı yük ölçümü](docs/VERIFICATION.md#sahte-sağlayıcı-kapasite-ölçümü) | Hatasız koşuda 1.000 SMS ve 1.000 e-posta tek denemede başarıyla tamamlandı. **96,44 SMS/sn**, **97,36 e-posta/sn**, toplam **10,414 sn**. Yerel ölçüm, gerçek operatör kapasitesini temsil etmez. |

## Hata senaryoları

| Durum | Uygulama ne yapar? |
| --- | --- |
| Brief belirsiz veya kitle kuralı desteklenmiyor | Gerçek mod açıklama ister veya geçersiz sonucu reddeder. Doğrulanmış kural olmadan önizleme kaydedilmez. |
| Claude normal biçimde bitirir ama çıktı geçersizdir | En fazla iki düzeltme istenir. Ağ hatası, sağlayıcı reddi ve iptal bu döngüyü başlatmaz. Kesik akış tamamlanmış taslak sayılmaz; sağlayıcı hatasında demo moduna gizli geçiş yoktur. |
| Düzenleme geçersizdir veya kişiselleştirme sınırı aşar | Onay durur ve ilgili alan hata gösterir. Denemek için SMS’e `{{city}}` ekle, onayla, sonra düzelt. |
| Sağlayıcı `429` veya kalıcı ret döndürür | Geçici hata süre ve deneme bütçesiyle yeniden denenir. Kalıcı ret sonlandırılır. İşçi her denemeden önce kanal iznini yeniden denetler. |
| Gönderim zaten açılmıştır veya önceki denemenin sonucu belirsizdir | Aynı onayı tekrar başlatmak yeni iş üretmez. İşçi kalıcı sağlayıcı kabulünü denetler; doğrulanamayan son deneme **Sonucu Belirsiz** kalır. |

Sağlayıcı hatasını tekrarlanabilir biçimde görmek için demoyu şu komutla yeniden aç:

```sh
ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=retry-and-reject docker compose up
```

Yeni bir onayda SMS metnini ve e-posta konusunu değiştir ki önceki kabul kayıtlarıyla eşleşmesin. SMS `429` sonrası yeniden denenir; e-posta kalıcı olarak reddedilir. Hatasız gösterim için `MOCK_DELIVERY_SCENARIO=none` kullan. Varsayılan ayar gecikme ve düşük oranlı geçici hata üretir. Daha fazla örnek için [test kanıtları](docs/VERIFICATION.md#hata-senaryoları).

## Bilinen sınırlamalar

- **Kitle sözlüğü dar:** Şehir veya şehir listesi ve son 1–365 gündeki sepet/satın alma davranışı desteklenir. Yaş, takvim ayı ve gruplar arası VEYA kapsam dışıdır. Anahtarsız mod yalnız bilinen katalog kurallarını veya Kocaeli örneğini kullanır; serbest brief’i Claude yorumlar.
- **Mock teslimat:** Ölçülen hız gerçek sağlayıcı garantisi değildir. Gerçek sağlayıcı, kullanıcı hesabı ve çok kiracılı çalışma yok. `429` yanıtı alındıktan hemen sonra süreç zorla öldürülürse henüz yazılmamış bekleme süresi kaybolabilir. Sonucu öğrenilemeyen son deneme **Belirsiz** kalır.
- **SMS kodlaması:** Uygulama, case’teki 160 karakter sınırını Unicode karakter sayısıyla uygular. Gerçek SMS’te parça sayısı kodlamaya bağlıdır. GSM-7 tek SMS’te 160 birim alır; `€ [ ] { } ~ ^ \ |` 2 birim sayılır. Türkçe tablo kullanıldığında tek SMS sınırı 155 birime düşer ve `ç ş ğ ı İ Ş Ğ` 2 birim sayılır. GSM tablolarında olmayan tek bir karakter, örneğin emoji veya kıvrık tırnak, tüm mesajı UCS-2’ye geçirir ve sınırı 70’e indirir. Bu nedenle onaydan geçen 160 karakterlik bir SMS gerçek sağlayıcıda birden fazla parça olabilir. [3GPP TS 23.038](https://www.etsi.org/deliver/etsi_ts/123000_123099/123038/19.00.00_60/ts_123038v190000p.pdf) · [Netgsm uzunluk hesabı](https://api-docs.netgsm.com.tr/sms/sending/measure-length/)
- **Mesaj kalitesi:** Taslağın dilini ve pazarlama kalitesini insan kontrol eder.
- **Bonus sınırları:** Tek bir yedek dil seçilebilir. Zamanlanmış gönderim iptal edilemez veya yeniden planlanamaz. A/B tablosu teslimat durumunu sayar; etkileşim veya kazanan ölçmez. JSON metrikleri zaman serisi veya harici uyarı üretmez.

### Gelişim noktaları

Öncelik, gerçek bir sağlayıcının kabul sorgusu ve tekilleştirme sözleşmesini doğrulamak, ardından yetkilendirme ve operasyonel uyarıları eklemek olur. Gerçek sağlayıcıyla birlikte SMS onayı, her alıcı için sağlayıcının kodlama ve parça kurallarını sunucuda uygulamalı ve seçilen kodlamayı gönderim işine kaydetmelidir. Kitle sözlüğü, beklenen alıcıları gösteren katalog vakalarıyla genişletilebilir. Daha geniş ve tekrarlanan eval koşuları model kalitesi, ilk parça gecikmesi ve maliyet arasındaki farkı daha iyi gösterir.

## Belge rehberi

| Ne arıyorsun? | Nerede? |
| --- | --- |
| Kaynak beklentiler | [Case metni](docs/CASE.md) · [Teslim e-postası](docs/EMAIL.md) |
| Gereksinimden karar ve teste geçiş | [Case inceleme rehberi](docs/README.md) · [Mimari kararlar ve alternatifler](docs/DECISIONS.md) |
| Test sonuçları ve teslim durumu | [Doğrulama kanıtları](docs/VERIFICATION.md) · [Teslim kontrol listesi](docs/handoff/TASKS.md) |
| Nasıl çalıştık? | [Pi + Herdr iş akışı](docs/HARNESS.md) · [Retrospektif](docs/RETROSPECTIVE.md) · [AI oturum kayıtları](ai-sessions/README.md) |

**Dil tercihi:** Case ve teslim e-postası Türkçe olduğu için ürün anlatımı ve değerlendirici belgeleri Türkçe. Kod, tanımlayıcılar, yorumlar ve test adları İngilizce. Arayüz Türkçe; brief ve örnek mesajlar kullanım senaryosunun dilinde, ham oturum kayıtları özgün dilinde.
