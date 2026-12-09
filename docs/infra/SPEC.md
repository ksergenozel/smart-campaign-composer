# Altyapı gereksinimleri

## Çekirdek gereksinimler

- Compose; Vue uygulamasını, sunucuyu, birkaç bin sahte kullanıcıdan oluşan başlangıç verisini ve sahte gönderim sağlayıcısını ek kurulum gerektirmeden başlatır.
- Testler, makinede Go veya Node kurulu olmadan ve gerçek API anahtarı gerektirmeden Docker içinde çalışır. Gerçek Claude bağdaştırıcısı `ANTHROPIC_API_KEY` kullanır; değişkeni `.env.example` dosyasında belgele.

## Go derleme önbelleğini paylaş

- CI’da `go vet`, `go build` ve Go testleri aynı Docker volume üzerinden derlenmiş paketleri paylaşır. Go testleri her koşuda yeniden çalışır; `-count=1`, PostgreSQL, Vitest, biçim ve tip kontrolleri değişmez.
- Yerelde mevcut komutlar önbellek ayarı olmadan çalışmaya devam eder. Docker önbelleğine erişilemezse CI hata döndürür; hiçbir denetim atlanmaz.
- Bu dilimde koşular arasında cache aktarımı, testlerin paralelleştirilmesi, değişen dosyaya göre filtreleme ve bağımlılık ekleme kapsam dışıdır.

## Etkin dilim: Kampanya ekranlarını sadeleştir

- Ana sayfa Claude modunu metin ve renkli durum noktasıyla gösterir. Kampanya kartları başlık, statü, adım, oluşturulma ve güncelleme zamanı ile uygun eylemleri gösterir. Eski kayıtta bilinmeyen oluşturulma zamanı uydurulmaz.
- Kitle ekranında önizleme toplamından ayrı, dil yönlendirmesine göre dahil/hariç SMS ve e-posta sayıları değişir. Gönderim ve izin kuralları değişmez.
- Önizleme düzenleme düğmesi sadeleşir. Zamanlayıcı yerel saat dilimini gösterir, açılışta sonraki tam dakikayı seçer, geçmiş zamanı reddeder ve UTC gönderir. A/B durum tablosunun başlığı solda ve kalındır. Anında gönderim ayrı kalır.

## Etkin dilim: Kontrollü API kapanması

- `SIGINT` ve `SIGTERM` sinyallerinde API yeni HTTP bağlantılarını kapatır ve aktif istekleri 10 saniyeye kadar bekler. İşçi yeni iş almayı bırakır; ayrılmış sağlayıcı çağrılarını çağrı başına 5 saniye sınırıyla tamamlar ve son durumu ayrı, sınırlı bir bağlamla yazar. API iki akışı da bekler. Compose API’ye 15 saniye kapanma süresi verir.
- Zorla öldürmede veya depolama hatasında tamamlanma garantisi yoktur. Kuyruk, hız sınırı ve sağlayıcı sözleşmesi değişmez.

## Altyapı dilimi: Yapılandırılmış API logları

- API stdout’a JSON yazar ve aynı `service=api` logger’ını constructor üzerinden paylaşır. Var olan hata mesajları korunur. `preview_created`, `approval_created`, `delivery_started` ve terminal `job_finished` olayları yalnız belirtilen kimlik, sayaç, kaynak ve durum alanlarını taşır.
- Her Claude SDK çağrısı için bir `claude_call` kaydı: işlem, deneme, sonuç sınıfı ve süre. Brief, model çıktısı, kitle verisi, anahtar, ham sağlayıcı hatası veya kişi/mesaj bilgisi yazılmaz. SDK çağrısı gerçek modele gitmeden yerel HTTP ile sınanabilir.

## Altyapı dilimi: Ön yüz sınır testleri

Docker’daki `make test` ve `make check`, Vitest ile gerçek NDJSON ayrıştırıcısını ve kampanya kayıt kuyruğunu çalıştırır. Bölünmüş satır tamamlanır; eksik, bilinmeyen veya geçersiz bitiş reddedilir. İkinci kayıt ilk yanıtı ve yeni sürümü bekler; kayıt hatası arayüze iletilir. Ürün davranışı, tarayıcı testi ve CI workflow dosyası değişmez.

## Teslim dilimi: Ana test komutunda iki süiti çalıştır

`make test`, Docker içinde Vitest ve Go/PostgreSQL süitlerini çalıştırır ve bir süit başarısızsa hata döndürür. `make check` bunları bir kez çalıştırır. Tarayıcı provası ayrı, mevcut yalnız Compose komutu sunucu testleri için kullanılabilir. Paket ve CI workflow dosyası değişmez.

## İlk dilim: API anahtarı olmadan taslak oluşturma

Vue uygulamasını Docker içinde derle. Sayfa ve taslak API’si tarayıcıdan aynı kaynak ve tek dış port üzerinden erişilebilir olmalı. Bu, kampanya akışının ilk kontrol noktasıdır. Sunum şekli için [altyapı kararına](DECISIONS.md) bak.

- API anahtarı ve makinede kurulu Go veya Node olmadan `docker compose up` çalıştır. Vue ekranını aç ve [CASE.md](../CASE.md) dosyasındaki örnek kampanya isteğini gönder. Ekranda, sahte dil modelinin her çalıştırmada aynı şekilde ürettiği SMS, e-posta konusu ve e-posta gövdesi görünür.
- Go API’si, sahte model çıktısını yapılandırılmış JSON olarak doğrular. Boş istek, üretim başlamadan reddedilir. Taslak geçersizse API taslağı reddeder; arayüz hata gösterir ve taslağı kullanılabilir olarak sunmaz. SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir.
- `make test`, sunucu testlerini API anahtarı gerektirmeden Docker içinde çalıştırır. Başarılı üretimi, geçersiz girdiyi ve geçersiz sağlayıcı çıktısını kapsar.

Bu dilimin kapsamı dışında: kitle kuralları ve başlangıç verisi, içeriğin parça parça aktarımı, kişiselleştirme, gerçek Claude bağdaştırıcısı, onay, kuyruk, gönderim sağlayıcısı ve takip. Bunlar çekirdek kapsamda kalır. Bu dilim için veritabanı veya kuyruk servisi gerekmez.

## Altyapı dilimi: Testleri yalnız Docker Compose ile çalıştır

**Durum:** Kabul edildi.

- Temiz kopyada yalnız Docker ve Docker Compose ile, önceden hazırlanmış proje imajı, `make`, yerel dil çalışma zamanı veya API anahtarı olmadan sunucu testlerini çalıştır. Test Compose dosyası mevcut Go test hedefini kaynak koddan derler; `make test` ile aynı Go test komutu ve geçici PostgreSQL kullanılır.
- Testler PostgreSQL hazır olduktan sonra çalışır. Başarılı ve bilerek başarısız çalıştırmada Compose, test kapsayıcısının çıkış kodunu iletir. Yeni test betiği veya ikinci test süiti ekleme.
- Farklı proje adı kullan: test veritabanı, ağ ve kapsayıcılar çalışan uygulamadan ayrıdır. Başarı veya hata sonrası ayrı temizleme komutu, yalnız test kaynaklarını kaldırır; demo kapsayıcılarına ve kalıcı verisine dokunmaz.
- README, doğrudan çalıştırma ve temizleme komutlarını verir. `make test` ve `make check` çalışmaya devam eder. Temiz kopyada iki test yolu da doğrulanır; başarısız çıkış kodu ayrıca gösterilir.

**Kapsam dışı:** Yeni uygulama servisi, yeni veritabanı, tarayıcı testlerini test komutuna ekleme veya CI.

## Bonus: GitHub Actions ile anahtarsız doğrulama

**Durum:** Kabul edildi.

- `master` dalını hedefleyen pull request’lerde ve `master` dalına yapılan push’larda tek GitHub-hosted Ubuntu işi çalışır. Kök dizindeki mevcut `make check` komutunu kullanır; biçim, lint, tip/derleme ve PostgreSQL testlerinin hatası CI sonucuna yansır.
- Claude anahtarı veya özel secret gerekmez. İş, depo içeriği için yalnız okuma izni ister. Resmî checkout action’ı tam commit SHA’sına sabitlenir; kimlik bilgileri çalışma kopyasında saklanmaz. Deploy, yayın, imaj yükleme veya depo ayarı değişikliği yok.
- Workflow sözdizimini ve çalıştırdığı komutu yerelde doğrula. README, tetikleyicileri ve yerelde aynı kontrolleri çalıştırmayı gösterir. Uzak depo onaylandığında GitHub Actions’ta gerçek başarılı bir çalıştırma kaydet; bu kanıt yoksa uzak doğrulamayı açık göster.

**Kapsam dışı:** Yeni test süiti, matris, önbellek, canlı Claude, otomatik dağıtım, branch koruması ve diğer bonuslar.
