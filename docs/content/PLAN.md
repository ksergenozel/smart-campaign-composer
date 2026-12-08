# İçerik uygulama planı

**Hedef:** Kitleden içeriğe klavyeyle geç ve API anahtarı olmadan akan, sonunda doğrulanan bir taslak gör.

[Görevler](TASKS.md) · [Onaylanan gereksinimler](SPEC.md) · [Akış biçimi](DECISIONS.md)

## Tamamlanan adım: Claude kitle koşullarını anahtarsız doğrula

**Hedef:** [Onaylanan üç katalog örneğini](SPEC.md#claude-dilimi-kitle-koşullarının-korunduğunu-doğrula) gerçek Go bağdaştırıcısı ve PostgreSQL üzerinden doğrula. Bu adımda gerçek Claude çağrısı yok. Ürün kodu, prompt, kural sözlüğü, seed ve model ayarları değişmez.

**Dosyalar:** `backend/internal/claude/audience_test.go`, `README.md`, `docs/content/PLAN.md` ve `docs/content/TASKS.md`. Mevcut `TestClaudeAudiencePreview` tablosunu genişlet; ayrı test sistemi kurma.

### Kontrol ve olumsuz prova

- [x] `backend/internal/audience/testdata/briefs.json` içinden `case`, `ambiguous` ve `or-groups` örneklerini kimlikle seç. Sabit UTC zamanda seed çalıştır. Mevcut `httptest` sunucusu her istek için brief’in katalogdaki metin olduğunu kontrol etsin ve yalnız model yanıtını değiştirsin. Geçersiz operatör için mevcut `502` kapsamı korunsun.
- [x] `case` için üç beklenen koşulu sırası değiştirilmiş sağlayıcı yanıtıyla gönder. `200`, dolu `preview_id` ve `2/1/1` sayılarını doğrula. API’den ve aynı kimlikle PostgreSQL’den okunan koşullar, katalogdaki koşulların sırasız karşılaştırmasıyla eşleşmeli. Test, eksik, fazla, yinelenmiş veya değiştirilmiş koşulda başarısız olmalı. Saklanan referans zamanı sabit test saatiyle aynı olmalı. `ambiguous` ve `or-groups` için sağlayıcı `clarify` dönsün; API `422` ve genel açıklama yanıtı vermeli, kitle alanı dönmemeli ve yeni kayıt oluşmamalı.
- [x] Bu dilim uygulama hatası düzeltmez; önce yeni testlerin mevcut doğru davranışta çalıştığını gör. Ardından yalnız geçici test kopyasında `case` sağlayıcı yanıtından satın alma koşulunu çıkar, katalog beklentisini değiştirme. Yeni test koşul karşılaştırmasında kırmızı olmalı. Koşulu geri koy ve aynı testi yeniden çalıştır. Bu prova, modelin hatasını sunucunun doğal dilden kendiliğinden saptadığı anlamına gelmez.

### Doğrulama

- [x] Anahtarsız `make check` çalıştır. Üç örneğin gözlenen durumunu, koşul ve kanal sayısı kontrollerini, olumsuz provanın sonucunu bu plana kaydet. README’den kayda bağlantı ver. Belgelerde mevcut tek canlı denemenin kanıtını koru; yeni üç örneğin canlı durumunu **çalıştırılmadı** olarak ayrı göster.
- [x] Yalnız anahtarsız adımı doğrulanmış olarak işaretle ve commit et. Genel kanıt görevi canlı kararına kadar açık kalır. En fazla üç canlı kitle isteği için ayrı onay al; bu plan API anahtarı kullanımı, dışa aktarma düzenlemesi, birleştirme veya yayın yetkisi vermez.

**Anahtarsız sonuç:** Gerçek Go bağdaştırıcısı, önizleme API’si ve PostgreSQL ile `case` isteği `200` döndürdü. Ters sırada gelen üç koşul hem yanıtta hem kayıtlı önizlemede korundu; referans zamanı sabit test saati, sayaçlar `2/1/1` oldu. `ambiguous` ve `or-groups`, yalnız genel açıklama içeren `422` döndürdü ve yeni kayıt bırakmadı. Geçersiz operatör `502` döndürdü ve yeni kayıt bırakmadı. Yalnız geçici klonda satın alma koşulu sağlayıcı yanıtından çıkarılınca test eksik koşul nedeniyle başarısız oldu; koşul geri gelince geçti. Anahtarsız `make check` de geçti.

## Canlı Claude kitle doğrulaması

Ayrı onayla `a845556` sürümünde, taze 3.000 sahte kullanıcılı izole Compose projesinde `claude-haiku-5-5` (`low`) çalıştırıldı. [Katalogdaki](../../backend/internal/audience/testdata/briefs.json) üç sentetik brief, Nginx üzerinden `POST /api/audience/preview` uç noktasına birer kez gönderildi. Otomatik yeniden deneme yapılmadı.

| Örnek | Beklenen | Gözlenen | API süresi | Yeni önizleme |
| --- | --- | --- | --- | --- |
| `case` | `200`, üç koşul, toplam/SMS/e-posta `2/1/1` | `200`; İstanbul, son 30 günde sepete ekleme var ve satın alma yok. Koşulların sırası karşılaştırmayı etkilemedi; eksik, fazla veya değişmiş koşul görülmedi. Sayılar `2/1/1`; saklanan kural yanıtla aynı. | 1,72 sn | 1 |
| `ambiguous` | `422`, yalnız açıklama isteği | `422`, yalnız açıklama isteği; segment ve sayaç yok. | 1,32 sn | 0 |
| `or-groups` | `422`, yalnız açıklama isteği | `422`, yalnız açıklama isteği; kısmi segment ve sayaç yok. | 1,11 sn | 0 |

Beklenen üç sonuç da gözlendi. Son durumda PostgreSQL’de bir önizleme; sıfır onay, gönderim, iş ve sağlayıcı kabulü vardı. Taslak isteği yapılmadı. Prova kapsayıcıları, ağı ve volume’u kaldırıldı. Bu süreler birer istek üzerinden Nginx ve Go dahil ölçüldü; genel model doğruluğunu veya gecikmesini temsil etmez. [İlk canlı kitle ve taslak denemesi](../../README.md#gerçek-claude-ile-dene) ayrı kanıttır.

## İlk dilimin değişecek dosyaları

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

## Tamamlanan dilim: Claude bağdaştırıcısı

**Hedef:** Aynı kitle ve taslak akışını anahtar varsa Claude, yoksa mevcut sahte üreticilerle çalıştır.

**Gereksinim:** [Claude dilimi](SPEC.md#claude-dilimi-kitle-kuralı-ve-akan-taslak). **Teknoloji:** [Resmî Go SDK](../DECISIONS.md#claudeu-kitle-ve-taslak-üretimine-bağla). Sürüm: [`github.com/anthropics/anthropic-sdk-go/v2` v2.19.0](https://github.com/anthropics/anthropic-sdk-go/releases/tag/v2.19.0); başlangıç modeli: `claude-haiku-5-5`, `low`.

### 1. Kitle: Yapılandırılmış çıktı ve mod seçimi

- [x] **Kırmızı:** `backend/internal/claude/audience_test.go` dosyasında `TestGenerateSegment` yaz. `httptest.Server` bir `/v1/messages` isteğinde test anahtarını, model/effort ayarını, JSON şemasını ve yalnız brief ile sistem yönergesinin içerik olarak gittiğini doğrulasın. Geçerli aday `audience.ParseSegment` ile kabul edilsin; `clarify` sonucu `audience.ErrClarify` olsun. `429`, reddedilmiş/kesilmiş çıktı, tanımsız alan, çelişkili açıklama+koşul ve boyut sınırı genel hata versin; tek çağrı yapılsın. `make test` bağdaştırıcı yokken kırmızı olmalı.
- [x] **Yeşil:** SDK sürümünü `backend/go.mod` ve `go.sum` içinde sabitle. `backend/internal/claude/client.go` içinde ortak SDK istemcisini oluştur; `audience.go` içinde `(*Client).GenerateSegment(context.Context, string) ([]byte, error)` metodunda `Messages.New` ile `output_config.format` JSON şemasını iste. Açık API anahtarı ve sabit Anthropic adresi kullan; test sunucusu adresini yalnız test kurulumundan ver. HTTP yönlendirmesini ve `option.WithMaxRetries(0)` ile SDK tekrarını kapat. İstek başına 45 saniye, en fazla 4.096 çıktı token’ı ve HTTP yanıt gövdesi için 1 MiB sınırını uygula. Mevcut 16 KiB brief istek gövdesi sınırı korunur.
- [x] **Yeşil:** Yalnız `end_turn` ile biten tek JSON metnini kabul et. Kitle yanıtı `{ "outcome": "segment" | "clarify", "conditions": [...] }` biçimindedir. `clarify` için koşullar boş, `segment` için dolu olmalı. Mevcut kitle handler’ı `ParseSegment` ve parametreli sorguyu çalıştırır; hata durumunda önizleme kaydetmez. Metodu `main.go` içindeki kitle rotasına anahtar varsa bağla; anahtar yoksa mevcut katalog üreticisini koru.
- [x] **Doğrula:** `make test` ile önce bağdaştırıcı testlerini, sonra mevcut PostgreSQL önizleme testlerini geçir. Bağdaştırıcı sınırından geçen `clarify` yanıtının `422`, bozuk adayın `502` döndüğünü ve ikisinin de önizleme kaydetmediğini gerçek PostgreSQL testinde kontrol et.

**Sonuç:** Boş bağdaştırıcıyla testler beklenen HTTP çağrısının yapılmadığını gösterdi. SDK bağlandıktan sonra `make test` geçti. PostgreSQL’de geçerli kural bir kayıt ve beklenen sayıyı üretti; `422` ve `502` yolları kayıt üretmedi. SDK `v2.19.0`, API anahtarını `Authorization: Bearer` ile gönderir; yerel HTTP test sunucusu bu başlığı doğruladı.

### 2. Taslak: Claude akışından mevcut NDJSON’a

- [x] **Kırmızı:** `backend/internal/claude/draft_test.go` dosyasında gerçek HTTP yanıt akışıyla `TestGenerateDraftStream` yaz. Sağlayıcı test sunucusu kalan metni bekletirken ilk alandan bir `delta` oku; bitişten önce üç alanın parçalarının da iletildiğini doğrula. Parçaları farklı ağ ve JSON sınırlarına böl; Türkçe karakter, kaçış dizisi ve alan sırası değişimini dene. Geçersiz JSON, eksik veya tekrarlı alan, `refusal`, `max_tokens`, SSE hata olayı, `message_stop` gelmeden kapanma, zaman aşımı ve iptal için `done` olmadığını doğrula. Sınırı aşan SMS veya konu mevcut handler’da reddedilsin. İptalde test sağlayıcısı istek bağlamının kapandığını görsün. Zaman aşımı testi kısa süreli bir test HTTP istemcisi kullansın. `make test` akış bağdaştırıcısı yokken kırmızı olmalı.
- [x] **Yeşil:** `backend/internal/claude/draft.go` içinde `(*Client).GenerateDraft(context.Context, string, func(field, text string) error) error` ekle. Claude’dan `sms`, `email_subject`, `email_body` alanlarının her biri kısa dize parçalarından oluşan zorunlu birer dizi olan JSON nesnesi iste. Parçaların birleştirildiğinde boşluk ve satır sonları dahil gerçek metni oluşturmasını sistem yönergesinde belirt. `Messages.NewStreaming` ile [SDK’nın ayrıştırdığı](https://platform.claude.com/docs/en/build-with-claude/streaming) `text_delta` parçalarını `io.Reader` üzerinden `json.Decoder.Token` ile oku; her tamamlanan dizeyi doğru alana hemen ilet. Alan sırasını varsayma ve ham JSON’u tarayıcıya gönderme. Nihai JSON tam olarak bir nesne ve üç beklenen alan içermeli. Bilinmeyen veya tekrarlı alanı, yanlış türü ve nesne sonrasındaki veriyi reddet. SDK akışında hata olmaması yeterli değildir; `message_stop` görülmeli ve bitiş nedeni `end_turn` olmalı. Uygulamanın NDJSON ve nihai `Draft` biçimi değişmez. `backend/internal/draft/handler.go` üzerinden mevcut `delta`/`done`/`error` ve 160/80 karakter doğrulamasını koru. İstemci iptali ve 45 saniyelik sağlayıcı süresi farklı sonuçlardır: iptal bağlantıyı kapatır, süre aşımı genel hata döndürür.
- [x] **Bağla:** `main.go`, `compose.yaml` ve `.env.example` üzerinden anahtar boşsa iki sahte üreticiyi, doluysa iki Claude metodunu bağla. Anahtarı yalnız `api` servisine geçir. `frontend/src/App.vue` içindeki sabit “Sahte dil modeli” ve katalog sınırı metnini iki modda da doğru kalan metinle değiştir. Brief’e kişisel veri yazılmaması için kısa uyarı, README’ye anahtar kurulumu ve mod davranışını ekle. Tarayıcıya anahtar veya ham sağlayıcı hatası gelmesin.
- [x] **Doğrula:** `make check` ve izole `docker compose up --build` ile anahtarsız katalog → kitle → taslak → onay yolları geçsin. Chromium’da klavye ile taslak parçalarını, geri/iptal ve tekrar denemeyi kontrol et. Anahtarlı yolun ilk parça, son doğrulama ve hata senaryoları Go testinde gerçek HTTP üzerinden, yalnız sağlayıcı sınırında test yanıtlarıyla çalışır. Ayrı onaydan sonra, Git’in dışladığı `.env` ile bir sahte brief için en fazla bir kitle ve bir taslak Claude çağrısı yap. Anahtarı, ham sağlayıcı hatasını ve kişisel verileri kayda alma. Canlı kontrol yapıldıysa temizlenmiş kanıtını, yapılmadıysa durumu README’ye yaz. Sonuçları bu dosyaya kaydet, görevi kapat ve doğrulanan değişiklikleri commit et.

**Sonuç:** Akış metodu yokken yeni testler derlenmedi. Metot eklendikten sonra HTTP testleri gerçek SDK ile geçti: sağlayıcı metni bekletirken ilk `delta` okundu, bitişten önce üç alan da aktı, kesinti ve geçersiz çıktı `done` üretmedi. Tarayıcı iptali test sağlayıcısına ulaştı. `make check` ve ayrı, anahtarsız Compose projesinde Docker Chromium testi geçti: klavyeyle kitle → akan taslak → geri/iptal → tekrar → onay → iki sahte gönderim. Daha sonra ayrı onayla tek katalog brief’i için bir kitle ve bir taslak canlı Claude isteği yapıldı. İzole Compose kurulumunda iki HTTP `200` alındı; kitle beklenen üç koşulu ve iki eşleşmeyi verdi. NDJSON akışı 13 `delta` sonrası `done` ile bitti. Anahtarın yalnız API konteynerinde bulunduğu, değeri okunmadan kontrol edildi. [Temizlenmiş kanıt](../../README.md#gerçek-claude-ile-dene) README’de.

### İnceleme odağı

- Eksik son olay, `429` ve token sınırı başarılı yanıt sayılmaz. Ayırıcılar veya kaçışlar iki parçaya bölünse bile alan yanlış okunmaz. Boş açıklama sonucu ile geçersiz koşullu çıktı ayrılır; iki durumda da alıcı kapsamı genişletilmez. Yanıt ve hata sınırları için bağdaştırıcı testlerini, arayüz davranışı için anahtarsız tarayıcı akışını kullan.

## Tamamlanan dilim: Ad ve soyadla kişiselleştirme

**Hedef:** [Onaylanan sözleşmeyi](SPEC.md#kişiselleştirme-dilimi-ad-ve-soyadla-son-metni-doğrula) mevcut onay ve gönderim yollarında uygula. Go, aynı şablon ve uzunluk kurallarını iki yolda da kullanır. PostgreSQL son metni sabitler. Vue yalnız sayıları ve güvenli hata bilgisini gösterir. Yeni bağımlılık yok.

### 1. Şablon, seed ve onay

- [x] **Kırmızı:** `backend/internal/draft/template_test.go` ve `handler_test.go` ile şablon doğrulamasını sınırla: iki tam yer tutucu, tekrarlı kullanım ve düz metin geçer; bilinmeyen/değişik yazım, açık veya fazla çift ayraç ve iç içe ifade reddedilir. Onaylanabilir taslak `done` öncesi doğrulanır. Yerine konan ad tekrar ayrıştırılmaz. SMS ve konu için tam 160/80 ve bir karakter üstünü Türkçe karakterlerle ölç. Eksik alan yalnız kendi yer tutucusu kullanıldığında hatadır. `make test` yeni davranış yokken başarısız olmalı.
- [x] **Kırmızı:** `backend/internal/approval/handler_test.go` ile gerçek PostgreSQL üzerinden şunları doğrula: farklı kişilerdeki ayrı maksimumlar yanlış taşma üretmez; her kanal yalnız uygun alıcıları ölçer; aynı alanın iki kez kullanılması gerçek maksimumu değiştirir. Şablon uzunluğu sınırı aşsa bile yer tutucular yerleştirildikten sonra 160/80’e sığıyorsa onay kabul edilir. Eksik kullanılan alan veya sınır aşımı `422` döndürür ve onay yazmaz. Düz metin sınırı ve mevcut `400`/`404` davranışları korunur. Sıfır uygun alıcılı kanal için maksimum `null` olur.
- [x] **Yeşil:** `backend/internal/draft/template.go` içinde `Draft.ValidTemplate() bool`, `Draft.RenderSMS(first, last string) (string, error)` ve `Draft.RenderEmail(first, last string) (subject, body string, err error)` ekle. Şablon kontrolü, yer tutucu sözdizimini ve kanala ait sabit metnin 160/80’i tek başına aşmamasını doğrular. Alıcıya özel ölçüm, değiştirilmiş metindeki Unicode karakterleri sayar. `draft/handler.go`, `done` öncesi şablonu doğrular. `claude/draft.go` sistem yönergesinde iki yer tutucuya izin verir; Claude’a gerçek ad/soyad gönderilmez.
- [x] **Yeşil:** `backend/internal/storage/migrations/004_personalization.sql` ve `postgres.go` ile `users.last_name` ekle. `backend/internal/audience/seed.go` yeni seed alıcılarına sabit sahte soyadlar verir; migration mevcut sahte seed alıcılarını bir defa doldurur, diğer kullanıcılara soyad uydurmaz. `audience/store.go` mevcut kitle sorgusundan ad ve soyadı `Recipient` içinde alır; önizleme API’sine bu alanları eklemez.
- [x] **Yeşil:** `backend/internal/approval/handler.go`, `store.go`, `frontend/src/api/approvals.ts`, `App.vue` ve `components/ApprovalStep.vue` içinde onay isteğine alıcı bazlı doğrulamayı bağla. `201` yanıtı onay kimliğine ek olarak `max_sms_chars` ve `max_email_subject_chars` döndürür. `422` yanıtı `missing_name` veya `length_limit` kodu ve hesaplanabilen maksimumları taşır. Kodlar ve sayılar, ham hata metni yerine arayüzün Türkçe mesaj seçmesini sağlar. Ad/soyad ve üretilen metin yanıt veya loga eklenmez. Onay başarısızsa düzenleme korunur; düzenleme yapılınca eski onay ve sayaçlar temizlenir. `make test` ile kırmızı testleri yeşile getir.

### 2. Gönderim ve sabit metin

- [x] **Kırmızı:** `backend/internal/delivery/handler_test.go` ve `reliability_test.go` ile onaydan sonra değişen ad/soyad ve kanal uygunluğunu test et. Bir uygun işin taşması veya gerekli alanın eksik olması tüm işlem için `422` üretir; gönderim, iş ve kabul kaydı yoktur. Geçerli işin metni, alıcı adı tekrar değiştikten ve işçi yeniden başladıktan sonra aynı kalır. Farklı şablonların aynı somut çıktısı, daha önce kabul edilmiş düz metin dahil, aynı alıcı ve kanalda atlanır. Konusu veya gövdesi farklı e-posta atlanmaz; reddedilmiş önceki iş kabul sayılmaz.
- [x] **Yeşil:** Aynı `004` migration’ı `delivery_jobs` üzerinde nihai konu ve gövdeyi saklar. Mevcut işleri bugünkü onay metninden doldurur; eski içerik, durum ve kabul kayıtları değişmez. Eski bir gönderimi tekrar açmak yeni kontrol veya iş oluşturmaz. Başlatılmamış eski bir onayda yer tutucu varsa yeniden onay gerekir. Önceki ve yeni onayları ayırmak için `approvals` üzerinde şablon doğrulama işareti kullan; yalnız bu dilimin doğruladığı yeni onaylarda işareti yaz.
- [x] **Yeşil:** `backend/internal/delivery/store.go` ve `handler.go` mevcut tek işlem içinde uygun alıcıların son metnini doğrular ve saklar. İşçi `nextJob` ile sabit metni okur; `acceptedStatus` alıcı, kanal ve somut içeriği karşılaştırır. `frontend/src/api/delivery.ts` kişiselleştirme `422` hatasını mevcut önizleme adımında gösterir; eski önizleme `409` davranışını korur.
- [x] **Doğrula:** `make check` ve anahtarı açıkça boş verilen ayrı Compose projesinde Docker Chromium çalıştır. Klavyeyle iki değişkeni ekle, geçersiz şablonu düzelt, maksimumları gör, metni değiştirince onayın silindiğini kontrol et ve yeni onayla sahte gönderimi izle. PostgreSQL yükseltme testinde eski kabul kaydı, iş metni ve sayaçları koru. Sonucu README ve bu plana kaydet; kontroller geçince görevi kapat ve değişiklikleri commit et.

### İnceleme odağı

- Kullanılmayan eksik soyad, izinsiz kanal ve sıfır uygun alıcı engel değildir. Alıcı adı şablon değil veridir. Eski onayın literal yer tutucusu sessizce yorumlanmaz. Farklı şablonların eşit metni ve yeniden denemede sabit metin PostgreSQL testlerinde doğrulanır.

**Sonuç:** Kırmızı aşamada soyad alanı ve şablon işlevleri yoktu. Gönderim testleri, eski kodun geçersiz metni kuyruğa aldığını ve eşit son metni tekrarladığını gösterdi. `make check` geçti. Anahtarsız Compose ve Docker Chromium ile klavyeden bozuk yer tutucu reddi, iki değişken, maksimum sayaçları, düzenlemeyle onayın silinmesi ve iki sahte gönderim doğrulandı. İlk tarayıcı kontrolünde Prettier örnek yer tutuculara boşluk ekledi; Vue metni tam yazımıyla göstermeye başladıktan sonra aynı kontrol geçti. PostgreSQL v3 verisi yükseltildi; eski gönderim, sabit metin ve kabul kaydı korundu, seed dışı kayda soyad eklenmedi. Bu dilimde canlı Claude çağrısı yapılmadı.
