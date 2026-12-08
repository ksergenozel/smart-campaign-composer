# Smart Campaign Composer

Insider One case çalışması. Pazarlamacının brief’ini hedef kitleye ve akan SMS/e-posta taslağına çevirir. Düzenleme ve açık onaydan sonra mesajları kalıcı bir kuyruğa alır; sonucu canlı gösterir. **Tüm alıcılar ve gönderimler sahtedir.**

[Kurulum](#1-kur) · [Klavye demosu](#2-klavyeyle-dene) · [Testler](#3-testleri-çalıştır) · [Mimari ve inceleme](#mimari-ve-inceleme) · [Sınırlamalar](#bilinen-sınırlamalar)

## 1. Kur

Docker çalışıyor olmalı ve `docker compose version` yanıt vermeli. Yerel Go, Node, PostgreSQL veya Claude anahtarı gerekmez. `make` yoksa testleri de doğrudan Compose ile çalıştırabilirsin.

Depoyu klonla ve içinde `compose.yaml` bulunan kök dizinde çalıştır:

```sh
docker compose up
```

İlk çalıştırma imajları indirir ve derler. Go servisi şemayı kurar ve **3.000 sahte kullanıcıyı** alışveriş olaylarıyla ekler. [http://localhost:8080](http://localhost:8080) adresini aç. Temiz kopyada `.env` oluşturma; anahtarsız demo varsayılan olarak katalog ve sahte taslakla çalışır. Ortamında bir Claude anahtarı zaten tanımlıysa, anahtarsız modu `ANTHROPIC_API_KEY= docker compose up` ile zorlayabilirsin.

## 2. Klavyeyle dene

İlk ekranda **Kampanya isteği** alanına şu brief’i yapıştır:

```text
Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.
```

`Tab` ile düğmeye geç, `Enter` ile çalıştır:

| Adım | Ne görmelisin? |
| --- | --- |
| **Kitleyi bul** | İstanbul, son 30 günde sepete ekleme var ve satın alma yok. Taze veride **2 eşleşme**, **1 SMS**, **1 e-posta**. Kanal sayıları izin ve iletişim bilgisini hesaba katar. |
| **İçeriği oluştur** | Bu örnekte alıcıların dili Türkçe; seçili dili koru. SMS, e-posta konusu ve gövdesi parça parça görünür. **Taslaklar doğrulandı** yazısı gelince **Önizlemeye geç**. |
| **Onayla** | Kitleyi ve düzenlenebilir metni gör. Örneğin SMS’i `Merhaba {{first_name}} {{last_name}}, sepetinde %30 indirim var.` olarak değiştir. Onay kaydedilince alıcıya göre hesaplanan en uzun SMS ve e-posta konusu gösterilir. Kuyruk henüz boş kalır. |
| **Gönderimi başlat** | **Gönderim** ekranında işler kuyruktan geçer ve ilk gönderimde **Gönderildi: 2** olur. Sayfayı yenilemen gerekmez. |

**Kontrolleri elle dene:**

- **Onay doğrulaması:** SMS’e desteklenmeyen `{{city}}` yer tutucusunu yazıp onaylamayı dene. Hata görünür, gönderim açılamaz. Geçerli metni geri koyup onayla. Bir metni onaydan sonra düzenlersen yeniden onay gerekir.
- **Tekilleştirme:** Gönderim ekranından geri dönüp **Gönderimi izle** ile aynı gönderimi açabilirsin. Yeni iş oluşmaz. Aynı son metinleri ayrı bir onayla tekrar gönderirsen daha önce kabul edilen işler **Atlandı** görünür.
- **Kitle hatası:** Brief adımında `Uygun müşterilere bir indirim gönder.` yaz. Demo açıklama ister; önceki kitleyi kullanmaz. Başka örnekler ve beklenen sonuçlar [brief kataloğunda](backend/internal/audience/testdata/briefs.json).

### Alıcının diline göre içerik

Temiz demoda `Antalya'daki kullanıcılara yeni koleksiyon için kısa bir tanıtım gönder.` brief’ini kullan. Kitle ekranında Türkçe, Fransızca, İtalyanca ve dili bilinmeyen alıcıların kanal sayılarını gör. **Türkçe** ve **Fransızca** seç. **Seçilmeyen diller** için **Yedek dilde gönder** seçip yedeği **İngilizce** yap. **İçeriği oluştur** düğmesi üç dilde taslak üretir. Arayüz her metni düzenleme ve onay ekranına taşır. Anahtar varsa modeli Claude çalıştırır; anahtarsız demo hazır sahte metinler kullanır.

Onay ekranında İtalyanca grubun İngilizce alacağını ve bilinmeyenlerin kapsam dışında kaldığını kontrol et. İlk gönderimde **5 sahte mesaj** bekle. Taze veride **Gönderme** seçersen yalnız Türkçe ve Fransızca gruplarına **3 mesaj** gider. Yedek dil seçip bilinmeyenleri ayrıca dahil edersen **7 mesaj** gider. Aynı veritabanında provayı tekrar edersen tekilleştirme birebir aynı nihai metni atlayabilir.

İlk sürüm Türkçe, İngilizce, Fransızca, İtalyanca ve Almanca taslak üretir. Dil, kayıtlı tercihten gelir. Hemen gönderimde ya da zamanlama anında alıcıya ayrılan metin sabitlenir. [Doğrulama kaydı](docs/content/PLAN.md#tamamlanan-dilim-alıcının-diline-göre-içerik).

### A/B varyantları

Kitle ekranında **A/B varyantları oluştur** seçeneğini aç. Antalya örneğinde Türkçe ve Fransızca seçip İngilizceyi yalnız yedek dil yaparsan **altı taslak** görürsün: her dil için A ve B. İki varyantı düzenleyip tek seferde onayla. A ve B aynı dilde bütünüyle aynıysa onay reddedilir.

İlk gönderimde üç uygun kişi, iki varyant arasında 2/1 bölünür ve toplam **5 sahte mesaj** kuyruğa alınır. İki kanala da uygun kişi ikisinde aynı varyantı alır. **Varyanta göre teslimat işleri** tablosu mesaj işlerini sayar; kişi sayısını veya içerik performansını ölçmez. Hemen ve zamanlanmış gönderim aynı atamayı kuyrukta saklar. [Doğrulama kaydı](docs/content/PLAN.md#tamamlanan-dilim-ab-varyantları).

### Tek seferlik zamanlanmış gönderim

Onaydan sonra **Gönderim tarihi ve saati (UTC)** alanına şu anki UTC saatinden birkaç dakika sonraki bir değer gir. **Gönderimi zamanla** düğmesini kullan. **Gönderim** ekranı planlanan UTC saatini ve **Zamanlandı** durumunu gösterir. Saat gelince işçi mevcut kuyruğu işler. İlk demoda aynı içerik daha önce gönderildiyse tekilleştirme devreye girer; iki kabul görmek için yeni onaydan önce SMS metnini ve e-posta konusunu değiştir.

Alıcılar ve kişiselleştirilmiş metin planlama anında sabitlenir. İşçi her çağrıdan önce güncel kanal uygunluğunu kontrol eder. Plan, uygulama yeniden başlasa da PostgreSQL’de kalır. Planlanan saat en erken başlama anıdır. Tek seferlik plan iptal edilemez veya yeniden zamanlanamaz. [Doğrulama kaydı](docs/delivery/PLAN.md#tamamlanan-dilim-tek-seferlik-zamanlanmış-gönderim).

### Yeniden deneme ve kalıcı ret

Normal demoyu `Ctrl+C` ile durdur. Aynı dizinde hata modunu başlat:

```sh
ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=retry-and-reject docker compose up
```

Aynı brief ile **SMS metnini ve e-posta konusunu değiştir**, ardından onayla ve gönder. Önceden kabul edilen birebir aynı içerik atlanır; iki kanalın da hata senaryosuna girmesi için ikisinin içeriği farklı olmalı. İlk SMS denemesi `429` alır; ikinci deneme başarılı olur. Sahte sağlayıcı bekleme tarihini yanıt vermeden önce kaydeder. İşçi sonucu yazamadan kapanırsa yeni işçi o tarihten önce tekrar çağrı yapmaz. E-posta ilk denemede kalıcı olarak reddedilir. Ekran önce **Yeniden deneme bekliyor: 1**, ardından **Gönderildi: 1** ve **Başarısız: 1** gösterir. Ölçümlere iki SMS ve bir e-posta denemesi eklenir.

Varsayılana dönmek için `Ctrl+C`, ardından `ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO= docker compose up` çalıştır. Veri silmek gerekmez.

### Sağlık, sayaçlar ve kurulum sorunları

```sh
curl -fsS http://localhost:8080/api/health
curl -fsS http://localhost:8080/api/metrics
```

- **`/api/health`:** PostgreSQL erişilebiliyorsa `{"status":"ok"}` döner. Claude’a veya sahte sağlayıcıya istek göndermez.
- **`/api/metrics`:** Kalıcı işlerden SMS ve e-posta için ayrı toplamlar üretir. `queued` ilk denemeyi, `processing` devam eden denemeyi, `retrying` sonraki denemeyi bekleyen işleri gösterir. `sent`, `failed`, `uncertain` ve `skipped` son durumlardır. `reserved_attempts` ayrılan denemelerin toplamıdır; kabul sayısı değildir. Taze veritabanında gönderim sayaçları sıfırdır. PostgreSQL erişilemezse iki uç nokta da `503` döner.
- **Sayfa açılmıyorsa:** `docker compose ps` ve `docker compose logs api db web` ile servisleri kontrol et. `8080` doluysa, o portu kullanan uygulamayı durdurup tekrar dene. Demo yalnız yerel makineye açıktır.
- **Durdurmak için:** `docker compose down` çalıştır. PostgreSQL verileri `campaign-db` volume’unda kalır. Yalnızca tüm demo verilerini silip baştan başlamak istiyorsan `docker compose down -v` kullan. Eski bir volume’da örnek brief’in eşleşme sayısı, olayların tarihine göre değişebilir.

## 3. Testleri çalıştır

```sh
make test
make check
```

| Komut | Ne çalışır? |
| --- | --- |
| `make test` | Docker’da Go testleri. Ayrı, geçici bir PostgreSQL başlatır ve sonunda kaldırır. Demo veritabanına dokunmaz. Model yanıtları yerel HTTP test sunucusundan gelir; gerçek Claude çağrılmaz. |
| `make check` | `make test` ile birlikte aşağıdaki biçim, lint ve tip/derleme kontrolleri. |

### Kod kontrolleri

- `make lint`: ESLint ve `go vet`.
- `make typecheck`: `vue-tsc` ve Go derleme kontrolü.
- `make format-check`: Prettier ve `gofmt` kontrolü. `make format` dosyaları biçimlendirir.

[GitHub Actions workflow’u](.github/workflows/check.yml), `master` dalına yapılan push’larda ve `master`’ı hedefleyen pull request’lerde aynı `make check` komutunu anahtarsız çalıştırır. Workflow sözdizimi ve komut [yerelde doğrulandı](docs/infra/PLAN.md#github-actions-yerel-doğrulaması); GitHub’daki ilk çalıştırma henüz yapılmadı.

### `make` yoksa yalnız Compose ile test

```sh
docker compose -f compose.test.yaml -p scc-review-test up --build --exit-code-from test --no-attach db
docker compose -f compose.test.yaml -p scc-review-test down --volumes
```

İlk komut mevcut Go test imajını derler, geçici PostgreSQL’i başlatır ve `make test` ile aynı süiti çalıştırır. Test kapsayıcısının çıkış kodunu verir. Veritabanı logları test çıktısına karışmaz; gerekirse temizlemeden önce `docker compose -f compose.test.yaml -p scc-review-test logs db` ile okuyabilirsin. İkinci komutu test başarısız olsa da çalıştır. `-p scc-review-test` kaynakları demodan ayırır; bu adla bir proje zaten varsa iki komutta da başka bir ad kullan.

Tarayıcı demosu ayrı bir elle doğrulama adımıdır; test süiti tarayıcı başlatmaz. [Temiz kurulum ve klavye doğrulama kaydı](docs/handoff/PLAN.md) sonuçları içerir.

## Mimari ve inceleme

```text
Tarayıcı → Nginx / Vue → Go API → PostgreSQL
                            ├─ Claude veya anahtarsız üretici
                            └─ Kuyruk işçisi → sahte SMS/e-posta sağlayıcısı
```

| İncele | Davranış ve kod |
| --- | --- |
| **Model sınırı ve kitle** | Claude, yapılandırılmış JSON kuralı önerir. Go, izin verilen alan ve operatörleri kontrol eder ve parametreli sorguyu kendisi kurar. Önizleme kuralı ve referans zamanı saklanır. [Claude](backend/internal/claude/) · [Kitle ve test kataloğu](backend/internal/audience/) |
| **Akış ve insan onayı** | Nginx taslak akışını tamponlamaz. Vue geçici NDJSON parçalarını alır; Go son taslağı doğrulamadan tamamlandı olayı göndermez. Onay değişmez bir kayıt oluşturur. SMS **160**, e-posta konusu **80** karakterle sınırlıdır. `{{first_name}}` ve `{{last_name}}` kullanılıyorsa uygun her alıcının son metni onayda ve başlatmada kontrol edilir. [Taslak](backend/internal/draft/) · [Onay](backend/internal/approval/) · [Vue akışı](frontend/src/App.vue) |
| **Gönderim güvenilirliği** | Başlatma, onay kimliğiyle tek bir gönderim açar. İşler, güncel kanal izni ve iletişim bilgisiyle seçilir; son metin işte sabit tutulur. İşçi ilk çağrı ve her yeniden deneme için hak ayırırken uygunluğu tekrar kontrol eder. İzin ya da iletişim bilgisi o noktadan önce kaybolursa iş **Atlandı** olur ve sağlayıcı çağrılmaz. Başlamış çağrı geri alınmaz. Tek işçi kanal başına kayan bir saniyede en fazla **100 çağrı** başlatır; iş başına en fazla **3 deneme** yapar ve `429` beklemesini dikkate alır. Aynı iş anahtarı ve kalıcı kabul kaydı yeniden denemede çift teslimatı önler. Farklı onaylarda da aynı alıcı, kanal ve kabul edilmiş nihai içerik, e-postada konu ve gövde birlikte, yeniden gönderilmez. [Gönderim, takip ve PostgreSQL testleri](backend/internal/delivery/) |

[Case gereksinimleri ve kanıt haritası](docs/README.md) · [Teknik kararlar ve alternatifler](docs/DECISIONS.md) · [AI oturum kayıtları](docs/ai-sessions/README.md)

## Gerçek Claude ile dene

`.env.example` dosyasını `.env` olarak kopyala ve `ANTHROPIC_API_KEY` değerini doldur. `docker compose up` ile başlat. Anahtar yalnız Go servisine iletilir ve `.env` Git’e eklenmez. Yalnız sentetik brief kullan: Claude’a brief ve sistem yönergesi gider, alıcı kayıtları ve kanal izinleri gitmez. Sağlayıcı hatasında arayüz hata gösterir; sahte sonuç dönmez. Gönderim yine sahtedir.

**Canlı deneme kaydı:** Claude Haiku 5.5 (`claude-haiku-5-5`, `low`) ile örnek brief için bir kitle ve bir taslak isteği doğrulandı. Beklenen segment iki sahte kullanıcı buldu. Taslakta `done` öncesi 13 `delta` görüldü ve birleştirilen metin son taslakla eşleşti: SMS 110/160, konu 47/80, gövde 163 karakter. İlk parça yaklaşık 5,7 saniye, tamamlanma 6,2 saniye sürdü. Onay ve gönderim çalıştırılmadı. Bunlar tek denemenin ölçümleridir; model karşılaştırması değildir.

**Anahtarsız doğrulama:** [Üç katalog örneğinin test kaydı](docs/content/PLAN.md#tamamlanan-adım-claude-kitle-koşullarını-anahtarsız-doğrula), sahte HTTP yanıtlarıyla koşul aktarımını, PostgreSQL kaydını ve açıklama sonuçlarını doğrular. **Ek canlı kitle doğrulaması:** [Gerçek Claude ile üç örneğin sonuçları](docs/content/PLAN.md#canlı-claude-kitle-doğrulaması): çok koşullu brief `200` ve `2/1/1`; belirsiz brief ve desteklenmeyen gruplar arası VEYA `422`. Yalnız geçerli örnekte önizleme kaydedildi. Taslak, onay veya gönderim isteği yapılmadı.

## Bilinen sınırlamalar

- Anahtarsız kitle modu katalogdaki metinleri tanır; serbest metni yorumlayan mod Claude’dur. Kural sözlüğü şehir ve son 1–365 gündeki sepet/satın alma olaylarıyla sınırlıdır. Koşullar **VE** ile birleşir, **VEYA** yalnız aynı şehir filtresindeki alternatiflerde vardır. Takvim pencereleri ve genel kural ağaçları yoktur.
- Gönderim yerel demoda tek Go işçisiyle çalışır. 100 çağrı/s bir üst sınırdır, kapasite hedefi değildir. Bilinçli tekrar gönderme, gerçek mesaj sağlayıcısı, kullanıcı hesabı ve çok kiracılı kullanım kapsam dışıdır. Sağlık kontrolü işçinin ilerlemesini ölçmez; JSON ölçümleri zaman serisi veya uyarı üretmez.
- A/B için özel dağılım oranı, etkileşim takibi veya kazanan seçimi yoktur. Alıcı dili için tek açık yedek dil seçilebilir. Sunucu taslak yapısını, alanları ve uzunlukları doğrular; metnin dilini pazarlamacı onayda kontrol eder. [Teslim kontrol listesi](docs/handoff/TASKS.md) ürün dışındaki açık adımları ayrıca gösterir.
