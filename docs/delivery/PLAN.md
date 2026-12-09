# Gönderim uygulama planı

Aşağıdaki dilimler geliştirme sırasındaki test ve kararları kaydeder. İlk sürümlere ait tasarım ve test eşikleri tarihsel kanıttır. Güncel kullanım için [ana README](../../README.md), geçerli kararlar için [gönderim kararları](DECISIONS.md).

## CI güvenilirlik testi ve hız provası

- İlk GitHub Actions koşusunda iki test 16 saniyede 2.000 işi bitiremedi; 1.412 ve 1.330 iş tamamlandı, başarısız veya belirsiz iş yoktu. Donanımın hızını CI doğruluk koşulu yapma.
- Go testinde 2.000 iş, tek deneme ve makbuz, 32 eşzamanlı çağrı ve kayan saniyede 100 başlangıç denetimi kalır. 90 saniye yalnız takılma sınırıdır. En az 90 kabul/sn hedefi ayrı `sh tests/compose/delivery-throughput.sh` provasında kalır.

> Uygulama sırasında `executing-plans` ve `test-driven-development` becerilerini kullan. Kırmızı → yeşil → düzenleme sırasını koru.

## Gönderim işçisi sahipliği

- [x] **Kırmızı:** PostgreSQL’de iki ayrı bağlantı havuzu ve iki worker kullan. Birinci worker sağlayıcıda blokluyken ikinci worker’ın ne başka bir işi başlattığını ne `processing` işi kurtardığını doğrula. Normal durdurmada ilk worker çağrıyı bitirene kadar ikinci başlayamasın; bırakınca kalan işi alsın. Ayrı test `pg_terminate_backend` ile yalnız kilit oturumunu keser; eski sahibin yeni çağrı başlatmayı bıraktığını ve devralmayı doğrular. Geç sonuç yazımı, ikinci sahibin terminal durumunu değiştirmemeli.
- [x] **Yeşil:** `backend/internal/delivery/worker.go` ve aynı pakette küçük bir sahiplik yardımcısı: `db.Conn` üzerinde `pg_try_advisory_lock` ve sınırlı ping. Kilit almadan `Recover` veya dispatch yok. Normal kapanmada dispatcher ve devam eden çağrılar bitince aynı oturumda `pg_advisory_unlock`; başarısız unlock’ta oturumu havuza kilitli iade etme. `main.go` kilitsiz açılış `Recover` çağrısını kaldırır. `store.go` eski tek işçi yorumunu kaldırır; sonuç yazımı beklenen iş durumu ve deneme numarasıyla sınırlandırılır.
- [x] **Doğrulama:** Eski kodda bekleyen worker, sahip devam eden çağrısını bitirmeden başka işi başlattı. Yeni kodda iki worker testi normal devri, kilitsiz `Recover` çağrısının etkisizliğini, `pg_terminate_backend` sonrası devri ve geç yanıtın terminal işi değiştirmediğini doğruladı. Anahtarsız `make check`, `go test -race -count=1 ./...`, tarayıcı, Compose yeniden başlatma ve hız provaları geçti. Hız 96,70 SMS/s ve 97,23 e-posta/s. 8080 demosu değişmedi.

## Sağlayıcı idempotency sınırı

- [x] **Kırmızı:** Aynı `JobID` ile tekrar gönderim ikinci sağlayıcı kabulü oluşturmasın. Mock `provider_receipts` yazmadan yanıt kaybını üretir; worker `Status` ile kabulü doğrular. Worker makbuz yazamadan durursa yeni bağlantıyla toparlanır; kabul edilen iş ikinci kez gönderilmez. Son belirsiz denemede `Status` hatası `uncertain` üretir.
- [x] **Yeşil:** `backend/internal/delivery/{handler,mock,worker,store}.go` içinde `Send` ve `Status` sözleşmesi. `backend/internal/storage` içinde kalıcı mock kabul tablosu ve mevcut kabul kayıtlarından başlangıç aktarımı. Kabul doğrulanınca worker makbuz ve terminal durumunu bir işlemde yazar. Toparlanma `processing` işleri için uygulama makbuzunu ve gerekiyorsa sağlayıcı durumunu kontrol eder; sonuç bilinmiyorsa kör yeniden gönderim yapmaz.
- [x] **429:** Sağlayıcının sadece yanıt döndürdüğünü sına. Dispatcher, yanıtı işleyince kanal ve iş beklemesini uygulama tarafında atomik kaydeder; başarısız yazımda aynı kanal açık kalmaz. Önceki kapanma testi kaydedilmiş beklemeyi, eski sağlayıcı yazım testi worker’ın yazım hatasını sınayacak. `SIGKILL` aralığını README ve iki karar kaydında açıkça belgeleyin.
- [x] **Doğrulama:** Önceki mock, doğrudan çağrıda uygulama makbuzu yazdığı için kırmızı test başarısız oldu. Yeşilde kabul tek kaldı ve makbuzu yalnız işçi yazdı. PostgreSQL yükseltmesi ve yeniden başlatma testleri, `make check`, `make test-browser`, zamanlanmış Compose provası ve `go test -race -count=1 ./...` geçti. `none` modunda 2.000 işin hız ölçümü 97,36 SMS/s ve 97,93 e-posta/s. Canlı sağlayıcı ve 8080 değişmedi.

## Varsayılan mock’ta düşük oranlı hata

- [x] Kırmızı: 1.000 işin tamamı başarı verdi; `none` tanınmadı ve hata mesajında bulunmadı. Yeşilde oran aralıkları, deterministik gecikme, `none` başarısı ve mevcut karma mod geçti.
- [x] `mock.go` ortak hash ve profil başına sabit oran kullanır. Üç sabit sonuçlu Compose provası açıkça `none` kullanır.
- [x] Anahtarsız `make check`, `make test-browser` ve zamanlanmış yeniden başlatma geçti. Eşzamanlı tam test yükü altında ölçüm 90/s eşiğini geçemedi; tek başına yeniden çalıştırılan hız provası 97,55 SMS/s ve 97,90 e-posta/s ile geçti. Sağlayıcı idempotency ayrımı sonraki dilimdir.

## Kanal başına sınırlı paralel gönderim

[Ölçütler](SPEC.md#etkin-dilim-kanal-başına-sınırlı-paralel-gönderim). Tek API süreci, iki kanal ve mevcut PostgreSQL kuyruğu.

- [x] **Kırmızı:** Gerçek PostgreSQL’de 1.000 SMS ve 1.000 e-posta işi, 50 ms sağlayıcı gecikmesiyle çalışsın. Üst süre sınırı koy; kanal başına çağrı başlangıç zamanlarını sırala, her `i` ve `i-100` arasındaki fark en az bir saniye, ortalama başlangıç hızı en az 80/s ve en çok 32 devam eden çağrı olsun. Eski seri işçi süre/hız eşiğini geçemez. Ayrı testte iki onayın aynı içeriği kabul kaydından önce paralel çağrıya dönüşmesin. Depolama toparlanması sürerken devam eden bir çağrı tekrar sahiplenilmesin.
- [x] **Yeşil:** `backend/internal/delivery/worker.go` kanal başına tek dispatcher çalıştırır. Başlangıç hızını sağlayıcı çağrısı girişinde sınırla; 32 yuvası doluysa yeni iş ayırma. `store.go` kanal filtresiyle hazır işi seçer, devam eden eş içerikli işi sıralar, mevcut atomik izin/deneme ayırmasını korur. İki dispatcher ve çağrılar bitmeden `Recover` yapma. `429` kaydını iş seçimi dışında, deneme ayırma sırasında da denetle. Kontrol ile çağrı arasında bekleyen bir iş varsa `429` kaydından sonra çağrıya girmesin. Mevcut çalışmaya başlamış çağrıları geri almaya çalışma.
- [x] **Sahte gecikme:** `mock.go` iş/deneme hash’ini paylaşır. Varsayılan başarı 50–300 ms; `random` ve `retry-and-reject` sonuç dağılımları aynı. Test yardımcılarındaki çağrı kayıtlarını eşzamanlı kullanıma uygun yap; tamamlanma sırasını çağrı başlangıcı sırası sayma.
- [x] **Doğrulama:** Eski seri işçi 16 saniyede 269 işi tamamladı. Sabit 10 ms aralığa sorgu süresi eklendiği için halka pencere üst sınırın kaynağı oldu; kısa aralık çağrıları yayar. Go yük testinde kayan pencere 100 çağrıyı aşmadı. Anahtarsız `make check`, `make test-browser` ve geçici C araç zincirli imajda PostgreSQL ile `go test -race -count=1 ./...` geçti. `sh tests/compose/delivery-throughput.sh` ile temiz, portsuz Compose projesinde kuyruk başlangıcından son kabule 96,62 SMS/s ve 97,37 e-posta/s; ilk kabulden son kabule 99,13 SMS/s ve 99,95 e-posta/s ölçüldü. API başlatmadan gözlenen tamamlanmaya 10,356 sn geçti. 8080 demosu değişmedi.

## Kanal bazlı 429 beklemesi

[Ölçütler](SPEC.md#etkin-dilim-429-beklemesini-kanal-genelinde-uygula). Tek Go işçisi, gerçek PostgreSQL ve mevcut sahte sağlayıcı korunur.

- [x] **Kırmızı:** `backend/internal/delivery/retry_after_test.go` içinde `TestRetryAfterPausesOnlyAffectedChannel` ekle. İlk SMS’e belirlenebilir `429` ver; aynı kanal için farklı kampanyadan hazır SMS ve hazır e-posta bırak. PostgreSQL saatiyle çağrı başlangıçlarını kaydet. Önce e-posta bitiş tarihinden önce çağrılmalı, diğer SMS ancak bitişte veya sonrasında çağrılmalı. Mevcut kod ikinci SMS’i erken çağırmalı. İşçiyi yanıt sonrası, sonuç yazılmadan durduran ikinci koşuda aynı veritabanıyla toparlan; bekleme ve deneme bütçesi korunmalı.
- [x] **Sınırlar:** Son denemedeki `429` da başka SMS’i bekletmeli fakat dördüncü deneme açmamalı. Daha uzun kayıt kısalmamalı. Kanal kaydı yazımı başarısızsa sağlayıcı `503` dönmeli ve iş kaydı yarım güncellenmemeli. Mevcut `503` ve normal başarı yolları kanal beklemesi oluşturmamalı.
- [x] **Yeşil:** `backend/internal/storage/postgres.go` ve `migrations/013_delivery_channel_cooldowns.sql` ile kanal anahtarlı `delivery_channel_cooldowns(channel, blocked_until)` tablosunu ekle. `backend/internal/delivery/mock.go` içinde mevcut iş güncellemesi ile kanal UPSERT’ini tek atomik yazımda birleştir; `GREATEST` ile her kaydın kendi daha geç tarihini koru. `backend/internal/delivery/store.go` içindeki `nextJob`, aktif kanal kaydı olan işleri PostgreSQL saatine göre seçmesin. `worker.go` içindeki kanal hız sınırı ve iş bazlı deneme bütçesi değişmesin.
- [x] **Doğrulama:** PostgreSQL’de koşan işçi, yeniden başlatma ve son deneme vakalarının üçünde de eski kod ikinci SMS’i erken çağırdı. Kanal yazımı engellendiğinde eski kod `503` yerine `429` döndürdü. Düzeltmeyle bu vakalar ve şema 012 → 013 iş/kabul koruma testi geçti. Anahtarsız `make check` ve izole `make test-browser` (44 sahte teslimat) geçti. Tarayıcı provası varsayılan akışı, PostgreSQL testleri `429` davranışını kapsar. Çalışan 8080 demosu değişmedi.

## Plan saati API kapalıyken geçerse

[Zamanlama ölçütleri](SPEC.md#bonus-tek-seferlik-zamanlanmış-gönderim). Ürün kodu ve CI değişmez. `tests/compose/scheduled-restart.sh` temiz ve anahtarsız bir Compose projesinde public API ile onay ve plan oluşturur. Yalnız bu API kapsayıcısını durdurur, PostgreSQL saati planı geçene kadar bekler ve aynı veritabanıyla yeni API süreci açar. SQL yalnız gözlem içindir. İlk durum iki kuyruk işi ve sıfır deneme; son durum aynı kimlikte bir SMS, bir e-posta kabulü ve iş başına bir denemedir. Erken kabul olmadığını doğrula. Olumsuz provada yeni test kopyasında işçi başlatmayı kapat; test beklenen tamamlanma kontrolünde hata vermeli. Sonrasında README’de yalnız doğrulanmış senaryoları komut ve test adıyla listele.

**Sonuç:** `sh tests/compose/scheduled-restart.sh` geçti. API durduğunda plan gelecekteydi, süre dolduğunda iki iş sıfır denemeyle bekliyordu. Aynı PostgreSQL kapsayıcısına bağlanan yeni API süreci, aynı gönderimde iki işi birer denemeyle tamamladı; erken kabul yoktu. Yalnız geçici kopyada işçi başlatmayı kaldıran olumsuz prova, plan saati geçtikten sonra işler kuyrukta kaldığı için çıkış kodu `1` verdi. Her iki test projesi kaldırıldı; yerel demo değişmedi.

## Karma mock senaryosu

[Ölçüt](SPEC.md#gönderim-dilimi-tekrarlanabilir-karma-hata-senaryosu). Ürün değişiklikleri `mock.go` ile sınırlıdır. `mock_test.go` gerçek kuyruk senaryosunu kapsar; test yardımcısı toplam bekleme bütçesine süre tanır. README ve kök karar özeti yeni seçeneği açıklar.

- [x] **Kırmızı:** PostgreSQL kuyruk testi iki çalıştırmada da `random` ayarı tanınmadığı için beklendiği gibi kırıldı.
- [x] **Yeşil:** İş kimliği / deneme numarası karması sonucu ve gecikmeyi belirliyor. İki PostgreSQL çalıştırması da iki kabul ve üç denemede bir son başarısızlık üretti. Test zamanlamaya bağlı küresel çağrı sırası yerine iş başına sonuçları doğruluyor. Örneklem testi gecikmenin 200–900 ms aralığını ve hata çeşitliliğini doğruluyor.
- [x] **Doğrulama:** Anahtarsız `make check` ve `make test-browser` çıkış kodu `0`. Varsayılan tarayıcı senaryosu 44 sahte teslimatı tamamladı. Mevcut başarı ve ret modlarının PostgreSQL testleri geçti.

## Belge düzeltmesi: Tekilleştirme ve ret

[Ölçüt](SPEC.md#belge-ölçütü-tekilleştirme-ve-ret). Kök `DECISIONS.md` metnini `acceptedStatus`, `TestPermanentRejectionDoesNotSuppressLaterApprovedMessage`, alan karar kaydı ve README ile karşılaştır. Değişiklik belgeyle sınırlı; yeni kırmızı test yok. Anahtarsız `make check` ve `make test-browser` çıkış kodu `0`. Tarayıcı provasında 44 sahte teslimat tamamlandı. `git diff --check` geçti.

## Tamamlanan dilim: Tek seferlik zamanlanmış gönderim

**Hedef:** [Onaylanan zamanlama davranışını](SPEC.md#bonus-tek-seferlik-zamanlanmış-gönderim) mevcut onay akışına ve PostgreSQL kuyruğuna ekle. Tek işçi, mevcut sahte sağlayıcı ve anahtarsız demo korunur.

**Dosyalar:** `backend/internal/storage/postgres.go`, yeni `backend/internal/storage/migrations/005_scheduled_send.sql`, `backend/internal/delivery/{handler,store}.go` ve yeni `backend/internal/delivery/scheduled_test.go`, `frontend/src/{App.vue,api/delivery.ts,components/ApprovalStep.vue,components/DeliveryStep.vue}`, `README.md` ve gönderim doğrulama kaydı.

### Kırmızı: API ve PostgreSQL

- [x] `TestScheduleDelivery`: Onaylı bir istekte `scheduled_at` alanına gelecekteki RFC3339 saatini açık UTC farkıyla ver. `202` ve sonraki `GET` aynı UTC zamanını ve kimliği dönmeli. PostgreSQL’de plan ve her işin ilk `next_attempt_at` değeri aynı anı göstermeli; plan tarihinden önce deneme ve kabul sayısı sıfır olmalı. Alan verilmediğinde mevcut hemen gönderim akışını koru. Alıcısı olmayan plan zaman bilgisini korumalı ve sağlayıcı çağrısı oluşturmamalı.
- [x] `TestRejectInvalidSchedule`: Geçmiş, saat dilimsiz, geçersiz, boş ve `null` zaman yeni gönderimde `400` ve açıklayıcı hata döndürmeli. Gönderim, iş veya kabul oluşmamalı; aynı onay geçerli bir tarihle kullanılabilmeli. Bilinmeyen onay için mevcut `404` korunmalı.
- [x] `TestConcurrentSchedulesKeepFirstDelivery`: Farklı zamanlarla eşzamanlı istekler tek kimlik, tek iş kümesi ve kazanan isteğin değişmeyen zamanını döndürmeli. Aynı plan, saat geçtikten sonra aynı istekle tekrar açılabilmeli. Bu son durum için test kaydının zamanını yalıtılmış şemada geçmişe al; uzun süre bekleme.
- [x] `TestScheduledDeliveryWaitsAcrossRestart`: Gerçek PostgreSQL ve sahte sağlayıcı ile bir planı ileri tarihe yaz. Yeniden bağlanıp `Recover` çalıştır. Planın kimliği, saati ve işlerin ilk tarihi değişmemeli. Bir hazır gönderim ilerlerken planın sıfır denemede kaldığını doğrula. Yeni uygun alıcı ekle, mevcut alıcılardan birinin ismini değiştir ve diğer kanal iznini kapat. Ardından yalnız testte işlerin `next_attempt_at` değerini geçmişe çekerek kuyruğu serbest bırak. İşçi yeni alıcı eklememeli, sabit metni kullanmalı ve izinsiz işi **Atlandı** saymalı. Tarayıcı provası doğal saat geçişini ayrıca sınar.
- [x] `ANTHROPIC_API_KEY= make test` çalıştır. İlk zamanlama isteği, `scheduled_at` henüz tanınmadığından beklenen `400` ile başarısız olmalı.

### Yeşil: Mevcut kuyruğu kullan

- [x] Migration ile `deliveries.scheduled_at` adlı boş olabilen `timestamptz` alanını ekle. Mevcut gönderimler `NULL` kalır; iş tarihleri ve kabul kayıtları değişmez. Sürümü mevcut migration zincirine ekle.
- [x] `POST /api/deliveries`, alan yoksa hemen gönderir; alan varsa saat dilimi içeren RFC3339 değerini ayrıştırır. `scheduled_at` yalnız planlı gönderim yanıtında bulunur ve UTC olarak döner. Sözdizimi hatasını `400` ve `invalid_schedule` ile ayır. Geçmiş kontrolünü PostgreSQL saatiyle, işlem içinde yalnız yeni gönderim satırı ayrıldıktan sonra ve iş yazmadan önce yap; geçersizse işlemi geri al. Var olan bir gönderimin tekrarı sırf saati geçti diye reddedilmez. Aynı onayla eşzamanlı taleplerde benzersiz `approval_id` kuralı tek otorite olarak kalır.
- [x] Plan tarihini ve mevcut akışla seçilen alıcı/kanal/metin işlerini aynı işlemde yaz. Plan varsa işin ilk `next_attempt_at` değeri plan tarihi olur. Durum sorgusu ilk plan tarihini döndürür; sonraki `429` ve yeniden deneme tarihleri planı değiştirmez. İşçi, uygunluk kontrolü, tekilleştirme ve `Recover` davranışı değişmez.
- [x] `ANTHROPIC_API_KEY= make test` çalıştır. Yeni testler ve mevcut onay, kuyruk, hız, izin ve `429` testleri geçmeli.

### Arayüz ve son doğrulama

- [x] İzole anahtarsız Compose ve Chromium’da klavyeyle onaya git; mevcut arayüzde **Gönderimi zamanla** eyleminin bulunmadığını kaydet. Ardından onaylı ve henüz gönderimi olmayan içerik için etiketli **UTC tarih ve saat** girişi ve ayrı **Gönderimi zamanla** düğmesi ekle. Girdiyi tarayıcının yerel saat dilimine çevirmeden UTC olarak gönder. Hemen gönderim ve **Gönderimi izle** korunur. Hatalı tarih onayı silmez; zaman düzeltildikten sonra yeniden denenebilir. Gönderim ekranı kayıtlı UTC saatini gösterir; bekleyen işi **Zamanlandı** olarak belirtir ve süresi dolunca mevcut canlı sayaçlara geçer.
- [x] Chromium’u UTC dışı saat diliminde çalıştır. Klavyeyle bir UTC değer girip API’de ve ekranda aynı anı doğrula. Geciken işte sağlayıcı çağrısı olmadığını gerçek metriklerden kontrol et; doğal saat geçince işler ilerlemeli. Ayrı yeni örnekte hemen gönderimin iki kabul ürettiğini doğrula. İzole kaynakları kaldır.
- [x] Önceki sürüm şeması ve geçmişi bulunan izole veritabanını yükselt. Eski gönderim ve kabul kayıtlarının korunduğunu, yeni alanın boş olduğunu doğrula. Anahtarsız `make check` çalıştır. README’ye UTC demosunu ve sınırları ekle, kanıtı burada kaydet, görevi kapat ve commit et. Birleştirme, push veya canlı Claude çağrısı yapma.

**Sonuç:** Kırmızı testte zamanlama alanı `400` döndü ve tarih sütunu yoktu. Uygulamadan sonra tüm PostgreSQL regresyonları geçti. UTC dışı Chromium’da klavyeyle geçmiş tarih reddedildi; onay ve giriş korundu. Gelecek tarih seçilince ekran aynı UTC saatini gösterdi. Plan öncesi deneme sayısı sıfırdı, geri dönüp açmak aynı kaydı verdi ve saat doğal olarak geçince iki kabul yazıldı. Hemen gönderim de iki kabul üretti. PostgreSQL’de planlı kabuller, kayıtlı zamandan önce değildi. 004 → 005 yükseltmesi eski gönderim durumunu, iş tarihini, metni ve kabul kaydını korudu. Anahtarsız `make check` geçti.

## Tamamlanan dilim: Kapanmada 429 beklemesini koru

**Hedef:** [Onaylanan davranışı](SPEC.md#gönderim-dilimi-kapanmada-429-beklemesini-koru) gerçek PostgreSQL, tek Go işçisi ve mevcut sahte sağlayıcıyla doğrula. Sağlayıcı yalnız ilgili işin bekleme zamanını uzatır. Yeni tablo, migration, bağımlılık, API veya arayüz değişikliği yok.

**Dosyalar:** `backend/internal/delivery/{mock,store}.go`, yeni `backend/internal/delivery/retry_after_test.go`, `README.md` ve alan doğrulama kayıtları. İşçi akışı ve `Recover` durum geçişleri değişmez.

### Kırmızı

- [x] `TestRetryAfterSurvivesWorkerStop`: Gerçek SMS işini sıraya koy. Sağlayıcı sarmalayıcısı ilk çağrıdan hemen önce PostgreSQL saatini okusun, gerçek `MockProvider.Send` ile `429` alsın ve yanıtı işçiye döndürmeden işçi bağlamını iptal etsin. İşçinin durmasını bekle. İş `processing`, deneme sayısı `1`, kabul sayısı `0` kalsın. `next_attempt_at`, okunan veritabanı saati + yanıttaki süre kadar ileri olmalı. Yeni DB bağlantısı ve işçiyle `Recover` çalıştır. Tarih değişmemeli; sonraki gerçek çağrı bu tarihten önce başlamamalı, aynı iş kimliğiyle deneme `2` olmalı ve tek kabul üretmeli. Diğer hazır işte bekleme uygulanmadığını mevcut `TestMockProvider429DoesNotBlockReadyEmail` ile koru.
- [x] `TestRetryResultDoesNotShortenPersistedDeadline`: Ayrılmış bir işte uygulamanın yazacağı gecikmeden daha ileri bir `next_attempt_at` hazırla. `finishAttempt(..., "queued", ...)` çalışınca tarih kısalmasın; iş `queued`, deneme sayısı sabit kalsın. Böylece sonuç yazımı ve toparlanma ayrı sınanır.
- [x] `TestMockRateLimitRequiresDurableDeadline`: Yalnız `processing` durumda bekleme uzatmasını reddeden geçici PostgreSQL tetikleyicisiyle yazım hatası üret. Ayrılmış işe gerçek `MockProvider.Send` çağır. Sağlayıcı `429` veya kabul yerine yeniden denenebilir `503` vermeli; işin tarihi ve deneme sayısı değişmemeli. Tetikleyici yalnız testte bulunur.
- [x] `ANTHROPIC_API_KEY= make test` çalıştır. Beklenen ilk hatalar: kapanmada tarih yalnız asgari deneme süresinde kalır, normal sonuç daha ileri tarihi kısaltır, yazım engelliyken sağlayıcı yine `429` bildirir.

### Yeşil

- [x] `MockProvider.Send` içindeki `mockRateLimited` yolunda, mevcut 2 saniyelik süreyi hem bekleme kaydında hem dönen `ProviderError.RetryAfter` değerinde kullan. `delivery_jobs.next_attempt_at` alanını PostgreSQL saatiyle `GREATEST(mevcut, şimdi + süre)` olarak güncelle. Yalnız bu işin ayrılmış denemesi güncellenir; beklenen tek satır yazılmadıysa veya depolama hatası varsa mevcut yeniden denenebilir `503` yolunu kullan. Başarılı yazım sonrası `429` döndür; kabul kaydı ekleme.
- [x] `finishAttempt` yeniden kuyruğa alınan işte `GREATEST(mevcut, hesaplanan)` ile yalnız ileri gitmelidir. Son durumlar mevcut davranışı korur. Böylece uygulama geri çekilmesi ve sağlayıcı alt sınırından daha geç olan tarih geçerli olur. `Recover` tarihi değiştirmez; `nextJob` yalnız zamanı gelen işi seçmeye devam eder. Yeni bekleme yalnız ilgili işe uygulanır.
- [x] `ANTHROPIC_API_KEY= make test` çalıştır. Deneme bütçesi, tek kabul, kayıp yanıt, diğer kanal, kanal izni ve hız sınırı testleri geçmeli.

### Doğrulama

- [x] Anahtarsız izole Compose’da `retry-and-reject` modunu klavyeyle çalıştır. Bekleme görünmeli; sonuç bir SMS kabulü, bir e-posta reddi, SMS/e-posta için `2/1` ayrılmış deneme olmalı. Kapanma aralığının kanıtı deterministik PostgreSQL testidir; tarayıcı provasında sahte ağ yanıtı veya gerçek Claude çağrısı yoktur.
- [x] `ANTHROPIC_API_KEY= make check` çalıştır. README’de yalnız sahte sağlayıcı için geçerli garantiyi açıkla. Sonucu burada kaydet, [görevi](TASKS.md) kapat ve commit et. Dalı birleştirme, yayın yapma veya oturum kayıtlarını değiştirme.

**Sonuç:** Kırmızı testlerde kapanınca 2 saniyelik sağlayıcı beklemesi kayboldu, sonuç yazımı daha geç tarihi kısalttı ve yazım engelliyken sağlayıcı `429` döndürdü. Düzeltmeden sonra anahtarsız `make test` ve `make check` geçti. Yeni işçi kayıtlı tarihten önce çağrı yapmadı, aynı iş anahtarıyla ikinci denemeyi yaptı ve tek kabul bıraktı. İzole Docker Chromium’da hata modu klavyeyle **Yeniden deneme bekliyor: 1**, ardından bir başarı ve bir ret gösterdi; PostgreSQL ve ölçümler SMS/e-posta için `2/1` denemeyi doğruladı. Ayrı varsayılan akışta birer denemede iki kabul alındı.

## Tamamlanan dilim: Denemeden önce kanal iznini denetle

**Hedef:** [Onaylanan davranışı](SPEC.md#gönderim-dilimi-denemeden-önce-kanal-iznini-denetle) mevcut tek işçi, PostgreSQL ve **Atlandı** sayacıyla sağla. Yeni durum, migration, bağımlılık veya API değişikliği yok. `429` toparlanması ayrı dilimdir.

**Dosyalar:** `backend/internal/delivery/{worker,store}.go`, yeni `backend/internal/delivery/consent_test.go`, kanal uygunluğunun ortak SQL ifadeleri için `backend/internal/audience/store.go`, `README.md` ve bu alanın doğrulama kaydı.

### Kırmızı

- [x] `TestWorkerRechecksQueuedChannelEligibility`: SMS ve e-posta işi olan gerçek bir PostgreSQL gönderimi oluştur. İşçiyi başlatmadan SMS iznini kapat; tablolu örneklerde telefonu `NULL` veya boş yap; silinme örneği için iş yazıldıktan sonra sahte alıcının olaylarını ve ardından alıcı kaydını sil. İzin ve iletişim bilgisi testlerinde e-posta çağrısı ilerler; kaydı silinen alıcıya hiçbir çağrı gitmez. Atlanan işler sıfır ayrılmış deneme ve sıfır kabul bırakır. Aynı gönderimin durum ve `/api/metrics` yanıtları atlamayı ayrı gösterir.
- [x] `TestWorkerRechecksConsentBeforeRetry`: İlk SMS denemesi gerçek sahte sağlayıcıdan `429` alsın. Yeniden deneme beklerken izni kapat. İş **Atlandı** olur, SMS deneme sayısı bir ve kabul sayısı sıfır kalır; diğer kanal etkilenmez. İzni geri aç ve aynı onayı yeniden başlat; atlanan iş yeniden kuyruğa girmez. SMS işini önce sıraya koy; e-posta sağlayıcı çağrısını test kanalıyla bekletirken SMS’in `retrying` olduğunu doğrula ve izni kapat. Sonra e-posta çağrısına izin ver; yalnız uykuya güvenme.
- [x] `TestWorkerKeepsAcceptedDeliveryAfterConsentRevocation`: Kabul kaydı yazıldıktan sonra yanıtı kaybolan bir işte izin kapanmış olsa da kurtarma sonucu **Gönderildi** kalır. Tek kabul vardır ve ikinci sağlayıcı çağrısı yapılmaz.
- [x] `ANTHROPIC_API_KEY= make test` çalıştır. İlk iki yeni testte engellenmesi gereken sağlayıcı çağrısının yapıldığını veya **Atlandı** sonucunun oluşmadığını gör. Kabul kaydını koruyan test, mevcut davranışın değişmemesi için yazılmıştır.

### Yeşil

- [x] Önizleme ve gönderimde aynı izin/iletişim bilgisi ölçütlerini kullan. `reserveAttempt(ctx, id) (int, error)` içinde işin alıcısını ve kanalını veritabanından oku. Uygunluğu deneme ayıran tek SQL ifadesinin anlık görünümünde hesapla: uygun iş `processing` olur ve deneme sayısı artar; uygun olmayan iş `skipped` olur, deneme sayısı ve tarihi değişmez. Eksik kullanıcı uygun değildir. Atlamada `0`, ayrılan çağrıda deneme numarası, SQL hatasında hata döndür; hata ve atlamayı birbirine karıştırma.
- [x] İşçi önce mevcut kabul/tekilleştirme kontrolünü korur; ardından `reserveAttempt` sonucu `0` ise sağlayıcı çağrısı yapmadan sıradaki işe geçer. SQL hatası mevcut toparlanma yoluna gider. Uygun işin değişmez içeriği, çağrı süresi, hız sınırı ve yeniden deneme davranışı korunur. Çağrı boyunca veritabanı işlemi veya kilit açık kalmaz.
- [x] `ANTHROPIC_API_KEY= make test` çalıştır. Yeni ve mevcut PostgreSQL testleri, sıfır ek kabul ve bekleyen iş bırakılmadığını doğrulasın.

### Doğrulama

- [x] İzole anahtarsız Compose ve Chromium’da örnek kampanyayı klavyeyle başlat. Yalnız prova veritabanında yeni SMS işini başlangıçta ileri tarihe al; e-posta gerçek sahte sağlayıcıdan geçsin. SMS iznini kapat ve işin beklemesini kaldır. Ekranda **Atlandı: 1**, **Gönderildi: 1**; PostgreSQL ve `/api/metrics` yanıtında sıfır SMS denemesi ve tek e-posta kabulü bekle. Geçici zamanlama düzeni ürün koduna girmez. Ayrı temiz provada varsayılan başarı akışını da doğrula.
- [x] `ANTHROPIC_API_KEY= make check` çalıştır. README’de izin kontrolü ve sınırını açıkla; test ve tarayıcı kanıtını bu plana kaydet. Yalnız kanıtlanan [görevi](TASKS.md) kapatıp commit et. Dalı birleştirme, yayın yapma veya AI oturum kayıtlarını değiştirme.

**Sonuç:** Kırmızı çalıştırmada izni kapatılmış, iletişim bilgisi silinmiş veya kaydı silinmiş alıcıya çağrı gitti; bekleyen SMS yeniden denendi. Yeşil çalıştırmada `make test` ve anahtarsız `make check` geçti. Önceki sağlayıcı kabulü, değişmez metin ve yeniden deneme bütçesi korundu. İzole Docker Chromium klavye provasında iş kuyruktayken SMS izni kapatılınca **Atlandı: 1**, **Gönderildi: 1** görüldü. PostgreSQL ve ölçümler SMS için sıfır deneme ve kabul, e-posta için tek deneme ve kabul gösterdi. Ayrı taze Compose projesinde varsayılan akış iki kabul üretti.

## Tamamlanan dilim: Hız sınırı ve güvenli yeniden deneme

**Hedef:** Sahte sağlayıcı hatalarından güvenli biçimde toparlan; aynı mesajın ikinci teslimatını önle ve arayüzde atlanan işleri ayırt et.

**Mimari:** Tek Go işçisi ve PostgreSQL ile devam et. Deneme durumu işler üzerinde, sahte sağlayıcının kabulü ayrı bir tabloda saklanır. [Onaylanan gereksinimler](SPEC.md#güvenilirlik-dilimi-hız-sınırı-ve-güvenli-yeniden-deneme) · [Tekilleştirme kararı](DECISIONS.md#yeniden-deneme-ve-mesaj-tekrarını-ayrı-ele-al).

**Sınırlar:** Yeni bağımlılık, servis veya API anahtarı yok. Kanal başına kayan bir saniyede en fazla 100 gönderim çağrısı. İş başına en fazla üç çağrı. Onay, kanal izni, gerçek mesaj göndermeme ve klavye akışı korunur.

### 1. Kalıcı kabul ve **Atlandı** durumu

**Dosyalar:** `backend/internal/storage/postgres.go`, `backend/internal/storage/migrations/002_delivery_reliability.sql`, `backend/internal/delivery/{mock,handler,store,worker,reliability_test}.go`, `backend/cmd/api/main.go`, `frontend/src/api/delivery.ts`, `frontend/src/components/DeliveryStep.vue`.

- [x] **Kırmızı:** `TestAcceptedContentIsSkippedAcrossApprovals` aynı alıcı/kanal/içerikle iki farklı onay başlatır. İlkinde `sent: 1`, ikincisinde `skipped: 1` ve `sent: 0`, toplamda bir sağlayıcı kabulü bekle. İki onay eşzamanlı başlatıldığında da toplamda tek kabul ve tek atlama olmalı. Alıcı, kanal, gövde veya e-posta konusu tek başına değişirse ayrı kabul; önceki ret varsa atlama yok. `TestProviderAcceptanceIsIdempotent` aynı iş kimliğiyle kabulden sonra kaybolan yanıtı ve yeni sağlayıcı örneğiyle güvenli tekrarı doğrular. `TestReliabilityMigrationPreservesSentJobs` eski şema ile bir `sent` işi kurar; yükseltme iki kez çalışınca iş, onay ve gönderim kimliği korunmalı ve aynı içerik yeniden teslim edilmemeli. `make test` ile bu davranışların eksik olduğunu gör.
- [x] **Yeşil:** İlk şemadan sonra tek işlemde numaralı migration uygula. `delivery_jobs` tablosuna `attempts`, `next_attempt_at`, `skipped` durumu; sağlayıcı için `provider_receipts(job_id PRIMARY KEY, accepted_at)` ekle. İçerik için benzersizlik kısıtı ekleme. Kabul geçmişindeki alıcı ve kanal işten, konu ve gövde değişmez onaydan okunur. `Message.JobID int64` teslimat anahtarıdır; `NewMockProvider(db *sql.DB) *MockProvider`, `Send(context.Context, Message) error` ve `Accepted(context.Context, int64) (bool, error)` sağlar. Kabul kaydı sağlayıcı yanıtından önce yazılır. İşçi önce kendi kabulünü, sonra eşleşen başka kabulü kontrol eder. Yükseltilmiş demoda eski `sent` durumları da önceki kabul kanıtı sayılır; `failed` ve `uncertain` sayılmaz. İşçi aynı işin kabulünü `sent`, başka işin eşleşen kabulünü `skipped` yapar. Her iki durumda yeni sağlayıcı çağrısı yapmaz. `Status.Skipped` alanını API’ye ekle; Vue’da **Atlandı** sayacını göster ve sıfır alıcı mesajından ayır.
- [x] **Doğrula:** `make test` geçer. Ayrı Compose projesinde iki ayrı onayla aynı örnek mesajı çalıştır; gerçek tarayıcıda ilk gönderim **Gönderildi**, ikincisi **Atlandı** gösterir. Var olan hedef ve izin testleri geçmeye devam eder. Commit: `Record mock delivery receipts`.

**Sonuç:** İlk kırmızı çalıştırmada aynı içerik ikinci onayla tekrar gönderildi. Migration, kalıcı kabul ve atlama eklendikten sonra `make check` geçti. İzole Compose ve Chromium’da klavyeyle iki farklı onay oluşturuldu; ilk gönderim **Gönderildi: 2**, ikincisi **Atlandı: 2** gösterdi. Sıfır alıcı açıklaması gösterilmedi.

### 2. Sınırlı yeniden deneme ve kanal hızı

**Dosyalar:** `backend/internal/delivery/{mock,handler,store,worker,reliability_test}.go`, `backend/cmd/api/main.go`, `README.md`. Birinci adımdaki iş kimliğini, kabul sorgusunu ve migration alanlarını kullan.

- [x] **Kırmızı:** `TestRetriesHonorBackoffAndLimit` ilk denemeden sonra en az 1 s, ikinciden sonra en az 2 s bekler; `Retry-After` daha uzunsa o süre geçerli; üçüncü başarısız çağrı terminal, kalıcı ret tek çağrı. `TestRetriesSurviveRestart` bekleme ve sayacı yeni işçide korur; son çağrının kabul yanıtı kaybolduysa kabul kaydını okuyup dördüncü çağrı yapmaz. `TestChannelRateLimit` her kanalda bir saniyelik yarı açık aralıkları kontrol eder, yeniden denemeleri sayar, diğer kanalın hızını paylaşmadığını ve yeniden başlatmada sınırın aşılmadığını doğrular. `make test` ile ilgili davranışların eksik olduğunu gör.
- [x] **Yeşil:** Sahte sağlayıcı başarı, gecikme, geçici hata, kalıcı ret, `429` ve kabulden sonra yanıt kaybını belirlenebilir biçimde üretir. `ProviderError{Retryable bool, RetryAfter time.Duration}` ile ret ve bekleme bilgisini taşı. Kuyruktan yalnız zamanı gelen işi seç. Kabul ve tekrar kontrolünü tamamladıktan sonra, çağrıdan hemen önce deneme sayısını kalıcı artır. Bu yazımdan sonra servis kapanırsa ayrılan deneme bütçesini geri verme. Her çağrıya 5 s zaman aşımı uygula. Sonuç belirsizse yeniden başlatmada önce kalıcı kabulü sorgula; kabul yoksa kalan deneme bütçesiyle aynı anahtarı kullan, aksi halde başarısız iş olarak sonlandır. Sıradaki deneme zamanını PostgreSQL’de sakla. Kanal başına çağrılar arasında en az 10 ms bırak; işçi yeniden başladığında ilk çağrıdan önce en az 1 s bekle. Bekleyen bir kanal veya iş diğer kanalın hazır işini bloke etmesin. Kabul sorgusu gönderim girişimi sayılmaz.
- [x] **Doğrula:** `make check` geçer. `docker compose up --build` ile anahtarsız demoyu ve klavye akışını doğrula. Kayıp yanıt, `429`, terminal hata ve **Atlandı** sonuçlarını test kaydına yaz. README sınırlarını güncelle, [görevi](TASKS.md) yalnızca sonuçlar geçince kapat. Commit: `Retry mock deliveries within channel limits`.

**Sonuç:** İlk çalıştırmada geçici hata tek çağrıda kalıyor, gecikmiş iş erken başlıyor ve yeniden başlatılan işçi kabul edilmiş son denemeyi başarısız sayıyordu. Gerçek PostgreSQL testleri yeşilde üç çağrı sınırını, `429` beklemesini, kalıcı reddi, son deneme yanıt kaybını ve yeniden başlatma sonrası deneme zamanını doğruladı. Her iki kanalda 100'den fazla çağrı içeren test kayan bir saniyelik pencereleri ve geçici hatada aynı anahtarın tekrar kullanılmasını kontrol etti. `make check` geçti. İzole Docker Chromium akışında iki onay sonrası **Gönderildi: 2** ve **Atlandı: 2** görüldü; PostgreSQL’de yalnızca iki sağlayıcı kabulü vardı.

### İnceleme odağı

- Kabulden sonra yanıt kaybı ve üçüncü denemede yeniden başlatma: aynı kabul tekrar yazılmaz.
- İki farklı onay aynı anda başlatıldığında tek kabul, bir atlama; aynı onayı yeniden başlatmak ise yeni iş yaratmaz.
- E-postada sadece konu değişince yeni teslimat; sağlayıcı kalıcı ret vermişse aynı içerik yeniden onaylanabilir.
- Eski Compose volume’u yükseltilirken gönderim geçmişi korunur ve bilinen tekrarlar atlanır.
- Durum ekranı tüm işleri atlanan gönderimi sıfır alıcılı gönderim gibi göstermez.

## Tamamlanan dilim: PostgreSQL kalıcılığı

**Hedef:** Mevcut arayüzü koru. Onay, gönderim ve işleri PostgreSQL’de sakla; yeniden başlatma ve eşzamanlı başlatmayı gerçek veritabanıyla doğrula.

**Mimari:** Mevcut Go servisi ve tek işçi devam eder. PostgreSQL işlerin tek kaynağıdır. [Onaylı model](DECISIONS.md#onay-gönderim-ve-işi-ayrı-kaydet) · [Kabul ölçütleri](SPEC.md#kalıcılık-dilimi-onaylar-ve-gönderim).

**Teknoloji:** `postgres:18-alpine` ve Go `database/sql` ile [`pgx/v5/stdlib` v5.13.0](https://github.com/jackc/pgx/releases/tag/v5.13.0). Tek yeni doğrudan Go bağımlılığı; ORM, ayrı kuyruk servisi ve API anahtarı gerekmez.

### Dosyalar ve sınırlar

- `backend/internal/storage/postgres.go`, `schema.sql`: `Open(ctx context.Context, dsn string) (*sql.DB, error)` ve `Migrate(ctx context.Context, db *sql.DB) error`. İlk şemayı tekrar çalıştırılabilir ve tek işlem içinde uygula. `backend/go.mod`, `backend/go.sum`, `backend/Dockerfile`: sürücüyü sabitle ve Docker derlemesine ekle.
- `backend/internal/approval/handler.go`, `store.go`, `handler_test.go`: `NewHandler(db *sql.DB) *Handler`; `(*Handler).Get(ctx context.Context, id string) (Snapshot, error)`. Onay içeriğini aynı doğrulama kurallarıyla yaz; bulunmayan kaydı `sql.ErrNoRows` ile ayırt et.
- `backend/internal/delivery/handler.go`, `store.go`, `handler_test.go`: `NewHandler(db *sql.DB, approvals *approval.Handler, users []audience.User, now func() time.Time, send func(context.Context, Message) error) *Handler`. `(*Handler).Recover(ctx context.Context) error` işçi başlamadan belirsiz işleri işaretler; `(*Handler).Run(ctx context.Context)` kuyruk işçisini yürütür. Testlerde gerçek PostgreSQL bağlantısı, sağlayıcı sınırında kontrollü gecikme ve hata kullanılır.
- `compose.yaml`, `compose.test.yaml`, `Makefile`, `backend/cmd/api/main.go`, `frontend/nginx.conf`, `README.md`: uygulama ve test için birbirinden ayrı PostgreSQL. Demo için kalıcı Docker volume ve hazırlık denetimi; testlerde geçici veritabanı ve test sonunda temizleme. Uygulama, şema ve toparlama hazır olmadan HTTP isteklerini kabul etmez. Arayüz ve uç noktaların JSON biçimi değişmez.

### Kırmızı

- [x] `TestApprovalSurvivesRestart`: geçerli onayı ilk bağlantıyla oluştur (`201`); yeni bir bağlantı ve yeni işleyiciyle aynı onayı oku. SMS, e-posta ve segment alanlarının değişmediğini doğrula. Geçersiz onay testlerini ve Unicode sınırlarını koru.
- [x] `TestConcurrentStartsShareOneDelivery`: sekiz eşzamanlı istekten tek gönderim kimliği ve iki izinli iş çıkmalı. Yeni bağlantı ve işleyicide tekrar başlatınca aynı kimlik ve iş sayısı dönmeli. `TestEnqueueIsAtomic`: veritabanında işlerden birinin eklenmesini hata ile durdur; başarılı yanıt, gönderim kaydı veya yarım iş grubu kalmamalı.
- [x] `TestWorkerRecoversPendingJobs`: PostgreSQL’de bir `sent`, bir `processing`, bir `queued` iş bırak. Yeni işçi yalnız `queued` işi sağlayıcıya iletsin. Sonuç `queued: 0`, `sent: 2`, `failed: 1`; belirsiz iş veritabanında `uncertain` kalmalı. `TestNoRecipientsAndProviderFailure`: sıfır işli gönderim yeniden açılabilmeli, reddedilen iş yalnız `failed` sayılmalı.
- [x] `TestDatabaseUnavailable`: gerçek, bağımsız test bağlantısını kapat. Onay yazma, gönderim başlatma ve durum okuma `503` dönmeli; yanıtta DSN, SQL veya yeni kimlik bulunmamalı. Çalışan veritabanında bilinmeyen kimlik `404` kalmalı.
- [x] `make test` ile PostgreSQL davranış testlerinin henüz karşılanmadığını doğrula. Test bağlantıları ve işçiler süre sınırlı olsun; test veritabanı demoyu etkilemesin.

### Yeşil

- [x] `approvals`: `id`, `city`, `lookback_days`, `sms`, `email_subject`, `email_body`, `approved_at`. `deliveries`: `id`, `approval_id`, `started_at`. `delivery_jobs`: `id`, `delivery_id`, `recipient_id`, `channel`, `status`. Kimlik ve benzersizlik kurallarını veritabanında uygula. `approval_id` ve `delivery_id` için yabancı anahtar kullan. `recipient_id` mevcut sabit sahte kimliktir; `users` tablosu bu dilime girmez.
- [x] Başlatma tek işlemde gönderimi oluşturur ve tüm işleri ekler. Aynı `approval_id` zaten varsa mevcut gönderimi okur. Bilinmeyen kimlik `404`, depolama hatası genel `503`. `GET`, sayaçları işlerden hesaplar: `queued` ve `processing` bekleyen; `sent` gönderilen; `failed` ve `uncertain` başarısız toplamına girer. Sıfır işli gönderim `200` ile tüm sayaçlarda sıfır döndürür.
- [x] İşçi bir işi kısa işlemle `processing` yapıp işlemi kapatır, sonra sağlayıcıyı çağırır. Sonucu `sent` veya `failed` olarak kaydeder. Depolama hatası yüzünden işin sonucu kaydedilemezse sağlayıcıyı yeniden çağırma. Başlangıçta veya depolama kesintisi sona erdiğinde `Recover`, kalan `processing` işlerini `uncertain` yapar. Bu dilimde aynı veritabanında tek işçi varsayılır.

### Kalıcılık doğrulaması

- [x] `make check` ve `docker compose up --build` ile anahtarsız demoyu doğrula. Ayrı Compose projesinde onaydan sonra API’yi yeniden başlat; aynı onayla gönderim başlat. Gönderim başladıktan sonra API’yi tekrar başlatıp aynı kimliği ve sayaçları doğrula. Başka projelerin servislerine dokunma.
- [x] Docker Chromium’da klavyeyle örnek onay ve gönderimi tamamla; gönderim sırasında durum sorgusu kesilirse tekrar denemede son duruma ulaş. Sonuçları kaydet, README sınırlarını güncelle ve yalnız geçen kontrollerle [görevi](TASKS.md) kapat.

**Sonuç:** İlk kırmızı çalıştırmada yeni işleyiciyle onay bulunamadı ve durum sorgusu `404` verdi. PostgreSQL bağlantısından sonra `make test` geçti. Geçici depolama hatası için eklenen test önce işçinin kuyruğu bıraktığını gösterdi; toparlama sonrası bekleyen iş işlendi. `make check` geçti. Docker Chromium’da API kapsayıcısı onaydan sonra yeniden oluşturuldu; aynı onayla gönderim başladı. Gönderim sırasında API durduğunda durum sorgusu gerçek `502` aldı. API geri dönünce, klavyeyle yeniden deneme mevcut gönderim kimliğini ve sayaçları açtı.

**Uygulama kararı:** API yeniden oluşturulunca Nginx eski kapsayıcı adresine bağlanıyordu. Bkz. [Docker DNS kararı](../infra/DECISIONS.md#api-adresini-docker-dns-ile-yeniden-çöz).

## Önceki dilim: Bellekte sahte gönderim

**Hedef:** Onaylı kampanyayı klavyeyle kuyruğa al ve sahte teslimat durumunu aynı ekranda izle.

[Görevler](TASKS.md) · [Onaylanan gereksinimler](SPEC.md) · [Kuyruk kararı](DECISIONS.md)

## Değişecek dosyalar

- `backend/internal/audience/`: `Segment.Matches(user User, now time.Time) bool` ile önizleme ve gönderimde aynı eşleşme kuralını kullan. Örnek veriyi ve sabit saati iki akış için tek yerde tut. Sahte kullanıcılara sabit kimlik, SMS izni ve e-posta izni ekle.
- `backend/internal/delivery/handler.go`, `handler_test.go` ve `mock.go`: Onay kaydını oku, işleri ve sayaçları oluştur, işçiyi çalıştır ve sahte sağlayıcıya ilet. `backend/cmd/api/main.go`: Onay işleyicisinin tek örneğini gönderimle paylaş ve rotaları bağla.
- `frontend/src/api/delivery.ts`, `frontend/src/App.vue`, `frontend/src/components/ApprovalStep.vue` ve `frontend/src/components/DeliveryStep.vue`: Başlatma ve durum sorgusu, klavye geçişi ve sayaçlar. `README.md`: Kurulum adımları ve sınırlar.

## Kırmızı

- [x] Gerçek HTTP işleyicilerinden iki onay al: aynı segment, farklı metin. İlk onay kimliğiyle gönderim başlat. Sağlayıcı çağrısını kanalla bekletirken HTTP yanıtı dönmeli: `202`, `queued: 2`, `sent: 0`, `failed: 0`. Biri yalnızca SMS, diğeri yalnızca e-posta iznine sahip iki eşleşen alıcı kullan; segment dışındaki izinli alıcıya ve izinsiz kanallara iş açılmamalı. Sağlayıcıya ikinci onayın değil, ilk onayın tam metni gitmeli.
- [x] Aynı onay için eşzamanlı ve tekrarlanan başlatmalar aynı gönderim kimliğini döndürür; sağlayıcı her iş için bir kez çağrılır. Eksik, bozuk veya fazladan alanlı istek `400`, bilinmeyen onay `404` döndürür ve iş açmaz. Sıfır uygun alıcıda bütün sayaçlar `0` kalır. Sağlayıcı bir işi reddederse o iş yalnızca `failed` sayılır. Bilinmeyen gönderim kimliğine durum sorgusu `404` döndürür. `make test` ile davranışların henüz bulunmadığını gör.
- [x] Mevcut demoda Docker Chromium ile klavyeden onaya ulaş. **Gönderimi başlat** henüz bulunmadığı için tarayıcı kontrolü başarısız olmalı.

## Yeşil

- [x] `POST /api/deliveries` yalnızca `{ "approval_id": "…" }` kabul eder. `GET /api/deliveries/{id}` ve başarılı başlatma aynı biçimi döndürür: `{ "delivery_id": "…", "queued": 2, "sent": 0, "failed": 0 }`. Gönderim kimliğini sunucu üretir; onay kimliğine göre tekilleştirme ve kuyruk ekleme aynı kilit altında yapılır. İşçi sağlayıcıyı kilit dışında çağırır; iş sonuçlanana kadar `queued` sayısına dahildir.
- [x] Sağlayıcı sınırı `func(context.Context, Message) error`. `Message`, sahte kullanıcı kimliğini, `sms`/`email` kanalını ve ilgili onaylı metni taşır. Demo sağlayıcısı kısa gecikmeyle başarı döndürür; ağ isteği yapmaz. Testlerde sağlayıcı sınırından gecikme ve hata verilir; seçim, kuyruk ve durum mantığı gerçek kodla doğrulanır.
- [x] Vue’da gönderim düğmesini yalnızca güncel onaydan sonra göster. Başlatma sürerken ikinci istek açma ve düzenlemeyi engelle; hata olursa metni ve onayı koru. Başarıda **Gönderim** başlığına odaklan. Durumu istekler üst üste binmeden düzenli sorgula; sayaçlar bittiğinde veya ekrandan çıkınca dur. Sorgu hatasında son durumu ve tekrar deneme seçeneğini göster. **Geri** önizlemeye döner; sunucudaki iş sürer ve aynı onayla tekrar açıldığında mevcut gönderim görünür.

## Doğrulama

- [x] `make check` Docker’da biçim, lint, tip denetimi ve Go testlerini geçirir. `docker compose -p scc-keyless up --build -d` ile demoyu derle ve başlat.
- [x] Docker Chromium’da fare kullanmadan örnek kampanyayı onayla ve gönderimi başlat. Başlıktaki odağı, canlı sayaç geçişini, iki sahte teslimatı ve geri dönüp aynı gönderimi yeniden açmayı doğrula. Onaysız veya değişmiş sürümde düğme görünmemeli. Ayrı bir geçici kurulumda API’yi onaydan sonra yeniden başlat; eski onay `404` döndürünce hata ve mevcut form ekranda kalmalı.
- [x] Sonuçları bu dosyaya kaydet, README’yi güncelle ve [görevi](TASKS.md) yalnızca kontroller geçerse kapat. Değişikliği `feat/delivery/queue-approved` dalına commit et.

**Kapsam:** Yeni bağımlılık veya Compose servisi yok. Onaylar, kuyruk ve durumlar yeniden başlatmada silinir. Kalıcılık, hız sınırı, yeniden deneme ve denemeler arası tekilleştirme sonraki çekirdek dilimlerdir.

**Sonuç:** Go testleri önce gönderim uç noktaları bulunmadığından `404` verdi; uygulamadan sonra geçti. Docker Chromium kontrolü önce gönderim düğmesi bulunmadığı için başarısız oldu. Uygulamadan sonra klavyeyle son adıma geçildi, sayaç `Kuyrukta: 2` durumundan `Gönderildi: 2` durumuna geldi, aynı onayla mevcut gönderim yeniden açıldı ve düzenlenen metin için yeniden onay gerekti. Dış port açmayan ayrı Compose kurulumunda sunucu onay sonrası yeniden başlatıldı; gerçek `404` yanıtında önizleme ve düzenlenen metin korundu. `make check` geçti.
