# Smart Campaign Composer

Insider One case çalışması. Pazarlamacının brief’ini hedef kitleye ve akan SMS/e-posta taslağına çevirir. Düzenleme ve açık onaydan sonra mesajları kalıcı bir kuyruğa alır; sonucu canlı gösterir. **Tüm alıcılar ve gönderimler sahtedir.**

[Kurulum](#1-kur) · [Klavye demosu](#2-klavyeyle-dene) · [Testler](#3-testleri-çalıştır) · [Hata senaryoları](#happy-path-dışında-ne-olur) · [Mimari ve inceleme](#mimari-ve-inceleme) · [Sınırlamalar](#bilinen-sınırlamalar)

## 1. Kur

Docker çalışıyor olmalı ve `docker compose version` yanıt vermeli. Yerel Go, Node, PostgreSQL veya Claude anahtarı gerekmez. `make` yoksa testleri de doğrudan Compose ile çalıştırabilirsin.

Depoyu klonla ve içinde `compose.yaml` bulunan kök dizinde çalıştır:

```sh
docker compose up
```

İlk çalıştırma imajları indirir ve derler. Go servisi şemayı kurar ve **3.000 sahte kullanıcıyı** alışveriş olaylarıyla ekler. [http://localhost:8080](http://localhost:8080) adresini aç. Temiz kopyada `.env` oluşturma; anahtarsız demo varsayılan olarak açıkça etiketlenen örnek kitle ve sahte taslakla çalışır. Ortamında bir Claude anahtarı zaten tanımlıysa, anahtarsız modu `ANTHROPIC_API_KEY= docker compose up` ile zorlayabilirsin.

## 2. Klavyeyle dene

**Kampanyalar** ekranında **+ Yeni kampanya** seç. Üst çubuk **Anahtarsız demo** veya **Claude yapılandırıldı** gösterir. Her adımın ayrı adresi vardır. `Tab` ile alanlar arasında ilerle, `Enter` ile düğmeleri çalıştır. **Taslak kaydedildi** göründüğünde sayfayı yenileyebilir veya listeden **Devam et** ile geri dönebilirsin. Onaylanmamış kampanyayı listeden **Taslağı sil** ile kaldırabilirsin.

| Adım | Ne görmelisin? |
| --- | --- |
| **Brief** | Kampanya adı ve istediğin brief’i yaz. Anahtarsız modda kitle seçimi gerekmez. Aşağıdaki case brief’ini veya `Yeni koleksiyon için kısa bir tanıtım hazırla.` örneğini deneyebilirsin. |
| **Kitle** | Anahtarsız mod hazır katalog örneklerinde kayıtlı kuralı, diğer brief’lerde Kocaeli örneğini kullanır. Taze kurulumda İstanbul örneği ilk önizlemede **23 kişi / 9 SMS / 16 e-posta**, Kocaeli örneği **144 kişi** gösterir. Sayılar ve dil dağılımı PostgreSQL’den hesaplanır. İstanbul sayısı kayan 30 günlük pencereye bağlıdır; kurulumdan sonraki gün veya eski bir volume’da değişebilir. |
| **İçerik** | SMS, e-posta konusu ve gövdesi parça parça görünür. **Taslaklar doğrulandı** yazısı gelince **Önizlemeye geç**. |
| **Önizleme ve onay** | Dil ve kanal seç; A/B varsa iki önizlemeyi karşılaştır. **Mesajı düzenle** veya varyantın düzenleme düğmesini aç. **+ Ad** ve **+ Soyad** ile imlece değişken ekle. **Uzunlukları önceden kontrol et** ile istersen SMS ve konu maksimumunu gör. **Onayla** uzunlukları sunucuda doğrular; kuyruk oluşturmaz. |
| **Gönderim** | **Gönderimi başlat** ile işler kuyruğa girer. Canlı durum, kampanyayı kapatıp yeniden açınca aynı gönderimden devam eder. |

**Case brief’i:** `Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.`

**Kontrolleri elle dene:**

- **Onay doğrulaması:** SMS’e desteklenmeyen `{{city}}` yer tutucusunu yazıp onaylamayı dene. Hata görünür, gönderim açılamaz. Geçerli metni geri koyup onayla. Bir metni onaydan sonra düzenlersen yeniden onay gerekir.
- **Tekilleştirme:** Kampanyalar listesinden **Gönderimi izle** ile aynı gönderimi açabilirsin. Yeni iş oluşmaz. Aynı son metinleri ayrı kampanyada tekrar gönderirsen daha önce kabul edilen işler **Atlandı** görünür.
- **Kitle hatası:** Claude yapılandırılmışsa `Uygun müşterilere bir indirim gönder.` gibi belirsiz bir brief açıklama isteyebilir. Anahtarsız mod, tanımadığı veya belirsiz brief’lerde Kocaeli örneğini kullanır ve açıklama istemez.

### Alıcının diline göre içerik

Anahtarsız modda `Yeni koleksiyon için kısa bir tanıtım hazırla.` brief’ini kullan. Kitle ekranında **144 eşleşme** ile dil tablosundaki kişi ve kanal sayılarını gör. Tabloda yalnız **Türkçe** ve **Fransızca** için **Kendi dilinde gönder** işaretli kalsın. **Seçilmeyen gruplara ne yapalım?** bölümünde **Yedek dilde gönder** seçip yedeği **İngilizce** yap. Gönderime dahil ve hariç sayılarını alttaki özetten kontrol et. **İçeriği oluştur** düğmesi üç dilde taslak üretir. Arayüz her metni düzenleme ve onay ekranına taşır. Anahtar varsa modeli Claude çalıştırır; anahtarsız demo hazır sahte metinler kullanır.

Onay ekranında İtalyanca ve Almanca grupların İngilizce alacağını ve bilinmeyenlerin kapsam dışında kaldığını kontrol et. **Gönderme** seçersen yalnız kendi dilinde gönderilecek gruplara iş açılır. Yedek dil seçip bilinmeyenleri ayrıca dahil edersen onlar da kapsama girer. Aynı veritabanında provayı tekrar edersen tekilleştirme birebir aynı nihai metni atlayabilir.

İlk sürüm Türkçe, İngilizce, Fransızca, İtalyanca ve Almanca taslak üretir. Dil, kayıtlı tercihten gelir. Hemen gönderimde ya da zamanlama anında alıcıya ayrılan metin sabitlenir. [Doğrulama kaydı](docs/content/PLAN.md#tamamlanan-dilim-alıcının-diline-göre-içerik).

### A/B varyantları

Kitle ekranında **A/B varyantları oluştur** seçeneğini aç. Kocaeli örneğinde Türkçe ve Fransızca seçip İngilizceyi yalnız yedek dil yaparsan **altı taslak** görürsün: her dil için A ve B. İki varyantı düzenleyip tek seferde onayla. A ve B aynı dilde bütünüyle aynıysa onay reddedilir.

Uygun kişiler iki varyanta hedef dil içinde ve toplamda dengeli biçimde dağıtılır. İki kanala da uygun kişi ikisinde aynı varyantı alır. **Varyanta göre teslimat işleri** tablosu mesaj işlerini sayar; kişi sayısını veya içerik performansını ölçmez. Hemen ve zamanlanmış gönderim aynı atamayı kuyrukta saklar. [Doğrulama kaydı](docs/content/PLAN.md#tamamlanan-dilim-ab-varyantları).

### Tek seferlik zamanlanmış gönderim

Onaydan sonra **Zaman seç** düğmesini aç. Alan tarayıcının yerel saat dilimini gösterir ve sonraki tam dakika ile açılır. Test için birkaç dakika sonrasını seç; uygulama zamanı UTC olarak API’ye gönderir. **Gönderimi zamanla** düğmesini kullan. **Gönderim** ekranı planlanan UTC saatini ve **Zamanlandı** durumunu gösterir. Saat gelince işçi mevcut kuyruğu işler. İlk demoda aynı içerik daha önce gönderildiyse tekilleştirme devreye girer; yeni kabuller görmek için yeni onaydan önce SMS metnini ve e-posta konusunu değiştir.

Alıcılar ve kişiselleştirilmiş metin planlama anında sabitlenir. İşçi her çağrıdan önce güncel kanal uygunluğunu kontrol eder. Plan, uygulama yeniden başlasa da PostgreSQL’de kalır. Planlanan saat en erken başlama anıdır. Tek seferlik plan iptal edilemez veya yeniden zamanlanamaz. [Doğrulama kaydı](docs/delivery/PLAN.md#tamamlanan-dilim-tek-seferlik-zamanlanmış-gönderim).

### Yeniden deneme ve kalıcı ret

Varsayılan demo 50–300 ms sahte gecikmeyle yaklaşık %3 geçici `503` ve %1 `429` üretir. Bazı işler **Yeniden deneme bekliyor** durumuna geçebilir; küçük kampanyada hata görülmesi garanti değildir. Hatasız akış için `ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=none docker compose up` çalıştır.

Yeniden denemeyi ve kalıcı reddi kesin göstermek için demoyu `Ctrl+C` ile durdurup şu modu başlat:

```sh
ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=retry-and-reject docker compose up
```

Aynı brief ile **SMS metnini ve e-posta konusunu değiştir**, ardından onayla ve gönder. Önceden kabul edilen birebir aynı içerik atlanır; iki kanalın da hata senaryosuna girmesi için ikisinin içeriği farklı olmalı. İlk SMS denemesi `429` alır; ikinci deneme başarılı olur. İşçi, yanıttaki `Retry-After` süresini iş ve kanal için kaydeder. Kaydedilen süre yeniden başlatmada korunur. Süre yazılmadan süreç zorla öldürülürse yanıttaki süre kaybolabilir. E-posta ilk denemede kalıcı olarak reddedilir. Ekran SMS işleri için **Yeniden deneme bekliyor**, ardından **Gönderildi**; e-posta işleri için **Başarısız** gösterir. Uygun her SMS işi iki, her e-posta işi bir deneme kullanır.

Karışık sonuçları denemek için `ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO=random docker compose up` çalıştır. Bu mod yaklaşık %5 geçici `503`, %5 `429` ve 200–900 ms arası gecikme üretir. Aynı iş kimliği ve deneme numarası aynı sonucu verir; küçük kampanyada hata garantisi yoktur. Adım adım tekrar göstermek için `retry-and-reject` modunu kullan.

Varsayılana dönmek için `Ctrl+C`, ardından `ANTHROPIC_API_KEY= MOCK_DELIVERY_SCENARIO= docker compose up` çalıştır. Veri silmek gerekmez.

### Sağlık, sayaçlar ve kurulum sorunları

```sh
curl -fsS http://localhost:8080/api/health
curl -fsS http://localhost:8080/api/metrics
```

- **`/api/health`:** PostgreSQL erişilebiliyor ve iki kanalın işçi heartbeat’i güncelse `200 {"status":"ok"}` döner. Bir kanal 10 saniyeden uzun süre ilerlemezse `503 {"status":"worker_stalled"}` ve bekleyen gönderimde bir uyarı gösterilir. PostgreSQL hatası `503 {"status":"unavailable"}` döner. Sağlık isteği Claude’a veya sahte sağlayıcıya gitmez.
- **`/api/metrics`:** Kalıcı işlerden SMS ve e-posta için ayrı toplamlar üretir. `queued` ilk denemeyi, `processing` devam eden denemeyi, `retrying` sonraki denemeyi bekleyen işleri gösterir. `sent`, `failed`, `uncertain` ve `skipped` son durumlardır. Varsayılan demoda geçici hata alan işler **Yeniden deneme bekliyor** olarak görünür ve `retrying` sayacına girer. `reserved_attempts` ayrılan denemelerin toplamıdır; kabul sayısı değildir. Taze veritabanında gönderim sayaçları sıfırdır. PostgreSQL erişilemezse iki uç nokta da `503` döner.
- **Sayfa açılmıyorsa:** `docker compose ps` ve `docker compose logs api db web` ile servisleri kontrol et. `8080` doluysa, o portu kullanan uygulamayı durdurup tekrar dene. Demo yalnız yerel makineye açıktır.
- **Durdurmak için:** `docker compose down` çalıştır. API yeni iş almayı durdurur ve devam eden sağlayıcı çağrılarına sonuçlarını kaydetmeleri için süre verir. PostgreSQL verileri `campaign-db` volume’unda kalır. Yalnızca tüm demo verilerini silip baştan başlamak istiyorsan `docker compose down -v` kullan. Eski bir volume’da örnek brief’in eşleşme sayısı, olayların tarihine göre değişebilir.

## 3. Testleri çalıştır

```sh
make test
make check
```

| Komut | Ne çalışır? |
| --- | --- |
| `make test` | Docker’da Vitest ve Go/PostgreSQL testleri. Go süiti için geçici PostgreSQL başlatır ve sonunda kaldırır. Demo veritabanına dokunmaz. Model yanıtları yerel HTTP test sunucusundan gelir; gerçek Claude çağrılmaz. |
| `make check` | `make test` ile birlikte aşağıdaki biçim, lint ve tip/derleme kontrolleri. |

### Kod kontrolleri

- `make lint`: ESLint ve `go vet`.
- `make typecheck`: `vue-tsc` ve Go derleme kontrolü.
- `make format-check`: Prettier ve `gofmt` kontrolü. `make format` dosyaları biçimlendirir.

[GitHub Actions workflow’u](.github/workflows/check.yml), `master` dalına yapılan push’larda ve `master`’ı hedefleyen pull request’lerde aynı `make check` komutunu anahtarsız çalıştırır. Workflow sözdizimi ve komut [yerelde doğrulandı](docs/infra/PLAN.md#github-actions-yerel-doğrulaması); GitHub’daki ilk çalıştırma henüz yapılmadı.

### `make` yoksa yalnız Compose ile Go testleri

```sh
docker compose -f compose.test.yaml -p scc-review-test up --build --exit-code-from test --no-attach db
docker compose -f compose.test.yaml -p scc-review-test down --volumes
```

İlk komut mevcut Go test imajını derler, geçici PostgreSQL’i başlatır ve `make test` içindeki aynı Go süitini çalıştırır; Vitest’i çalıştırmaz. Test kapsayıcısının çıkış kodunu verir. Veritabanı logları test çıktısına karışmaz; gerekirse temizlemeden önce `docker compose -f compose.test.yaml -p scc-review-test logs db` ile okuyabilirsin. İkinci komutu test başarısız olsa da çalıştır. `-p scc-review-test` kaynakları demodan ayırır; bu adla bir proje zaten varsa iki komutta da başka bir ad kullan.

**Otomatik tarayıcı provası:** `make test-browser` veya `sh tests/browser/run.sh`. Docker’daki Chromium, yeni ve anahtarsız bir Compose projesinde kitle → akan taslak → yeniden yükleme → onay → sahte gönderim akışını doğrular. Host portu açmaz ve mevcut demo verisini değiştirmez. İlk çalıştırma tarayıcı imajına ve npm kaydına erişim ister. `make test` ve `make check` tarayıcıyı başlatmaz. Yalnız NDJSON ve taslak kayıt kuyruğu testlerini çalıştırmak için `make test-frontend` kullan. [Doğrulama kaydı](docs/handoff/PLAN.md#kalıcı-tarayıcı-provası).

## Happy path dışında ne olur?

Aşağıdaki tablo testlerin doğruladığı davranışları gösterir. `make test`, adı verilen Go/PostgreSQL ve Vitest testlerini API anahtarı olmadan çalıştırır. Claude hataları yerel HTTP/SSE sağlayıcı yanıtlarıyla, teslimatlar sahte SMS/e-posta sağlayıcısıyla sınanır. Süreç yeniden başlatma provası ayrıca çalıştırılır.

| Senaryo | Testin doğruladığı davranış | Kanıt |
| --- | --- | --- |
| Claude geçersiz kitle kuralı döndürür | Sunucu özgün brief ile en fazla iki düzeltme ister ve yalnız son doğrulama nedenini aktarır. Geçerli sonuç tek önizleme oluşturur. Üç geçersiz sonuçta `502` ve sıfır önizleme. | [`TestClaudeAudienceRepairsInvalidOutput`](backend/internal/claude/audience_test.go#L115) |
| Brief belirsizdir veya kural desteklenmez | Claude geçerli bir açıklama isteği döndürürse sunucu `422` verir ve önizleme oluşturmaz. Desteklenmeyen operatör doğrulamadan geçmez. Anahtarsız demoda belirsiz brief Kocaeli örneğine döner. | [`TestClaudeAudienceRepairsInvalidOutput`](backend/internal/claude/audience_test.go#L115), [`TestDemoAcceptsFreeBriefWithBoundedAudience`](backend/internal/audience/preview_db_test.go#L163) |
| Taslak eksik, bozuk veya yarıda kesilir | Sonu normal gelen geçersiz aday düzeltilirken geçici alanlar sıfırlanır. Kopuk akış, ret veya token sınırı düzeltme başlatmaz; doğrulanmış `done` üretilmez. | [`TestClaudeDraftRepairsInvalidOutput`](backend/internal/claude/draft_repair_test.go#L18), [`TestDraftRejectsIncompleteProviderOutput`](backend/internal/claude/draft_test.go#L176) |
| Kullanıcı akışı yarıda bırakır | HTTP isteğinin iptali etkin sağlayıcı bağlantısına ulaşır. Düzeltme sırasında iptal yeni çağrı veya tamamlanmış taslak üretmez. | [`TestDraftCancellationReachesClaude`](backend/internal/claude/draft_test.go#L230), [`TestDraftRepairStopsOnCancellationOrSharedTimeout`](backend/internal/claude/draft_repair_test.go#L131) |
| Ad/soyad yerleştirilince uzunluk aşılır | Unicode sınırları SMS’te 160, e-posta konusunda 80. Alıcıya göre taşan SMS ve konu onayda reddedilir. Onaydan sonra alıcı adı değişip SMS’i taşırsa veya kullanılan ad alanı eksilirse gönderim, iş ve kabul kaydı oluşmaz. | [`TestRenderChecksExactUnicodeLimits`](backend/internal/draft/template_test.go#L49), [`TestApprovalRejectsMissingNameOrRenderedOverflow`](backend/internal/approval/handler_test.go#L189), [`TestApproveABContent`](backend/internal/approval/ab_test.go#L14), [`TestStartRechecksPersonalizationBeforeWritingJobs`](backend/internal/delivery/handler_test.go#L166) |
| Aynı onay birden çok kez başlatılır | Eşzamanlı istekler aynı gönderim kimliğini döndürür; ikinci iş grubu oluşmaz. | [`TestConcurrentStartsShareOneDelivery`](backend/internal/delivery/handler_test.go#L77) |
| Sağlayıcı kabul eder ama kabul yanıtı kaybolur | Mock sağlayıcının kalıcı kabul kaydı, süreç kurtarmasında işin yeniden çağrı yapılmadan **Gönderildi** olmasını sağlar. Gerçek operatör teslimatı sınanmaz. | [`TestRetriesSurviveRestart`](backend/internal/delivery/reliability_test.go#L265) |
| İşçi yeniden denemeden önce kapanır | PostgreSQL’deki en erken deneme zamanı ve kalan deneme bütçesi korunur. Yeniden açılan işçi erken çağrı yapmaz. | [`TestPendingRetryKeepsBudgetAndDueTimeAcrossRestart`](backend/internal/delivery/reliability_test.go#L294) |
| Sahte sağlayıcı `429` verir | İşçi `Retry-After` süresini kaydettikten sonra yeniden başlatma bunu kısaltmaz. SMS’in beklemesi hazır e-posta işini engellemez. | [`TestRetryAfterSurvivesWorkerStop`](backend/internal/delivery/retry_after_test.go#L14), [`TestMockProvider429DoesNotBlockReadyEmail`](backend/internal/delivery/reliability_test.go#L193) |
| Bir kanalda 100’den fazla iş hazırdır | Kanal dispatcher’ı, yeniden denemeler dahil, her kanalın kayan bir saniyelik penceresinde 100 sağlayıcı çağrısını aşmaz. 2.000 işlik yük koşusu ayrıca ölçülür. | [`TestChannelRateLimit`](backend/internal/delivery/reliability_test.go#L321) |
| Başka onayda birebir aynı içerik kullanılır | Aynı alıcı ve kanala daha önce kabul edilen aynı içerik atlanır. Kalıcı ret, sonraki onayı engellemez. | [`TestAcceptedContentIsSkippedAcrossApprovals`](backend/internal/delivery/reliability_test.go#L20), [`TestPermanentRejectionDoesNotSuppressLaterApprovedMessage`](backend/internal/delivery/reliability_test.go#L238) |
| Kayıt deposuna erişilemez veya kuyruk yazımı yarıda kalır | Bağlantı kapatılınca sağlık, metrik ve gönderim API’leri `503` döner. Zorlanan iş yazma hatası yarım gönderim bırakmaz. Geçici tablo erişim hatası kalkınca işçi bekleyen işi tamamlar. Bu testler PostgreSQL sürecini öldürmez. | [`TestHealthTracksDatabaseAvailability`](backend/internal/delivery/tracking_test.go#L15), [`TestDatabaseUnavailable`](backend/internal/delivery/handler_test.go#L280), [`TestEnqueueIsAtomic`](backend/internal/delivery/handler_test.go#L212), [`TestWorkerRecoversFromTemporaryStorageError`](backend/internal/delivery/handler_test.go#L261) |
| Eski sekmeden kayıt veya gönderim isteği gelir | Eski kayıt sürümü `409` ile reddedilir; yeni taslak korunur. Yerine yeni onay gereken eski onayla gönderim açılamaz. Testler API isteklerini sınar, iki gerçek tarayıcı sekmesini açmaz. | [`TestCampaignResumesWithVersionGuard`](backend/internal/workspace/handler_test.go#L108), [`TestCampaignRejectsSupersededApprovalAndLocksAfterDelivery`](backend/internal/workspace/handler_test.go#L16) |
| Planlanan saat API kapalıyken geçer | Aynı PostgreSQL ile yeni API süreci açıldığında aynı plan kendiliğinden tamamlanır. Bir SMS ve bir e-posta birer denemede kabul edilir, erken kabul yoktur. Kuyruk saati değiştirilmez ve tekrar başlatma isteği gönderilmez. | [`scheduled-restart.sh`](tests/compose/scheduled-restart.sh): `sh tests/compose/scheduled-restart.sh` |
| Yeniden deneme sırasında kanal izni kalkar | İzni kalkan iş sağlayıcıya tekrar ulaşmaz ve yeni deneme hakkı tüketmez. | [`TestWorkerRechecksConsentBeforeRetry`](backend/internal/delivery/consent_test.go#L68) |
| A/B işi beklerken işçi yeniden başlar | Aynı iş, atanmış varyant ve kaydedilen son metin korunur; `429` sonrası başarı aynı varyant sayacına yazılır. | [`TestABAssignmentSurvivesRestartAndRetry`](backend/internal/delivery/ab_test.go#L93) |
| Sepet veya satın alma 30 günlük pencerenin sınırındadır | Başlangıç dahildir, referans anı hariçtir. 30 gün sınırındaki sepet dahil edilir; aynı sınırdaki satın alma alıcıyı dışlar. Onaylı gönderimde yeni saat yerine kayıtlı önizleme zamanı kullanılır. | [`TestMatchingWindowIncludesStartAndExcludesEnd`](backend/internal/audience/preview_test.go#L26), [`TestCaseRuleThirtyDayBoundary`](backend/internal/audience/preview_test.go#L45), [`TestDeliveryUsesApprovedReferenceAndConsent`](backend/internal/delivery/handler_test.go#L133) |

## Mimari ve inceleme

```text
Tarayıcı → Nginx / Vue → Go API → PostgreSQL
                            ├─ Claude veya anahtarsız üretici
                            └─ Kuyruk işçisi → sahte SMS/e-posta sağlayıcısı
```

| İncele | Davranış ve kod |
| --- | --- |
| **Model sınırı ve kitle** | Claude, yapılandırılmış JSON kuralı önerir. Go, izin verilen alan ve operatörleri kontrol eder ve parametreli sorguyu kendisi kurar. Önizleme kuralı ve referans zamanı saklanır. [Claude](backend/internal/claude/) · [Kitle ve test kataloğu](backend/internal/audience/) |
| **Akış ve insan onayı** | Nginx taslak akışını tamponlamaz. Vue geçici NDJSON parçalarını alır; Go son taslağı doğrulamadan tamamlandı olayı göndermez. Onay değişmez bir kayıt oluşturur. SMS **160**, e-posta konusu **80** karakterle sınırlıdır. `{{first_name}}` ve `{{last_name}}` kullanılıyorsa uygun her alıcının son metni onayda ve başlatmada kontrol edilir. [Taslak](backend/internal/draft/) · [Onay](backend/internal/approval/) · [Vue akışı](frontend/src/CampaignEditor.vue) |
| **Gönderim güvenilirliği** | Başlatma, onay kimliğiyle tek bir gönderim açar. İşler, güncel kanal izni ve iletişim bilgisiyle seçilir; son metin işte sabit tutulur. İşçi ilk çağrı ve her yeniden deneme için hak ayırırken uygunluğu tekrar kontrol eder. İzin ya da iletişim bilgisi o noktadan önce kaybolursa iş **Atlandı** olur ve sağlayıcı çağrılmaz. Başlamış çağrı geri alınmaz. Tek API süreci kanal başına en fazla **32 eşzamanlı çağrı** yürütür ve kayan bir saniyede en fazla **100 çağrı** başlatır; iş başına en fazla **3 deneme** yapar ve `429` beklemesini dikkate alır. Aynı `JobID` sağlayıcı idempotency anahtarıdır. Mock kabulü ayrı bir kalıcı tabloda tutar; uygulama makbuzunu işçi yazar. Belirsiz çağrıdan sonra sağlayıcı durumu sorgulanır. Son denemenin sonucu öğrenilemezse iş **Belirsiz** kalır. Gerçek sağlayıcı entegrasyonu bu anahtarı ve durum sözleşmesini desteklemelidir. Farklı onaylarda da aynı alıcı, kanal ve kabul edilmiş nihai içerik, e-postada konu ve gövde birlikte, yeniden gönderilmez. [Gönderim, takip ve PostgreSQL testleri](backend/internal/delivery/) |

[Case gereksinimleri ve kanıt haritası](docs/README.md) · [Teknik kararlar ve alternatifler](docs/DECISIONS.md) · [AI oturum kayıtları](docs/ai-sessions/README.md)

## Gerçek Claude ile dene

`.env.example` dosyasını `.env` olarak kopyala ve `ANTHROPIC_API_KEY` değerini doldur. `docker compose up` ile başlat. Model ve effort isteğe bağlıdır: `ANTHROPIC_MODEL` boşsa `claude-haiku-5-5`, `ANTHROPIC_EFFORT` boşsa `low` kullanılır. Effort yalnız `low`, `medium` veya `high` olabilir; başka değer servisi başlatmaz. Model kimliği doğrulanmaz; yanlış model Claude’dan reddedildiğinde uygulama `llm_rejected` gösterir. Anahtar yalnız Go servisine iletilir ve `.env` Git’e eklenmez. Yalnız sentetik brief kullan: Claude’a brief ve sistem yönergesi gider, alıcı kayıtları ve kanal izinleri gitmez. Sağlayıcı hatasında arayüz hata gösterir; sahte sonuç dönmez. Gönderim yine sahtedir.

**Kitle çıktısı geçersizse:** Sunucu aynı brief ve şemayla, yalnız kendi doğrulama nedenini ekleyerek en fazla iki yeni aday ister. Bir kitle isteği en çok üç Claude çağrısı ve toplam 45 saniyelik üretim bütçesi kullanır. Geçerli açıklama isteği, sağlayıcı hatası veya iptal bu döngüyü durdurur. Üç geçersiz adaydan sonra brief korunur, önizleme oluşmaz; pazarlamacı düzenleyebilir veya **Tekrar dene** ile yeni istek başlatabilir. Bu yol [anahtarsız HTTP/PostgreSQL testleri ve tarayıcı provasıyla](docs/content/PLAN.md#tamamlanan-dilim-geçersiz-claude-kitle-çıktısını-düzelt) doğrulandı. **Akan taslakta** aynı bütçe her dil ve A/B varyantına ayrı uygulanır. Düzeltme başlamadan önce yalnız o hedefin geçici metni temizlenir. Üç aday da geçersizse **Bu taslağı tekrar dene** ile eksik hedeften devam edilir; diğer doğrulanmış taslaklar korunur. Gerçek alıcı adlarıyla uzunluk denetimi onay ve gönderim başlatma aşamasında kalır.

**Taze kurulumda örnek kitle:** Case’in İstanbul sepet hatırlatması kuralı, temiz kurulumdan sonraki ilk gün içinde **23 kişi, 9 SMS ve 16 e-posta uygunluğu** verir. PostgreSQL testleri bu sayıyı seed anında ve ilk gün içinde, 30 günlük pencerenin tam sınır davranışını da ayrı bir testte doğrular. Önceki volume’larda şehirler ve olay tarihleri korunur; sayılar farklı olabilir.

**Canlı deneme kaydı (önceki seed):** Claude Haiku 5.5 (`claude-haiku-5-5`, `low`) ile örnek brief için bir kitle ve bir taslak isteği doğrulandı. Beklenen segment iki sahte kullanıcı buldu. Taslakta `done` öncesi 13 `delta` görüldü ve birleştirilen metin son taslakla eşleşti: SMS 110/160, konu 47/80, gövde 163 karakter. İlk parça yaklaşık 5,7 saniye, tamamlanma 6,2 saniye sürdü. Onay ve gönderim çalıştırılmadı. Bunlar tek denemenin ölçümleridir; model karşılaştırması değildir.

**Anahtarsız doğrulama:** [Üç katalog örneğinin test kaydı](docs/content/PLAN.md#tamamlanan-adım-claude-kitle-koşullarını-anahtarsız-doğrula), sahte HTTP yanıtlarıyla koşul aktarımını, PostgreSQL kaydını ve açıklama sonuçlarını doğrular. **Ek canlı kitle doğrulaması (önceki seed):** [Gerçek Claude ile üç örneğin sonuçları](docs/content/PLAN.md#canlı-claude-kitle-doğrulaması): çok koşullu brief `200` ve `2/1/1`; belirsiz brief ve desteklenmeyen gruplar arası VEYA `422`. Yalnız geçerli örnekte önizleme kaydedildi. Taslak, onay veya gönderim isteği yapılmadı.

**Kurtarma sürümünde canlı prova:** [Haiku 5.5 low sonuçları](docs/content/PLAN.md#canlı-kitle-ve-taslak-kurtarma-sürümü-provası). Taze veride case brief’i `23/9/16` ve üç beklenen koşulu verdi. Türkçe B taslağı 7 parça, sıfır otomatik düzeltme ve doğrulanmış `done` ile tamamlandı; SMS 115, konu 47 karakterdi. Bu prova gerçek sağlayıcı bağlantısını doğruladı. Geçersiz çıktı kurtarması ayrı anahtarsız testlerde tetiklendi; canlı provada taslak kurtarması gerekmedi. Gönderim yapılmadı.

### Eval

`make eval` anahtarsız planı ve tahmini maliyeti gösterir. `.env` içinde `ANTHROPIC_API_KEY` varken `YES=1 EVAL_MAX_USD=1 make eval` canlı koşuyu başlatır. `EVAL_MODELS` ile virgülle ayrılmış `model:effort` çiftleri, `EVAL_LABEL` ile sonuç etiketi seçilebilir. Varsayılan üçlü Haiku 5.5 low/medium ve Sonnet 5.5 low; 14 sentetik brief için 69 işlem, düzeltmeler hariç yaklaşık **$0,18**. Komut gerçek token kullanımını kaynak fiyatlarla hesaplar; bu tutar fatura garantisi değildir.

Tablo ve deneme kayıtları `eval/results/<tarih>-<etiket>.md` ve `.jsonl` dosyalarına yazılır. [İlk canlı koşu tablosunda](eval/results/2026-12-09-catalog.md) üç çift de 23/23 işlemi ilk denemede geçti. Toplam ölçülen token maliyeti **$0,087834**. [Genişletilmiş koşuda](eval/results/2026-12-09-complex-catalog.md) 26 brief ve 132 işlem ölçüldü. Haiku low ve medium 43/44, Sonnet low 44/44; toplam token maliyeti **$0,184949**. [Katalog vakaları ve yöntem](docs/content/PLAN.md#karmaşık-brief-katalog-evali). Varsayılan **Haiku 5.5 low**; **Sonnet 5.5 low** yapılandırılabilir alternatif. [Seçimin gerekçesi](docs/DECISIONS.md#claudeu-kitle-ve-taslak-üretimine-bağla).

## Bilinen sınırlamalar

- Anahtarsız üretici tam eşleşen katalog örneklerinde hazır kuralı, diğer brief’lerde Kocaeli kuralını ve sahte metni kullanır. Serbest metni yorumlayan mod Claude’dur. Kural sözlüğü şehir ve son 1–365 gündeki sepet/satın alma olaylarıyla sınırlıdır. Koşullar **VE** ile birleşir, **VEYA** yalnız aynı şehir filtresindeki alternatiflerde vardır. Takvim pencereleri ve genel kural ağaçları yoktur.
- Gönderim, aynı PostgreSQL veritabanında advisory lock sahibi API sürecinde kanal başına en fazla 32 eşzamanlı çağrı kullanır. Varsayılan sahte gecikme deterministik 50–300 ms’dir. Hata içermeyen `none` modunda temiz Compose ile `sh tests/compose/delivery-throughput.sh` ile 1.000 SMS ve 1.000 e-posta tek denemede tamamlandı. Kuyruk başlangıcından kanalın son kabulüne **96,62 SMS/s** ve **97,37 e-posta/s** ölçüldü; API başlatma isteğinden durum sorgusunda tamamlanmayı görmeye **10,356 sn** geçti. Go yük testi kayan bir saniyedeki **çağrı başlangıçlarını** ayrıca denetler; sağlayıcı kabullerinin zamanlaması farklıdır. Bu, gerçek sağlayıcı kapasite garantisi değildir. Normal devirde yeni sahip, eski sahibin devam eden çağrıları bitirmesini bekler. Kilit oturumu zorla koparsa başlamış çağrı devralma sırasında bitmeye devam edebilir; aynı iş sağlayıcı idempotency anahtarıyla korunur. Bilinçli tekrar gönderme, gerçek sağlayıcı, birden fazla aktif gönderim sahibi, kullanıcı hesabı ve çok kiracılı kullanım kapsam dışıdır. Heartbeat yerel döngü canlılığını gösterir; bekleyen süreçte uzaktaki sahibin ilerlediğini kanıtlamaz. JSON ölçümleri zaman serisi veya harici uyarı üretmez.
- Case’in SMS sınırını Unicode kod noktasıyla ölçülen 160 karakter olarak uygular. Gerçek SMS’te GSM-7 dışı karakterler kodlamayı değiştirebilir; örneğin UCS-2’de tek parçanın sınırı 70 kod birimidir. Demo SMS parça sayısı veya ücret hesaplamaz. Seed telefonları yalnız mock’ta kullanılabilen `demo-sms:` hedefleridir.
- A/B için özel dağılım oranı, etkileşim takibi veya kazanan seçimi yoktur. Alıcı dili için tek açık yedek dil seçilebilir. Sunucu taslak yapısını, alanları ve uzunlukları doğrular; metnin dilini pazarlamacı onayda kontrol eder. [Teslim kontrol listesi](docs/handoff/TASKS.md) ürün dışındaki açık adımları ayrıca gösterir.
