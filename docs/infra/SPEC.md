# Altyapı gereksinimleri

## Çekirdek gereksinimler

- Compose; Vue uygulamasını, sunucuyu, birkaç bin sahte kullanıcıdan oluşan başlangıç verisini ve sahte gönderim sağlayıcısını ek kurulum gerektirmeden başlatır.
- Testler, makinede Go veya Node kurulu olmadan ve gerçek API anahtarı gerektirmeden Docker içinde çalışır. Gerçek Claude bağdaştırıcısı `ANTHROPIC_API_KEY` kullanır; değişkeni `.env.example` dosyasında belgele.

## İlk dilim: API anahtarı olmadan taslak oluşturma

Vue uygulamasını Docker içinde derle. Sayfa ve taslak API’si tarayıcıdan aynı kaynak ve tek dış port üzerinden erişilebilir olmalı. Bu, kampanya akışının ilk kontrol noktasıdır. Sunum şekli için [altyapı kararına](DECISIONS.md) bak.

- API anahtarı ve makinede kurulu Go veya Node olmadan `docker compose up` çalıştır. Vue ekranını aç ve [CASE.md](../CASE.md) dosyasındaki örnek kampanya isteğini gönder. Ekranda, sahte dil modelinin her çalıştırmada aynı şekilde ürettiği SMS, e-posta konusu ve e-posta gövdesi görünür.
- Go API’si, sahte model çıktısını yapılandırılmış JSON olarak doğrular. Boş istek, üretim başlamadan reddedilir. Taslak geçersizse API taslağı reddeder; arayüz hata gösterir ve taslağı kullanılabilir olarak sunmaz. SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir.
- `make test`, sunucu testlerini API anahtarı gerektirmeden Docker içinde çalıştırır. Başarılı üretimi, geçersiz girdiyi ve geçersiz sağlayıcı çıktısını kapsar.

Bu dilimin kapsamı dışında: kitle kuralları ve başlangıç verisi, içeriğin parça parça aktarımı, kişiselleştirme, gerçek Claude bağdaştırıcısı, onay, kuyruk, gönderim sağlayıcısı ve takip. Bunlar çekirdek kapsamda kalır. Bu dilim için veritabanı veya kuyruk servisi gerekmez.

## Altyapı dilimi: Testleri yalnız Docker Compose ile çalıştır

**Durum:** İncelemeye açık.

- Temiz kopyada yalnız Docker ve Docker Compose ile, önceden hazırlanmış proje imajı, `make`, yerel dil çalışma zamanı veya API anahtarı olmadan sunucu testlerini çalıştır. Test Compose dosyası mevcut Go test hedefini kaynak koddan derler; `make test` ile aynı Go test komutu ve geçici PostgreSQL kullanılır.
- Testler PostgreSQL hazır olduktan sonra çalışır. Başarılı ve bilerek başarısız çalıştırmada Compose, test kapsayıcısının çıkış kodunu iletir. Yeni test betiği veya ikinci test süiti ekleme.
- Farklı proje adı kullan: test veritabanı, ağ ve kapsayıcılar çalışan uygulamadan ayrıdır. Başarı veya hata sonrası ayrı temizleme komutu, yalnız test kaynaklarını kaldırır; demo kapsayıcılarına ve kalıcı verisine dokunmaz.
- README, doğrudan çalıştırma ve temizleme komutlarını verir. `make test` ve `make check` çalışmaya devam eder. Temiz kopyada iki test yolu da doğrulanır; başarısız çıkış kodu ayrıca gösterilir.

**Kapsam dışı:** Yeni uygulama servisi, yeni veritabanı, tarayıcı testlerini test komutuna ekleme veya CI.

**Ertelenen bonus:** Sürekli entegrasyon (CI).
