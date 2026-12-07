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

**Sonuç:** Akış metodu yokken yeni testler derlenmedi. Metot eklendikten sonra HTTP testleri gerçek SDK ile geçti: sağlayıcı metni bekletirken ilk `delta` okundu, bitişten önce üç alan da aktı, kesinti ve geçersiz çıktı `done` üretmedi. Tarayıcı iptali test sağlayıcısına ulaştı. `make check` ve ayrı, anahtarsız Compose projesinde Docker Chromium testi geçti: klavyeyle kitle → akan taslak → geri/iptal → tekrar → onay → iki sahte gönderim. Daha sonra ayrı onayla tek katalog brief’i için bir kitle ve bir taslak canlı Claude isteği yapıldı. İzole Compose kurulumunda iki HTTP `200` alındı; kitle beklenen üç koşulu ve iki eşleşmeyi verdi. NDJSON akışı 13 `delta` sonrası `done` ile bitti. Anahtarın yalnız API konteynerinde bulunduğu, değeri okunmadan kontrol edildi. [Temizlenmiş kanıt](../../README.md#claude-ile-çalıştırma) README’de.

### İnceleme odağı

- Eksik son olay, `429` ve token sınırı başarılı yanıt sayılmaz. Ayırıcılar veya kaçışlar iki parçaya bölünse bile alan yanlış okunmaz. Boş açıklama sonucu ile geçersiz koşullu çıktı ayrılır; iki durumda da alıcı kapsamı genişletilmez. Yanıt ve hata sınırları için bağdaştırıcı testlerini, arayüz davranışı için anahtarsız tarayıcı akışını kullan.
