# Gönderim uygulama planı

> Uygulama sırasında `executing-plans` ve `test-driven-development` becerilerini kullan. Kırmızı → yeşil → düzenleme sırasını koru.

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
