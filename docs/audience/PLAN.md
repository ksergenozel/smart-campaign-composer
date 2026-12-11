# Kitle uygulama planı

## Erken erişim örneğinde canlı Claude belirsizliği

**Belirti:** README çekiminde Claude **Sadık müşteriye erken erişim** brief’ini bazen `clarify` ile reddetti; bir çekimde iki deneme üst üste reddedildi. Anahtarsız modda sorun yoktu, çünkü kural katalogdan gelir.

**Ölçüm:** Üretimdeki kitle yönergesi ve şeması geçici bir test dosyasıyla doğrudan çağrıldı (`claude-haiku-5-5`, `low`). Bu dosya depoya eklenmedi.

| Brief | Deneme | `segment` | `clarify` |
| --- | --- | --- | --- |
| Eski erken erişim brief’i | 10 | 7 | 3 |
| Sepet hatırlatması | 10 | 10 | 0 |
| “sadık” kelimesi çıkarılmış | 20 | 20 | 0 |
| “sadakatleri için teşekkür et” | 20 | 20 | 0 |

**Kök neden:** Brief kitleyi “sadık müşterilerimize” diye tanımlıyordu. Yönerge, desteklenmeyen veya belirsiz her kitle koşulunda `clarify` ister. Model “sadık”ı ayrıca tanımlanmamış bir kitle koşulu olarak okuyabiliyor. Gerçek koşullar zaten açık: üç şehir, son 30 günde alışveriş ve son 30 günde sepet.

**Düzeltme:** Örnek brief “müşterilere sadakatleri için teşekkür et” oldu. Sadakat artık mesajın tonunda, kitle tanımında değil. Yönerge değişmedi; belirsiz bir kitle hâlâ `clarify` almalıdır. Anahtarsız demo metni ve draft konu testi aynı brief’i kullanır.

**Doğrulama:** Yeni brief beş denemede katalogdaki üç koşulu birebir verdi. Katalogdaki altı brief’in her biri on kez çalıştırıldı: 60 deneme, 60 `segment`, sıfır `clarify`. `ANTHROPIC_API_KEY= make check` geçti (23 Vitest testi, yedi Go paketi). Sonraki `make journey` çekiminde zamanlanan erken erişim kampanyası ilk denemede kitle buldu ve 15 Claude çağrısının hepsi başarılı oldu.

## Seçilmeyen dil gruplarında varsayılan

- `tests/browser/smoke.cjs` ilk kitle ekranında, bir dil kaldırıldığında ve sayfa yenilendiğinde **Gönderme** seçili olmasını bekler. Eski arayüzde ilk kontrol başarısız olmalı. Yedek dil seçimi ve doğrudan gönderim prova kapsamındadır.
- `frontend/src/CampaignEditor.vue` yeni önizlemede `skip` kaydeder; `LanguageSelection.vue` kalan grup boşaldığında görünmeyen yedek dil ayarını temizler ve sonraki kalan grubu `skip` ile başlatır.
- `make test-browser` ve `make check` ile doğrula.

**Sonuç:** İlk Chromium koşusunda Gönderme işaretli değildi. Değişiklikten sonra varsayılan işaretli göründü; dil grubu çıkarıldığında devam etti. Yedek dil tercihi ve Gönderme’ye dönüş birer sayfa yenilemesinden sonra korundu. `make test-browser` ve `make check` geçti.

## Geniş demo kitlesi

- `catalog_test.go` 5.000 kullanıcı ve 4.994 benzersiz sahte telefon bekler; eski kullanıcı ve olayların ikinci seed’de değişmediğini denetler. `preview_db_test.go` Samsun brief’i için 350/250/300 ve önceki referansta aynı sayıları bekler. Bu yeni sayılar eski seed ve katalogda başarısız olmalı.
- `seed.go` mevcut kimlik ve hedefleri koruyarak 2.000 sentetik kullanıcı ekler. Yeni Samsun kohortu tek Türkçe dil ve farklı izin birleşimleri kullanır. `catalog.go` yeni örneği ayrı eşler; kayıtlı model eval’leri aynı girdilerde kalır.
- Chromium gerçek Vue, Go ve PostgreSQL üzerinden 550 kuyruk işinin tamamlandığını ve kanal bazında deneme/kabul farkını doğrular. `make check` ve `make test-browser` geçmeli.

**Sonuç:** İlk PostgreSQL koşusu 3.000 kullanıcı ve Samsun brief’i için Kocaeli demosu döndürdü. İkinci koşu 5.000 kullanıcıyı, 4.994 benzersiz sentetik telefonu, eski katalog örneklerini ve Samsun 350/250/300 sayılarını doğruladı. Chromium provası 550 sahte işin tamamlandığını ve kanal başına deneme sayısının kabul sayısına eşit olduğunu gösterdi.

> Uygulama sırasında `executing-plans` ve `test-driven-development` becerilerini kullan. Kırmızı → yeşil → düzenleme sırasını koru.

## Segment değerlerinin SQL parametreleri

[Ölçütler](SPEC.md#segment-değerlerini-sql-parametresi-olarak-koru). Kapsam: `backend/internal/audience/store_test.go`, `backend/internal/claude/audience_test.go` ve kanıt haritasının kitle satırı. Ürün sorgusuna kalıcı değişiklik gerekmezse yalnız test ve belge değişir.

- PostgreSQL’de üç şehir dizesini ayrı ayrı doğrula. Her biri sıfır eşleşme vermeli; deneme satırı ve `users` tablosu korunmalı.
- `MatchingUsers` için gerçek sorguyu ileten bir `Queryer` ile SQL metnini ve `args` listesini kaydet. Şehir ve olay metinde bulunmamalı; gün sayısından türeyen zaman sınırları argüman olmalı. Günün metindeki kontrolü `$n` yer tutucularını dışarıda bırakmalı.
- Yerel HTTP sağlayıcısı ve gerçek pgx bağlantısıyla normal Claude önizlemesini çalıştır. Sürücü izinde şehir parametresi ve sıfır eşleşme görülmeli.
- İlk çalıştırma geçebilir. Yalnız negatif kontrolde SQL’e zararsız sentetik şehir değeri içeren bir yorum ekle; metin testi beklenen nedenle başarısız olmalı. Yorumu geri alıp hedefli testleri ve `make check` komutunu yeniden çalıştır.

**Sonuç:** `TestMatchingUsersTreatsSQLLikeCitiesAsValues` üç şehir dizesinde sıfır eşleşme ve değişmeyen `users` kontrol satırını doğruladı. `TestMatchingUsersBindsCityAndWindow`, şehir ve olayın SQL metnine girmediğini, dört günlük pencerenin iki zaman sınırı olarak bağlandığını doğruladı. Claude testi, pgx izindeki sürücüye ait dönüş biçimi seçeneğini SQL argümanından ayırdı; önizleme `200` ve sıfır eşleşme verdi, şehir yalnız SQL argümanıydı.

**Olumsuz prova:** `store.go` sorgusuna yalnız `/* marker-city-for-binding-test */` eklendi. PostgreSQL sonucu değişmedi; `TestMatchingUsersBindsCityAndWindow`, `segment value leaked into SQL text` hatasıyla başarısız oldu. Yorum kaldırıldı ve dosyanın `HEAD` ile aynı olduğu doğrulandı.

**Komutlar:** Yalıtılmış `compose.test.yaml` PostgreSQL projesinde `go test -count=1 -v ./internal/audience ./internal/claude -run '^(TestMatchingUsersTreatsSQLLikeCitiesAsValues|TestMatchingUsersBindsCityAndWindow|TestClaudeAudienceBindsReturnedCity)$'` üç testi geçirdi. Olumsuz provada aynı Compose projesi düzeniyle yalnız `./internal/audience` ve ilk iki test çalıştırıldı. Geri alma sonrası hedefli komut ve `ANTHROPIC_API_KEY= GO_BUILD_CACHE_VOLUME="$cache" make check` geçti. Gerçek Claude çağrısı yapılmadı. [Kanıt tablosu, 01](../README.md#gereksinimden-kanıta).

## Dil dağılımını ve gönderim kararını birleştir

- Kırmızı: gerçek PostgreSQL önizlemesi izinsiz kişiyi dil dağılımında ve tekil kişi sayısında göstermeli. Chromium, seçim tablosunu ve değişen üretim özetini doğrulamalı.
- Yeşil: `preview.go` ortak gruplamada tekil kişi sayısını çıkarır; onay mevcut uygun grupları yönlendirir. `LanguageSelection.vue` tek tablo, kalan gruplar için görünür seçimler ve canlı özet sunar.
- Doğrulama: PostgreSQL testi önce uygun kanalı olmayan dil grubunun kaybolduğunu, Chromium önce dil özetinin bulunmadığını gösterdi. `make check` ve `make test-browser` geçti. Tarayıcı seçilmeyenlere gönderme ve yedek dil seçimlerini, bilinmeyenlerin sayaçlara eklenip çıkarılmasını ve 44 mock gönderimi doğruladı.

## Kanal kitlesi büyürse yeniden önizle

- Kırmızı: gerçek önizleme ve PostgreSQL ile önce SMS, sonra e-posta artışını onay ve başlatmada üret. Her artışta 409, küçülmede başarılı gönderim ve kayıtlı gönderime dönüş bekle.
- Yeşil: 015 ile iki sayıyı sakla; onay ve gönderim zaten eşleştirdiği aynı alıcı listesini karşılaştırır. İlk başlatma işlemi hatada geri alınır. Eski sayısız önizleme yeniden alınır. Vue sabit Türkçe hata gösterir.
- Doğrulama: `TestAudienceGrowthStopsApprovalAndEnqueue` eski davranışta büyüyen kitleye 201 döndüğünü gösterdi. Sonrasında `make check` ve `make test-browser` geçti. Yalıtılmış 2.000 iş provası tek başına 96,44 SMS/sn ve 97,36 e-posta/sn ölçtü; eşzamanlı test yüküyle ilk ölçüm hedefin altındaydı.

## Kitle önizlemesini iptal et

[Kabul ölçütleri](SPEC.md#teslim-dilimi-kitle-önizlemesini-iptal-et). Dosyalar: `frontend/src/CampaignEditor.vue`, `tests/browser/smoke.cjs`, `backend/internal/claude/client_disconnect_test.go`.

- [x] Gerçek HTTP kopuşunu ve boş önizleme tablosunu PostgreSQL ile doğrula. Test sağlayıcısı istek gövdesini tüketir; tüketmeden soket kapanışını gözlemleyemeyen eski test hatalı kırmızı verdi. Düzeltilen test ve mevcut Claude iptal testleri üç tekrar geçti; API değişikliği gerekmedi.
- [x] Kırmızı: Chromium bekleyen önizlemede `Geçen süre: 1 sn` metnini bulamadı.
- [x] Yeşil: Chromium, bekletilen yanıtla klavye iptalini, brief ve odak korumasını, 45 saniye sınırını ve ardından gerçek API ile yeniden denemeyi doğruladı.
- [x] Anahtarsız `make check` ve `make test-browser` geçti; tarayıcı provası 44 sahte gönderimle tamamlandı. Tarayıcıdaki bekletme ile API–sağlayıcı kopuşu ayrı testlerdir.

## İstanbul örneğinin ilk önizlemesi

[Kabul ölçütleri](SPEC.md#teslim-dilimi-istanbul-örneği-ilk-önizlemede-aynı-sayıyı-göstersin). Etkilenen dosyalar: `backend/internal/audience/{seed,preview_test,preview_db_test}.go`, README ve ilgili alan belgeleri. Yeni bağımlılık, migration veya kural değişikliği yok.

- [x] **Kırmızı:** `TestDemoPreviewUsesCaseCatalogSegment` ikinci anı seed’den 23 saat sonraya alıp `23/9/16` bekledi. Test `22/8/15` ile başarısız oldu; `seed-434` sepet olayı seed anında tam 30 gün önceydi.
- [x] **Sınır testi:** `TestCaseRuleThirtyDayBoundary`, case kuralında tam başlangıçtaki sepetin sayıldığını ve aynı anda yapılmış satın almanın kişiyi dışladığını, bir mikro saniye sonra ise ikisinin de pencereden çıktığını doğrular. Pencere başlangıcı geçici olarak `>` yapılınca test başarısız oldu; kod geri alındı.
- [x] **Yeşil:** Taze seed’de 30 gün önceye düşecek sepet olayları 29 gün önceye taşındı. Toplam olay sayısı ve katalog alıcı listeleri değişmedi.
- [x] **Doğrulama:** Anahtarsız `make check` geçti. Taze, izole Compose projesinde API ve Chromium ilk İstanbul önizlemesinde `23/9/16` gösterdi. Eski sürümle oluşturulan volume yeni sürümle açıldığında `seed-cart-434` tarihi değişmedi.

## Anahtarsız demoda katalog örnekleri

[Kabul ölçütleri](SPEC.md#teslim-dilimi-anahtarsız-demoda-katalog-örneklerini-eşleştir). Etkilenen dosyalar: `backend/internal/audience/{preview,preview_db_test}.go`, README ve ilgili alan belgeleri. Yeni bağımlılık veya şema değişikliği yok.

- [x] **Kırmızı:** Case brief’i sabit seed anında `23/9/16` yerine Kocaeli’den `144` döndürdü. Serbest, belirsiz ve desteklenmeyen brief’ler Kocaeli yolunu kullanıyor.
- [x] **Yeşil:** Anahtarsız aday kuralı mevcut katalogdan al. Yalnız `ErrClarify` için Kocaeli’ye dön. Her iki segment normal doğrulama ve saklama yolundan geçer; demo etiketi korunur.
- [x] **Doğrulama:** Anahtarsız `make check` ve değişmeyen `make test-browser` geçti. İzole Chromium’da İstanbul ve iki olay koşulu doğru, sayı o zaman `22/8/15` idi ([sonraki düzeltme](#istanbul-örneğinin-ilk-önizlemesi)). `seed-434` olayı seed anında tam 30 günlük sınırda; ilk önizlemede artık dışarıda. PostgreSQL testi her iki referans anını, README de iki sayının neden farklı olduğunu gösteriyor. Seed ve pencere kuralı değişmedi.

## Tamamlanan dilim: İstanbul örneğini zenginleştir

**Hedef:** [Kabul ölçütleri](SPEC.md#teslim-dilimi-istanbul-örneğini-zenginleştir) uyarınca Claude örneğine anlamlı taze veri sun; mevcut segmentleri yeniden hedefleme.

- [x] **Kırmızı:** `catalog_test.go` ve `testdata/briefs.json` içinde case ve satın alma örneklerinin alıcı listelerini güncelle. `claude/audience_test.go` tam kuralın PostgreSQL’den `23/9/16` döndürmesini beklesin. Tekrar seed testinde önceden var olan şehir kaydı korunsun. Eski veriyle katalog ve Claude testlerinin beklenen kitle farkından kırıldığını gör.
- [x] **Yeşil:** `seed.go` yeni kayıtta `seed-401`–`seed-460` arasında İstanbul ve Türkçe kullanır. Bir migration ile mevcut şehirleri değiştirme. `delivery/handler_test.go` referans zamanı ve izin testini geniş demo yerine iki açık test alıcısına bağla. README’de taze seed beklentisini tarihsel Claude gözleminden ayır.
- [x] **Doğrulama:** Kırmızı katalog testi eski iki alıcıyı, Claude bağdaştırıcı testi eski `2/1/1` sayılarını verdi. Anahtarsız `make check` yeşilde geçti: yeni `23/9/16`, tam kural, zaman penceresi, mevcut şehirlerin korunması, Kocaeli demo ve teslimat testleri doğrulandı. Canlı Claude çağrısı yapılmadı.

## Tamamlanan dilim: Sahte SMS hedeflerini benzersiz yap

**Hedef:** [Teslim ölçütleri](SPEC.md#teslim-dilimi-sahte-sms-hedeflerini-benzersiz-yap) karşılanırken alıcı kimliği ve teslim geçmişi sabit kalır.

**Neden:** PostgreSQL’de telefonlu 2.994 kayıt 100 farklı telefon kullanıyor. Kocaeli’de `seed-221` ve `seed-321` aynı telefonu paylaşır ve ikisi de SMS’e izin verir. Neden `i % 100` ile dönen seed formülüdür. [Gönderim tekilleştirmesi](../delivery/DECISIONS.md) alıcı kimliğiyle çalıştığından telefon verisini düzeltmek, farklı kişileri telefona göre birleştirmekten daha dar bir çözümdür.

**Dosyalar:** `backend/internal/audience/seed.go`, mevcut seed testi `backend/internal/audience/catalog_test.go`, `backend/internal/storage/postgres.go` ve yeni `012` migration. Yeni bağımlılık veya sağlayıcı yok.

- [x] **Kırmızı:** Mevcut PostgreSQL seed testine iki kurulumda 2.994 telefon, 2.994 farklı değer ve yalnız demoya ait telefon biçimi beklentilerini ekle. Eski formülle benzersizlik beklentisinin `100` ile kaldığını göster. Yükseltme örneğinde 011 şemasına eski formülle sahte numara, ayrıca boş numara ve kullanıcı tarafından değiştirilmiş numara yerleştir. 012 sonrasında yalnız eski seed numarası değişmeli.
- [x] **Yeşil:** Düzenli `seed-1`–`seed-2992` kayıtlarında tam kimliğe bağlı sentetik hedef üret; İstanbul sınır fixtures’ının iki numaralı kaydına ayrı değer ayır. Çalışan mock katmanı telefon biçimi doğrulamaz; gerçek ağ numarası olamayacak bir açık demo biçimi seç. 012 yalnız kimliği ve eski telefon formülü eşleşen seed satırlarını günceller. Yeniden seed yapmak mevcut kaydı değiştirmez.
- [x] **Doğrulama:** Kırmızı testte 2.994 telefon için 100 farklı değer vardı ve yükseltme hiçbir eski hedefi düzeltmedi. Anahtarsız `make check` sonrasında taze seed 2.994 benzersiz `demo-sms:` hedefi ve Kocaeli 144 eşleşme üretti. 011→012 testi iki geçişte de eski hedefleri düzeltirken özelleştirilmiş ve boş hedefleri, izinleri, eski olayı, önizlemeyi, onayı, işi ve kabul kaydını korudu. Çalışan demo değiştirilmedi.

## Tamamlanan dilim: Brief kataloğu, kural sözleşmesi ve seed

**Hedef:** Aynı doğrulanmış segmenti ve referans anını PostgreSQL önizlemesinden onaya ve gönderime taşı.

**Mimari:** Sunucu bir önizleme kaydı oluşturur; istemci onay sırasında yalnızca önizleme kimliğini ve düzenlenen taslağı yollar. Onay bu değişmez kayda bağlanır. Kitle sayımı ve iş seçimi aynı SQL filtresini kullanır.

**Teknoloji ve sınırlar:** Mevcut Go, Vue, PostgreSQL ve `pgx` ile devam et. Yeni bağımlılık veya servis yok. `make test` gerçek PostgreSQL üzerinde ve anahtarsız çalışır. [Onaylı gereksinimler](SPEC.md#kitle-dilimi-brief-kataloğu-kural-sözleşmesi-ve-seed) · [Kitle kararları](DECISIONS.md).

### 1. Seed ve doğrulanmış kuralı gerçek PostgreSQL’de çalıştır

**Dosyalar:** `backend/internal/storage/postgres.go`, `backend/internal/storage/migrations/003_audience.sql`, `backend/internal/audience/{seed,rules,store,catalog,catalog_test}.go`, `backend/internal/audience/testdata/briefs.json`.

- [x] **Kırmızı:** `TestSeedIsRepeatable` boş PostgreSQL şemasını iki kez hazırlar; 3.000 kullanıcı, aynı olay sayısı ve kimlikler, sahte iletişim bilgileri, farklı izin birleşimleri ve mevcut eski gönderimin korunduğunu doğrular. `TestBriefCatalogAgainstPostgres` sekiz veya daha çok örnekte reddedilen girdileri ve beklenen kullanıcı kimliklerini/sayılarını doğrular. Başlangıçtaki olay dahil, referans anındaki ve sonraki olaylar hariç; iki sepet olayı tek kişi sayılır. Başka şehir, hiç olay olmaması ve yalnızca pencere dışı satın alma da sınanır. `TestRulesRejectUnsupportedConditions` geçersiz operatörü, boş segmenti, bozuk JSON’u, geçersiz gün değerini ve gruplar arası **VEYA**’yı reddeder. İlk `make test` yeni şema veya kural olmadığı için başarısız olmalı.
- [x] **Yeşil:** Sürümlü migration `users`, `events` ve `audience_previews` tablolarını ekler; önceki migration’ları aynı sırayla koru. `Seed(ctx context.Context, db *sql.DB, at time.Time) error` veriyi sabit kimliklerle tek işlemde ekler; var olan kayıtları ve olay zamanlarını güncellemez. İlk kurulum olayları kurulum anına göre üretir; testler sabit saati verir. Uygulama ilk isteği kabul etmeden migration ve seed tamamlanır. Üretilen kullanıcı kimlikleri eski `demo-*` kimliklerine çakışmaz. JSON segment sözleşmesi `{ "conditions": [...] }`; şehir koşulu `{ "field": "city", "op": "eq|in", "values": [...] }`, olay koşulu `{ "event": "cart_add|purchase", "op": "exists|not_exists", "window": { "type": "last_days", "days": 30 } }`. `ParseSegment([]byte) (Segment, error)` sıkı doğrulama yapar; `eq` tek değer, `in` en az bir değer ister. Katalogda `id`, `brief`, `expected_outcome` ve eşleşen örneklerde `expected_segment`/beklenen kullanıcılar yer alır. Geçersiz adayları katalog üzerinden SQL’e geçirme.
- [x] **Yeşil:** `MatchingUsers(ctx context.Context, q Queryer, segment Segment, at time.Time) ([]Recipient, error)` ortak eşleşme sınırıdır; `Queryer`, `QueryContext` ile `*sql.DB` ve `*sql.Tx` kabul eder. `Recipient` yalnızca kimlik ve kanala uygunluk değerlerini döndürür. Satırları koşul başına çoğaltmak yerine olaylar için `EXISTS`/`NOT EXISTS` kullan. Yalnızca doğrulanan alan ve operatörleri sunucu tanımlı SQL parçalarına çevir, tüm değerleri parametrele. Zaman hesabı `[at - gün, at)` ve UTC; zamanı sorgu ve kayıt öncesinde PostgreSQL’in mikro saniye hassasiyetine indir. Katalog testlerinin beklenen sonuçları sorgudan türetilmez.
- [x] **Doğrula:** `make test` ile seed, katalog ve mevcut gönderim testleri yeşil. Commit: `Seed audience data and validate segment rules`.

### 2. Önizleme, onay ve gönderimi aynı segmente bağla

**Dosyalar:** `backend/internal/audience/{preview,demo,store,preview_test}.go`, `backend/internal/approval/{handler,store,handler_test}.go`, `backend/internal/delivery/{handler,store,handler_test,reliability_test}.go`, `backend/cmd/api/main.go`, `frontend/src/{App.vue,api/audience.ts,api/approvals.ts,api/delivery.ts,components/ApprovalStep.vue}`, `README.md`.

- [x] **Kırmızı:** `TestPreviewStoresServerReference`, sahte modelin yalnızca aday koşulları verdiğini ve API’nin `{ preview_id, segment, match_count }` döndürdüğünü doğrula. Tanınmayan veya belirsiz brief `422`, geçersiz sağlayıcı cevabı `502`; iki durumda da segment yok. `TestApprovalUsesStoredPreview`, geçerli `preview_id` ile `201`, bilinmeyen kimlikle `404`, doğrulanmış kuralı veya zamanı istemciden değiştirme denemesiyle `400` bekler. `TestDeliveryUsesApprovedReferenceAndConsent` önizlemeden sonra saati ilerletir ve kuyruk işlerini beklenen alıcılarla karşılaştırır: izin kapalıysa veya iletişim bilgisi yoksa o kanal için iş yok. `TestLegacyApprovalRequiresNewPreview` eski başlatılmamış onay için `409` ve sıfır yeni iş, eski başlamış onay için eski kimlik ve mevcut sayaçları bekler. Önce `make test` ile eksik davranışları gör.
- [x] **Yeşil:** `audience_previews(id, segment, reference_at)` değişmez kayıt olur; `PreviewStore.Get(ctx context.Context, id string) (Preview, error)` saklanan segmenti ve zamanı döndürür. Demo bağdaştırıcısı örnek brief’leri katalogdan tanır; bilinmeyen brief için örnek kural döndürmez. Gerçek model eklenmez. `POST /api/approvals` yeni istek biçiminde yalnızca `{ preview_id, draft }` kabul eder. Migration eski `city`/`lookback_days` değerlerini ve onay kimliklerini korur. Yeni kayıt için bu alanların boş kalmasına izin ver; `preview_id` yabancı anahtarı yeni onayı kaynağına bağlar. Eski veriyi yeni segmentmiş gibi doldurma. Eski istek biçimini tekrar kabul etme.
- [x] **Yeşil:** `POST /api/deliveries`, mevcut gönderimi her zaman yeniden açabilir; eski ve gönderimsiz onaya `409` döndürür. Yeni gönderimde önizlemenin `segment` ve `reference_at` değerleriyle `MatchingUsers` çağrılır; o anda izinli ve iletişim bilgisi olan kanalların işleri aynı veritabanı işlemiyle yazılır. Gönderim yolu artık Go içindeki beş örnek kaydı kullanmaz. Mevcut iş durumları, tekrar deneme ve sağlayıcı kayıtları korunur. Vue’da iki adımda aynı okunabilir kural özetini göster; yeni önizleme eski onayı geçersiz kılar. `422` ve eski onay `409` yanıtlarında açık yönlendirme göster, metni kaybetme.
- [x] **Doğrula:** `make check` ve `docker compose up --build` geçer. Ayrı Compose projesindeki Chromium’da klavyeyle örnek, bilinmeyen brief, sıfır eşleşme ve yeni onayla gönderim akışını doğrula. Eski veritabanı şemasını yükseltip gönderim geçmişini ve `409` yolunu kontrol et. Sonuçları kaydet, README’yi güncelle ve [görevi](TASKS.md) yalnız geçen kontrollerle kapat. Commit: `Bind approvals and delivery to seeded previews`.

**Sonuç:** İlk TDD çalıştırmalarında seed, kural ve önizleme API’si yoktu; yeni onay biçimi `400` dönüyordu. Gerçek PostgreSQL testlerinde katalog, eşleşme sınırları, geçerli kanal bilgileri ve eski onay koruması geçti. Sınır olaylarının tam zamanları ayrı testte sabitlendi; demo örneğinin ilk açılış süresine bağlı kalmaması için seed olayları pencerenin içine yerleştirildi. `make check` geçti. Ayrı Compose projesinde önce eski şema ve iki onay kuruldu. Yükseltme sonrası Chromium’da klavyeyle bilinmeyen brief, sıfır eşleşme, aynı kitle özeti ve iki sahte teslimat görüldü. Başlatılmamış eski onay `409` döndü, başlanmış gönderim eski kimliğiyle açıldı. API yeniden başlatıldıktan sonra kullanıcı sayısı 3.000 kaldı.

### İnceleme odağı

- Olay sınırı, birden çok olay ve aynı şehirde olay eksikliği yanlış kişi sayısı üretmemeli.
- Bilinmeyen brief, eksik kural veya desteklenmeyen **VEYA** kitleyi genişletmemeli.
- Yeni saat veya değiştirilmiş istemci girdisi önizleme kaydını değiştirmemeli.
- İzin veya iletişim bilgisi yoksa kuyrukta o kanalın işi oluşmamalı.
- Eski onayda yeni iş açılmamalı; eski başlamış gönderim yeniden açılabilmeli.

## Önceki dilim: İlk kitle önizlemesi

**Hedef:** Kampanya isteğinden doğrulanmış kitle önizlemesine klavyeyle geç, geri dön ve hata halinde yeniden dene.

**Yaklaşım:** Go, mevcut sahte model sınırında segment üretir ve yalnızca desteklenen kuralı doğrulayıp sahte kullanıcı verisi üzerinde uygular. Vue, ilk iki adımı mevcut sayfada gösterir. Yeni servis veya paket eklenmez.

**Görev ve kapsam:** [Görevler](TASKS.md) · [Onaylanan gereksinimler](SPEC.md)

## Değişecek dosyalar

- `backend/internal/audience/`: Segment doğrulaması, test verisi, eşleşme sayımı, HTTP işleyicisi ve yanlarındaki Go testleri. `backend/cmd/api/main.go`, yeni uç noktayı mevcut taslak API’siyle birlikte sunar.
- `frontend/src/App.vue` ve `frontend/src/api/audience.ts`: Kampanya isteği ve kitle adımları, istek durumu ve klavye odağı. Gerekirse görünür odak için `frontend/src/styles/tokens.css`.
- `README.md`: Demo adımları ve bu dilimde kalan sınırlar.

## Kırmızı

- [x] `POST /api/audience/preview` sözleşmesini Go HTTP testlerinde tanımla. İstek `{ "brief": "…" }`; başarı yanıtı `segment` ve `match_count` içerir. Segment `city` ve `lookback_days` alanlarıyla, o şehirde belirtilen süre içinde sepetine ürün eklemiş ama aynı süre içinde satın almamış kişileri tarif eder. Test saati sabitken biri tam zaman sınırında olan iki uygun kayıt için `2`; başka şehir, süre dışında kalan sepet ve süre içinde satın alma eşleşmez. Uygun kayıt yoksa `200` ve `0` bekle.
- [x] Boş istek için `400`; sahte sağlayıcıdan bozuk JSON, desteklenmeyen alan veya geçersiz süre geldiğinde `502` bekle. Hata yanıtı eşleşme sayısı içermemeli. `make test` çalıştır ve testlerin yeni davranış henüz olmadığı için başarısız olduğunu doğrula.
- [x] Mevcut demo üzerinde tarayıcı kontrolünü kırmızı çalıştır: klavyeyle **Kitleyi bul** düğmesine ulaş ve kitle adımına geç. Düğme ve adım henüz olmadığı için senaryo başarısız olmalı.

## Yeşil

- [x] Desteklenen ilk kuralı doğrula ve bellekteki deterministik sahte kullanıcı verisi üzerinde say. Ölçülen zaman aralığı başlangıç ve bitişi kapsar; gelecekteki kayıtlar sayılmaz. Sağlayıcı çıktısından sorgu veya ifade çalıştırma. Bu ilk dilimde örnek isteğe sabit segment dönen sahte model yeterli; farklı segmentleri gerçek modelden çıkarma ve kalıcı başlangıç verisi sonraki çekirdek işlerdir.
- [x] Vue’da kitle adımına geçince başlığa, **Geri** ile dönünce metin alanına odaklan. Girdi korunur; değişiklik önceki sonucu geçersiz kılar. İstek başarısızsa aynı adımda hata göster ve yeniden denemeye izin ver. Taslak API’si yerinde kalır, içerik adımı bu dilimde bağlanmaz.

## Doğrulama

- [x] `make test` ile Docker’da tüm Go testlerini çalıştır. Doğrulama ve sayım mantığı gerçek kodla, model çıktısı sağlayıcı sınırında test edilir.
- [x] `docker compose up --build` ile yalnızca bu projeyi çalıştır. Tarayıcıda fare kullanmadan örnek isteği gönder; segmenti, sayıyı ve başlık odağını gör. Geri dön, metni düzenle ve yeniden gönder. Boş istekte ve gerçek API hatasında aynı adımda kalındığını, metnin korunduğunu ve tekrar denemenin çalıştığını kontrol et. `Tab`, `Shift+Tab`, görünür odak ve metin alanında `Enter` ile yeni satırı da doğrula.
- [x] README’yi güncelle. Sonuçları kaydetmeden görevi kapatma. Yalnızca bu dilime ait dosyaları commit et.

**Sonuç:** Docker’da `make test` geçti. Compose, API ve Vue derlemesini tamamladı. Docker Chromium ile klavye odağı, satır sonu, sonuç sayısı, geri dönüş, gerçek HTTP `400` sonrası girdiyi koruma ve yeniden deneme doğrulandı.

## Tamamlanan dilim: Kanal bazında uygun alıcı sayıları

**Hedef:** [Kabul ölçütlerine](SPEC.md#kitle-dilimi-kanal-bazında-uygun-alıcı-sayıları) göre Go API’nin hesapladığı üç sayıyı Kitle ve Önizleme ve onay adımlarında göster. Mevcut Go, PostgreSQL, Vue ve Compose ile devam et; yeni bağımlılık, migration veya Claude çağrısı yok.

- [x] **Kırmızı:** `backend/internal/audience/preview_db_test.go` içinde `TestPreviewCountsChannelEligibility` yaz. Gerçek PostgreSQL’de aynı şehirde beş kişi oluştur: ikisine birden uygun, yalnız SMS’e uygun, yalnız e-postaya uygun, iletişim bilgileri olup izinsiz ve izinli olup iletişim bilgileri eksik. Başka şehirdeki uygun kişiyi dışla; eşleşen bir kişiye iki olay ekle. `200` yanıtında `match_count: 5`, `sms_eligible_count: 2`, `email_eligible_count: 2` ve kişi kaydı bulunmadığını doğrula. Boş sonuçta üç sayının da mevcut ve `0` olmasını bekle. `make test` yeni alanlar yokken başarısız olmalı.
- [x] **Yeşil:** `backend/internal/audience/preview.go`, mevcut `MatchingUsers` sonucundaki `SMS` ve `Email` değerlerini sayıp `sms_eligible_count` ve `email_eligible_count` olarak döndürür. Yeni sorgu, alıcı verisi, saklanan sayaç veya istemciden sayaç alanı ekleme. İzin ve iletişim bilgisi kuralı `store.go` içinde tek yerde kalır. `make test` geçmeli; mevcut onay ve gönderim testleri güncel kanal izni kontrolünü korumalı.
- [x] **Kırmızı → yeşil:** Docker Chromium’da anahtarsız örnek brief ile klavyeden ulaş ve SMS/e-posta satırlarının yokluğuyla testi kırmızı gör. `frontend/src/api/audience.ts` alanları tanımlar. `frontend/src/components/AudienceSummary.vue`, `AudiencePreview` alıp mevcut segmenti ve üç sayıyı ortak etiketlerle gösterir; `App.vue` ve `ApprovalStep.vue` bunu kullanır. Önizleme anına ait sayılar gönderim garantisi gibi gösterilmez. Klavye odağını değiştirme.
- [x] **Doğrula:** `ANTHROPIC_API_KEY= make check` ve izole Compose/Chromium çalıştır. Örnek brief Kitle ve Önizleme ve onay adımlarında toplam `2`, SMS `1`, e-posta `1` gösterir. Geri dönünce desteklenmeyen brief eski sayıları göstermez ve girdi kaybolmaz. Sıfır eşleşmeli katalog örneğinde üç `0` görünür, içerik adımı açılır. README’yi ve [görevi](TASKS.md) sonuçlarla güncelle, sonra commit et.

### İnceleme odağı

- İzin olmadan iletişim bilgisi, iletişim bilgisi olmadan izin, birden çok olay, iki kanala da uygunluk ve sıfır sonuç Go testinde ayrı ayrı sayılır. Ekranlar aynı önizlemeyi kullanır; hatalı yeni istek eski sonucu göstermez.

**Sonuç:** PostgreSQL testi iki kanal alanı yokken kırmızıydı. Aynı eşleşme sonucundan sayım eklendikten sonra `make test` geçti; test `5/2/2`, `0/0/0` ve alıcı verisi içermeyen yanıtı doğruladı. İzole anahtarsız Compose kurulumunda Docker Chromium önce kanal satırını bulamadı. Ortak özet eklendikten sonra iki adımda `2/1/1`, başlık odağı, hatalı brief sonrası girdinin korunması ve yeni `0/0/0` sonucundan içeriğe geçiş doğrulandı. Son `make check` geçti.
