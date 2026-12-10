# Altyapı planı

## Go derleme önbelleğini paylaş

- **Dosyalar:** `Makefile` Go lint, derleme ve Compose test komutlarına aynı isteğe bağlı Docker volume’u aktarır. `.github/workflows/check.yml` yalnız `make check` adımında volume adını verir.
- **Kırmızı:** `GO_BUILD_CACHE_VOLUME=… make -n check` çıktısında üç Go komutunun hiçbirinde aynı cache bağlantısı yok. Karşılaştırma için aynı Docker imajıyla eski `make check` süresini ölç.
- **Yeşil:** Üç komut da aynı volume’u Go imajının varsayılan derleme önbelleği dizinine bağlasın. Değişken verilmezse yerel komutlar değişmesin. Go test komutu ve CI kapsamı aynı kalsın.
- **Doğrulama:** Önbellekli ve varsayılan komutları kuru çalıştırmada ayır. Boş bir volume ile anahtarsız `make check` çalıştır; testlerin gerçekten koştuğunu ve aynı ortamda toplam süreyi karşılaştır. Uzak ölçüm, push onayından sonra ayrı doğrulanır.

**Yerel sonuç:** Kırmızı çıktıda üç Go komutunda da bağlantı yoktu. Yeşilde üçü aynı volume’u kullandı; değişken boşken komutlar değişmedi. Tek yerel karşılaştırmada `make check` 188,09 sn’den 152,15 sn’ye indi (%19,1). İki koşuda da 19 Vitest testi ve yedi Go test paketi geçti; Go test sonuçları önbellekten alınmadı. Bu ölçüm GitHub runner süresi değildir.

## Kampanya ekranlarını sadeleştir

- Kırmızı: Chromium rozet, yeni kampanya tarihleri, dahil/hariç sayaçları ve yerel zaman seçiciyi arar. Vitest tam dakika, geçmiş ve geçersiz yerel zaman sınırlarını ölçer.
- Yeşil: Workspace API ve 016 yeni kayıtlarda oluşturulma zamanını saklar. `App.vue` kartları, `languages.ts` ortak sayaçları, `ApprovalStep.vue` yerel zaman formunu ve `DeliveryStep.vue` tablo başlığını düzenler.
- Doğrulama: Vitest önce zaman yardımcılarını, Chromium önce Claude rozetini bulamadı. `make check` ve `make test-browser` geçti; Chromium dil sayaçlarının değişmesini, geçmiş zaman reddini, İstanbul yerel saatinin UTC’ye çevrilmesini ve 44 anında mock gönderimi doğruladı. Mevcut demo aynı PostgreSQL ile 015’ten 016’ya açıldı; eski kampanya sayısı korundu ve oluşturulma tarihleri boş kaldı.

**Durum:** Uygulandı ve Docker ile tarayıcıda doğrulandı. Bkz. [tamamlanan görevler](TASKS.md), [kabul ölçütleri](SPEC.md) ve [altyapı kararları](DECISIONS.md).

**Hedef:** Tek komutla açılan Vue ekranından kampanya isteği gönder ve API anahtarı olmadan doğrulanmış SMS ve e-posta taslağını gör.

**Yaklaşım:** Bir Go API servisi çalıştır. Nginx, derlenmiş Vue dosyalarını sunsun ve `/api/` isteklerini Go servisine iletsin. İlk dilim için Go standart kütüphanesi ve Vue + TypeScript + Vite öneriliyor. Onaylanan sürümler: Go 1.27, Node 24, Vue 3.5.47, Vite 8.4.1, Vue eklentisi 6.1.1, TypeScript 6.0.3 ve Nginx `stable-alpine`. Ek HTTP, yönlendirme, durum yönetimi veya UI kütüphanesi yok.

## Kontrollü API kapanması

- [x] Kırmızı PostgreSQL testinde iki kanal aktifken iptal, iki işi `processing` bıraktı. Yeşilde iki iş `sent` oldu ve sonradan açılan işler dokunulmadan kaldı.
- [x] `delivery/worker.go` dispatch iptalini çağrı ve sonuç yazımından ayırır. `cmd/api/main.go` sinyalle HTTP ve işçiyi paralel kapatır. `compose.yaml` API için 15 saniye tanır. `429` kapanma aralığı testi artık graceful iptal yanında sonuç yazımını engeller; böylece kalıcı bekleme kanıtı korunur.
- [x] Anahtarsız `make check`, `make test-browser` ve zamanlanmış yeniden başlatma provası geçti. Ayrı Compose SIGTERM provasında durdurma öncesi 27 aktif iş vardı; API 0 koduyla çıktı, 0 iş `processing`, 53 iş `sent`, 175 iş sıfır denemeyle `queued` kaldı. 8080 demosu değişmedi.

## Yapılandırılmış API logları

- [x] Kırmızı testte dört kampanya olayı ve Claude hata kaydı eksikti. Yeşil PostgreSQL testi olay alanlarını, tekrar başlatma isteğinde yinelenmeyen teslim olayını, yeniden denemede terminal olmayan iş logunun yokluğunu ve kişisel verinin gizlendiğini doğruladı. Yerel SDK HTTP testleri çağrı başına tek kayıt ve ham hata gövdesinin gizlendiğini doğruladı.
- [x] `main.go` stdout logger’ını kurar; kitle, onay, teslim ve Claude constructor’ları alır. Başarı olayları kalıcı yazımdan sonra, iş bitişi yalnız terminal durumda yazılır.
- [x] Anahtarsız `make check` (17 Vitest ve Go/PostgreSQL) ve `make test-browser` geçti. İzole `docker compose logs api` çıktısı JSON olarak ayrıştırıldı; üç oluşturma olayı ve 44 terminal iş kaydı gözlendi. Gerçek Claude çağrısı yapılmadı, çalışan demo değişmedi.

## Ana test komutunda iki süit

[Ölçüt](SPEC.md#teslim-dilimi-ana-test-komutunda-iki-süiti-çalıştır). `Makefile`, README ve komut haritasını değiştir. `make -n test` çıktısında Vitest yokluğu kırmızı kanıtıdır. `test-frontend` hedefini `test` altına al; `check` tek girişten çalışsın. `make test`, `make check` ve ayrı tarayıcı provasını doğrula. Geçici test ile Vitest hatasının `make test` çıkış koduna yansıdığını da göster.

**Sonuç:** Değişiklikten önce `make -n test` yalnız Go yolunu gösterdi. Sonrasında `make test` ve `make check` Vitest’i birer kez çalıştırdı; 6 Vitest testi ve Go/PostgreSQL süiti geçti. `make test-browser` 44 sahte teslimatla geçti. Geçici Vitest hatası `make test` için çıkış kodu `2` üretti; hata testi kaldırıldı.

## Ön yüz sınır testleri

[Ölçüt](SPEC.md#altyapı-dilimi-ön-yüz-sınır-testleri). `frontend/src/api/drafts.test.ts` gerçek `Response` ve `ReadableStream` kullanır. `frontend/src/workspace.test.ts`, Vue yaşam döngüsünü ve kontrollü HTTP yanıtlarını kullanarak ikinci isteğin yeni sürümü beklediğini ve HTTP hatasının `error` durumuna geçtiğini doğrular. Vitest `5.1.2` Node 24 ve Vite 8 ile uyumlu; DOM paketi yok. `Makefile`, testleri var olan frontend imajında `make check` kapsamında çalıştırır.

**Sonuç:** Geçici bozma denemelerinde parça birleştirme ve etkin kaydı bekleme testleri beklendiği gibi başarısız oldu. Ürün kodu geri alındı. `make check` içinde 6 Vitest testi ve Go/PostgreSQL süiti, ayrıca `make test-browser` geçti. Workflow dosyası değişmedi.

## GitHub Actions yerel doğrulaması

**Hedef:** [Onaylanan CI davranışını](SPEC.md#bonus-github-actions-ile-anahtarsız-doğrulama) mevcut Docker tabanlı kontrollerle sağla. Yeni test süiti, çalışma zamanı, dağıtım veya depo ayarı ekleme.

**Dosyalar:** Yeni `.github/workflows/check.yml`, `README.md` ve altyapı doğrulama kayıtları. `Makefile`, Dockerfile’lar, Compose ve ürün kodu değişmez.

### Ön kontrol ve olumsuz prova

- [x] Git’te mevcut workflow olmadığını doğrula. Workflow eklendiğinde [resmî checkout sürüm etiketini](https://github.com/actions/checkout/releases/tag/v7.0.1) tekrar kontrol et. `v7.0.1` için doğrulanan tam SHA `3d3c42e5aac5ba805825da76410c181273ba90b1`.
- [x] Workflow’u `actionlint` ile doğrula. Araç yerelde yoksa resmî `v1.7.12` arşivini yayımlanan SHA-256 listesiyle doğrulayıp yalnız geçici dizinde kullan; depoya bağımlılık ekleme. Geçici workflow kopyasında `jobs.check.runs-on` alanını kaldır. Beklenen sonuç: doğrulayıcı bu yapılandırmayı reddeder. Kasıtlı hatayı çalışma ağacına ekleme.

### Uygulama

- [x] `.github/workflows/check.yml` içinde `Check` adlı workflow ve tek `check` işi tanımla. `push` dal filtresi `master`; `pull_request` hedef dal filtresi `master`. `runs-on: ubuntu-24.04`, `timeout-minutes: 15` ve workflow düzeyinde `permissions: {contents: read}` kullan.
- [x] İlk adımda doğrulanan tam SHA ile `actions/checkout` çalıştır ve `persist-credentials: false` ayarla. Son adımda kök dizinde `make check` çalıştır; `ANTHROPIC_API_KEY` boş olsun, `secrets` referansı kullanma. Çıkış durumunu bastırma. Başka action, servis, önbellek veya matris ekleme.
- [x] README’nin kod kontrollerinde tetikleyicileri, işin çalıştırdığı komutu ve uzak doğrulama durumunu yaz. Gerçek bir çalışma kaydı olmadan başarı rozeti ekleme.

### Doğrulama

- [x] Gerçek workflow `actionlint` kontrolünü geçmeli. Yapılandırmada iki `master` filtresini, tek işi, okuma iznini, checkout SHA’sını ve anahtarsız komutu ayrı doğrula. Olumsuz prova ile hatanın yakalandığını kaydet.
- [x] API anahtarı ve `.env` dosyası olmayan temiz kopyada `ANTHROPIC_API_KEY= make check` çalıştır. Tüm kontroller ve PostgreSQL testleri geçmeli. Sonucu burada kaydet ve yerel adımı commit et. GitHub çalıştırmasını, uzak depo onaylandıktan sonra eklenecek ayrı kanıt olarak açık bırak. Bu dilimde uzak depo oluşturma, push, birleştirme, dağıtım veya oturum kaydı değişikliği yapma.

**Yerel sonuç:** `actionlint` v1.7.12 arşivi yayımlanan SHA-256 değeriyle doğrulandı. Geçici örnek `runs-on` yokken çıkış kodu `1` ile reddedildi. Gerçek workflow doğrulamayı geçti. İki dal filtresi, tek iş, okuma izni, sabit checkout ve anahtarsız komut ayrıca denetlendi. `.env` ve yerel `node_modules` olmayan temiz klonda `ANTHROPIC_API_KEY= make check` geçti; geçici PostgreSQL kaynakları kaldırıldı.

**GitHub sonucu:** Henüz çalıştırılmadı. Uzak depo onayından sonra ilk başarılı Actions çalıştırmasına bağlantı ekle.

## İlk dilimin değişecek dosyaları

- Kök: `compose.yaml`, `Makefile`, `README.md`, `.gitignore`, `.env.example`. Gerçek `.env` yerelde isteğe bağlıdır ve Git’e girmez. İlk dilimde ayrı `compose.test.yaml` yok; `make test` için aynı `backend/Dockerfile` içindeki test hedefi yeterli. Ayrı test topolojisi gerekirse ekle.
- Go: `backend/go.mod`, `backend/Dockerfile`, `backend/cmd/api/main.go` ve `backend/internal/draft/` altında taslak davranışı ve yanındaki `_test.go` dosyaları. `main.go` sunucuyu ve bağımlılıkları bağlar. `go.sum` yalnızca Go araçları üretirse eklenir. Model değerlendirme örnekleri gerektiğinde ilgili paketin `testdata/` dizinine koy; şimdilik ayrı `eval/` yok. Bu düzen, [resmî Go sunucu rehberindeki](https://go.dev/doc/modules/layout#server-project) `cmd/` ve `internal/` önerisini izler. [Russ Cox’un uyarısına](https://github.com/golang-standards/project-layout/issues/117) uygun olarak bunu zorunlu bir standart sayma; `pkg/` ve boş katmanlar ekleme.
- Vue: `frontend/` altında derleme dosyaları, `Dockerfile`, Nginx yapılandırması ve `src/` altında `App.vue`, `main.ts`, `api/`, `styles/tokens.css`. Taslak formu ve sonucu ilk ekranda kalır. `components/` ve `views/` gerçek ayrım oluşunca, `router/` ikinci gezinilebilir ekran gerekince eklenir.

## Kırmızı

- Go HTTP testlerinde `POST /api/drafts` için geçerli istekten SMS, e-posta konusu ve gövdesi dönmesini bekle. Boş istek model çağrısı yapmadan `400` dönmeli. Geçersiz JSON, eksik taslak alanı veya 160/80 sınırını aşan model çıktısı kullanılabilir taslak üretmemeli (`502`).
- Önce testleri yaz, Docker’daki Go test ortamında çalıştır ve taslak davranışı henüz olmadığı için başarısız olduklarını doğrula. Sağlayıcı sınırı dışındaki uygulama davranışlarını gerçek kodla test et.

## Yeşil

- İstek ve model çıktısı doğrulamasını, deterministik sahte sağlayıcıyı ve API’yi ekle. Aynı testleri yeşile getir.
- Vue ekranını bağla. Başarılı yanıtta üç alanı göster; hatada kullanılabilir taslak gösterme. Vue’yu Docker içinde derleyip Nginx üzerinden sun.

## Doğrulama

- `make test`: Gerçek API anahtarı ve yerel Go/Node gerektirmeden testler geçmeli.
- `docker compose up --build`: Temiz bir kopyada Vue ekranı açılmalı. [Örnek istek](../CASE.md) gönderildiğinde tarayıcıda üç taslak alanı görünmeli. Boş istek ve API hatasında kullanılabilir taslak gösterilmemeli.
- Kurulum ve bu dilimin sınırlamalarını `README.md` dosyasına yaz; yalnızca doğrulanan görevi kapat.

Veritabanı kararı, şema geçişleri ve tekrar çalıştırılabilir başlangıç verisi kitle diliminde ele alınır ve teslimde aynı `docker compose up` akışından çalışır. Gerçek Claude entegrasyonu ayrı çekirdek dilimdir: anahtar yoksa sahte sağlayıcı, varsa Claude. Testler her zaman sahte sağlayıcıyla çalışır. Bonuslar çekirdek akış doğrulanana kadar bekler.

## Tamamlanan dilim: Testleri yalnız Docker Compose ile çalıştır

**Hedef:** [Onaylanan ölçütleri](SPEC.md#altyapı-dilimi-testleri-yalnız-docker-compose-ile-çalıştır) mevcut test Dockerfile’ı ve geçici PostgreSQL servisiyle sağla. Yeni test betiği, CI, yerel çalışma zamanı veya bağımlılık yok.

**Dosyalar:** `compose.test.yaml`, `README.md` ve doğrulama kayıtları. `backend/Dockerfile`, `Makefile`, test komutu ve uygulama Compose dosyası değişmez.

### Kırmızı

- [x] Temiz yerel klonda `.env` olmadığını doğrula. Geçici bir Compose ek dosyasında yalnız `test.image` için benzersiz, yerelde olmayan bir etiket seç; hiçbir mevcut imajı silme. Ayrı test proje adıyla `docker compose -f compose.test.yaml -f <geçici-dosya> -p <prova-projesi> up --build --exit-code-from test` çalıştır. Beklenen hata: günlük, test imajının bulunmadığını ve mevcut tanımın onu derleyemediğini göstermeli. Aynı dosya ve proje adıyla `down --volumes` çalıştır.

### Yeşil

- [x] `compose.test.yaml` içindeki `test` servisine `build.context: ./backend` ve `build.target: test` ekle. `image`, DB sağlık bağımlılığı ve `TEST_DATABASE_URL` kalsın. Doğrudan Compose yolu imajı derler; `make test` mevcut imajı ve otomatik temizlemeyi kullanmaya devam eder.
- [x] Aynı temiz klona değişen Compose dosyasını kopyala ve aynı komutu çalıştır. Önceden var olmayan imaj derlenmeli, PostgreSQL sağlıklı olduktan sonra aynı Go test süiti çalışmalı ve komut `0` dönmeli. `down --volumes` sonrasında test projesi kapsayıcıları, ağı ve volume’ları bulunmamalı.
- [x] Yalnız geçici klona `t.Fatal("Compose exit-code probe")` çağıran bir Go testi ekle. Aynı Compose komutuyla yeniden derle ve çalıştır; Go hatası çıktıda ve Compose çıkış kodu `1` olmalı. Sonrasında yine `down --volumes` çalıştır ve test kaynaklarının kalmadığını doğrula. Kasıtlı hatayı gerçek çalışma ağacına ekleme.

### Doğrulama

- [x] Geçici klonu kasıtlı test olmadan kullanarak README’deki doğrudan komutları ek Compose dosyası olmadan çalıştır. Testi ayrı proje adıyla başlat; temizleme komutunu başarı ve hata için belgeye koy. Önce ve sonra çalışan demodaki kapsayıcı kimliklerini ve PostgreSQL volume’unu karşılaştır; demo yeniden başlamamalı, volume değişmemeli.
- [x] Anahtarsız `make test` ve `make check` çalıştır. `make test` ile doğrudan Compose test çıktılarında aynı Go paketleri olmalı. Sonuçları burada kaydet, [görevi](TASKS.md) kapat ve yalnız ilgili dosyaları commit et. Yayın, birleştirme veya oturum kaydı değişikliği yapma.

**Sonuç:** Temiz klonda bulunmayan test imajı kırmızıda derlenemedi. Compose’a derleme hedefi eklenince aynı komut imajı üretti ve süit `0` döndürdü. Yalnız geçici klondaki kasıtlı Go hatasında Compose `1` döndürdü. README’nin ek dosyasız komutu ve `make test` aynı dokuz Go paketini çalıştırdı; `make check` geçti. Beklenen veritabanı hata testlerinin logları doğrudan komutta test çıktısına karışmaz; gerekirse `logs db` ile okunur. Prova kaynakları kaldırıldı ve çalışan demonun kapsayıcı kimlikleri, başlangıç zamanları ve PostgreSQL volume’u değişmedi.

## Kampanya durumları ve örnek brief’ler

- `workspace/handler_test.go` altı durum için PostgreSQL kayıtları kurar ve listenin her kampanya için doğru durumu döndürmesini bekler. `audience/examples_test.go` her örneğin anahtarsız modda kendi kuralını açtığını ve demo verisinde en az bir kişi eşleştirdiğini; `draft/handler_test.go` geri kazanım, teşekkür ve çok dilli örneklerin konuya uygun sahte taslak aldığını doğrular.
- Chromium, örnek kartıyla brief’in dolduğunu, girilen kampanya adının korunduğunu, 550 teslimatlı akışta yedi sayaç kartının sabit kaldığını ve tamamlanan kampanyanın **Tamamlandı** göründüğünü doğrular.

**Sonuç:** Üç yeni sunucu testi önce beklenen nedenle başarısız oldu: durum alanı boştu, katalog ve sahte taslak şablonları yoktu. Uygulamadan sonra `make check` (21 Vitest testi dahil) ve `make test-browser` geçti.

## İçerik ilerlemesi ve kampanya özeti

- İçerik adımı ilerleme çubuğu, hazır taslak sayısı ve yazılan alanı gösterir; her dil/varyant kartı **Sırada**, **Yazılıyor**, **Düzeltiliyor** veya **Hazır** durumundadır. Gönderilen kampanyada gönderim ekranının altında brief, kitle, gönderim ayarları ve onaylanan metinler salt okunur bir özet olarak görünür. Her adım **Adım X / 5** etiketi taşır.
- **+ Ad** ve **+ Soyad**, metin alanının kaydırma konumunu korur.

**Sonuç:** Uzun bir e-posta gövdesinde **+ Ad** önce kaydırmayı 0’dan 620 px’e (en alta) taşıdı; düzeltmeden sonra 0’da kaldı ve imleç eklenen yer tutucunun sonuna geldi. Chromium provası kaydırma konumunu, ilerleme çubuğunu, adım etiketlerini ve kampanya özetini doğrular. `make check` ve `make test-browser` geçti.

## Eşzamanlı taslaklar ve örnek kataloğu

- `concurrency.test.ts`, `runLimited` için üç sınırını, sırayı ve ilk hatadan sonra yeni iş başlamadığını doğrular. Chromium, dört taslaklı kampanyada üç kartın **Yazılıyor**, birinin **Sırada** olduğunu ve dördünün hazır olduğunu doğrular.
- `audience/examples_test.go` her örneğin en az iki koşul içerdiğini ve en az iki örneğin dört veya daha fazla koşul kullandığını bekler. Segment kartları listenin kendi genişliğine göre 3, 2 veya 1 sütun olur; böylece kitle adımı ve daha dar kampanya özeti aynı düzeni kullanır. **VE** etiketi satır içinde iki kartın arasındaki boşlukta, yeni satıra geçen kartın ve mobilde alt alta kartların ise tam ortasında durur. Chromium 1200, 820 ve 390 px genişlikte her etiketin beklenen yerde, kartlardan en az 8 px uzakta ve üstte çizildiğini denetler. Etiketin boyutu sabittir ve oluğu ona göre hesaplanır; 320–1440 px arasında sekiz genişlikte etiketle kartlar arasındaki boşluk dört yönde de 12 px ölçüldü.
- Taslak ve onaylanan metin kartları her kanal için ayrı bir blok gösterir: **SMS** ve **E-posta** (altında **Konu** ve **Gövde**). Kanal başlıkları `--accent-strong` (#c8261f) rengindedir; parlak marka turuncusu (#f4482b) kart zemininde 3,41:1 kontrast verir ve küçük metin için WCAG AA sınırı olan 4,5:1’in altında kalır, koyu ton 5,28:1 verir. Chromium bu yapıyı ve rengi iki kanallı akışta, yalnız SMS akışında e-posta bloğunun olmadığını denetler.
- Önizleme ve Onay ekranında e-posta düzenleyicisi zaten **Türkçe · E-posta** başlığı taşır; alan etiketleri bu yüzden **Konu** ve **Gövde** olur. Metin alanları ve **+ Ad/+ Soyad** düğmeleri ekran okuyucu için tam adlarını korur (“E-posta konusu”, “E-posta konusu alanına ad ekle”). Hata ve uzunluk mesajları bağlamdan bağımsız okunduğu için “e-posta konusu” ifadesini korur.
- **VE** etiketi açık gri (`--paper` zemin, `--ink-soft` yazı, 6,31:1) ve ince bir kenarlık taşır; zemin beyaz panele yakın olduğu için şeklini kenarlık belli eder. Etiket 36×24 px; yazının iki yanında yaklaşık 10 px boşluk kalır.
- Önizleme ve Onay ekranında yalnız bir dil üretildiyse **Önizleme dili** seçicisi görünür kalır ama devre dışıdır (salt okunur). Chromium tek dilli akışta seçicinin devre dışı ve `tr` değerinde, iki dilli akışta etkin olduğunu denetler. Başlık niteliğindeki metinler (başlıklar, tablo başlıkları, alan grupları) Title Case yazılır. Kampanya özetindeki **Gönderilen kampanya** üst etiketi kaldırıldı. Kampanya kartlarındaki **Devam Et** ve **Gönderimi İzle** ikincil (kenarlıklı) stildedir; birincil düğme yalnız **+ Yeni Kampanya**’dır. Chromium bu stilleri ve erişilebilir adları denetler; anahtarsız `make check` (23 Vitest testi, yedi Go paketi) ve `make test-browser` geçti.

**Negatif kontrol (2026-12-11):** `runLimited` geçici olarak tek işçiye indirildiğinde iki `concurrency.test.ts` testi de kırmızı oldu (`[0]` başladı, `[0, 1, 2]` bekleniyordu). Sınır yok sayılıp her iş aynı anda başlatıldığında da kırmızı oldu (`[0, 1, 2, 3, 4]` başladı). İki değişiklik geri alındı, dosya özgün hâliyle aynı ve testler yeşil.

**İki sekme ölçümü (2026-12-11, anahtarsız, yalıtılmış Compose):** Aynı tarayıcıda iki sekme, sekizer taslaklı kampanyayı aynı anda üretti; toplam 16 istek. Her sekmede en çok 3 kart **Yazılıyor** durumundaydı. Ağ düzeyinde sekme başına 4 istek yalnız 3–8 ms görüldü: taslak `done` olayıyla tamamlanınca sıradaki istek başlar, önceki yanıtın bağlantısı bu sürede kapanır; Claude çağrısı o anda bitmiştir. İki sekme birlikte yaklaşık 2,5 saniye 6 eşzamanlı istek, 11 ms 7 istek açtı. Sınır sekme başınadır; sunucu toplam eşzamanlı taslak sayısını sınırlamaz.

**Sonuç:** Katalog testi eski örneklerde iki tek koşullu örnek ve sıfır karmaşık örnekle kırmızıydı; erken erişim örneği önce genel koleksiyon metnini aldı. Uygulamadan sonra anahtarsız `make check` (23 Vitest testi, yedi Go paketi) ve `make test-browser` geçti.

**Canlı Claude (2026-12-11, `claude-haiku-5-5`, `low`):** Beş örneğin hepsinde Claude anahtarsız kataloğun kuralını ve sayısını verdi: sepet hatırlatması 23, geri kazanım 16/6/16 (5 koşul), erken erişim 54, çok dilli 81/69/81 (4 koşul), lansman 325. Çok dilli örnekte Türkçe, Fransızca, Almanca ve A/B ile 8 taslak 13 saniyede bitti; aynı anda en çok 3 taslak yazıldı, 5’i sırada bekledi. Geri kazanımın 3 taslağı birlikte 5 saniyede bitti. Gönderimler 126 ve 22 sahte mesajla hatasız tamamlandı. API logunda 16 başarılı ilk deneme Claude çağrısı (5 kitle, 11 taslak) var; uyarı, hata veya anahtar yok.

## Insider One görsel dili

- `frontend/src/styles/tokens.css` paleti, boşluk ölçeğini, yazı tiplerini, kartları, düğmeleri, adım göstergesini ve gönderim sayaçlarını tanımlar. `SampleText.vue`, önizlemede örnek adı değişken etiketi olarak gösterir. Kitle adımı segment, kanal, dil ve varyant bölümlerine ayrılır. `describeSegment` her koşul için başlık, değer ve açıklama döndürür. Onay ekranında dil yönlendirmesi her zaman görünen bir tablodur. Erişilebilir adlar ve test edilen metinler değişmez.

**Sonuç:** Chromium’da kampanya listesi, kitle, onay, gönderim ve 390 px mobil görünüm ekran görüntüsüyle incelendi. `make check` ve `make test-browser` geçti; kullanıcı akışı ve 550 sahte teslimat değişmeden tamamlandı.
