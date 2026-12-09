# Takip gereksinimleri

## Çekirdek gereksinimler

- Pazarlamacı gönderim ilerlemesini canlı görür.
- Ölçüm ve sağlık kontrolü uç noktaları uygulamanın gerçek durumunu yansıtır.

## Etkin dilim: İşçi heartbeat’i

- Tek API sürecinde işçinin iki kanal döngüsü de izlenir. İşçi başlangıçta ve kanal döngüleri ilerledikçe heartbeat’i yeniler. Boş kuyruk ve planlı bekleme tek başına alarm üretmez. Kanallardan biri 10 saniyeden uzun süre ilerlemezse diğer kanal bunu gizleyemez.
- `GET /api/health` önce PostgreSQL’i sınar. Depolama hatasında mevcut `503 unavailable`, aksi halde eski heartbeat için `503 worker_stalled`, taze heartbeat için `200 ok` döner. `GET /api/deliveries/{id}` yanıtı `worker_stalled` bool alanını her zaman taşır.
- Gönderim ekranı bekleyen iş varken `Gönderim durdu. Sunucu loglarını kontrol et.` uyarısını canlı bölgede gösterir. Sorgulama devam eder ve heartbeat düzelince uyarı temizlenir. Bu sinyal sağlayıcı kabulü veya kuyruk gecikmesi garantisi değildir. Çoklu süreç sahipliği ayrı dilimdir.

## Takip dilimi: Sağlık, ölçüm ve yeniden deneme

**Durum:** Kabul edildi.

**Hedef:** Pazarlamacı gönderim ile durum okuma hatasını ayırt edebilsin. Geliştirici, uygulamanın ve PostgreSQL bağlantısının çalıştığını ve kuyruğun gerçek durumunu tek komutla görebilsin.

### Kabul ölçütleri

- `GET /api/health` Go servisinden PostgreSQL’e süre sınırlı bir kontrol yapar. Veritabanı erişilebilirken `200`, erişilemiyorsa `503` döndürür. Bağlantı geri gelince servis yeniden başlatılmadan `200` döner. Yanıt Claude’un veya sahte sağlayıcının sağlıklı olduğunu iddia etmez; ikisine de çağrı yapmaz.
- `GET /api/metrics` PostgreSQL’deki işlerden, SMS ve e-posta ayrı olacak şekilde kuyrukta, işlemde, yeniden deneme bekleyen, gönderildi, başarısız, belirsiz ve atlandı sayılarını üretir. Yeniden deneme bekleyenler kuyruktan ayrı sayılır. Ayrıca kanal başına ayrılmış sağlayıcı denemelerinin toplamını gösterir. Ayrılmış deneme, sağlayıcı tarafından kabul edilen teslimat anlamına gelmez. Boş veritabanındaki gönderim sayaçları sıfırdır; sonuçlar uygulama yeniden başladığında korunur.
- Canlı gönderim adımı mevcut gönderim kimliğine bağlı kalır. Kuyrukta bekleyen, işlenen ve yeniden denenecek işleri ayırt eder. [Otomatik yeniden deneme](../delivery/SPEC.md#güvenilirlik-dilimi-hız-sınırı-ve-güvenli-yeniden-deneme) bekleyen bir iş, deneme sonucu kesinleşene kadar başarısız sayılmaz. Gönderilen, atlanan ve başarısız işler birbirine karışmaz. Eski belirsiz işler başarılı sayılmaz. Bekleyen işler bitince durum sorgulaması durur.
- `docker compose up` ile sağlık ve ölçüm uç noktalarına mevcut Nginx adresinden erişilir. README’de örnek komut ve alanların anlamı bulunur. `make test` API anahtarı gerektirmeden gerçek PostgreSQL ve sahte sağlayıcıyla sağlık, sayaçlar ve geçici/kalıcı ret davranışını doğrular.

### Hata davranışı

- PostgreSQL erişimi yoksa ölçüm uç noktası `503` döndürür; hatayı sıfır sayaç gibi göstermez. Sağlık ve ölçüm yanıtları anahtar, bağlantı bilgisi, ham hata, alıcı kimliği veya mesaj içeriği içermez.
- Durum sorgusu başarısız olursa son bilinen sayaçları koru ve güncellenemediğini belirt. Klavyeyle **Durumu tekrar al** aynı gönderim kimliğini sorgular. Bu düğme başka bir gönderim açmaz veya bir işi yeniden kuyruğa almaz. Bağlantı düzeldiğinde canlı takip kaldığı yerden devam eder.

### Kapsam dışı

Ayrı izleme altyapısı, uyarı sistemi, daha fazla işçi, manuel mesaj yeniden gönderimi, kanal bazında kitle önizleme sayaçları ve canlı Claude kontrolü.

**Bonus:** Yok.
