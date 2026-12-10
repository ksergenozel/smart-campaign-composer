# Teslim gereksinimleri

## Kampanya kartları ve planlanan saat

- Kampanya listesi geniş ekranda üç, tablette iki, telefonda tek sütun gösterir. Başlık, durum, adım ve tarihler dikey kartta eylemlerin üstündedir. Her satırdaki eylemler altta hizalanır. Mevcut devam, takip ve taslak silme kuralları değişmez.
- Gönderim durumunda planlanan an önce tarayıcının yerel saati ve saat dilimiyle, sonra UTC olarak görünür. API, veritabanı, işçi ve zamanlama kuralları değişmez. Kartlar plan saatini taşımaz; bu bilgi gönderim ekranındadır.

## Çekirdek gereksinimler

- Değerlendiren kişi deponun temiz bir kopyasından uygulamayı başlatabilir ve testleri çalıştırabilir.
- README, karar notları, incelenmiş ham yapay zekâ oturum kayıtları ve okunabilir bir commit geçmişi sun. Herkese açık depo bağlantısını yedi gün içinde e-postadaki tüm alıcıları yanıtlayarak ilet. Depoyu değerlendirme sonuna kadar açık tut.

## Değerlendirici rehberi

- Ana README, temiz kurulumdan örnek brief’e, anahtarsız testlere ve inceleme noktalarına doğrudan yol gösterir. Varsayılan akışın ve hata modunun beklenen sonuçları, geri dönüş ve veri silme uyarısı görünür.
- [Kanıt haritası](../README.md) case gereksinimlerini test ve doğrulama kayıtlarına bağlar. Geçmiş kararlar korunur, güncel davranışla çelişen durumlar düzeltilir. Güncel teslim durumu [kontrol listesinde](TASKS.md) ayrı izlenir.

## Kalıcı tarayıcı provası

- Tek komut, yalnız Docker ile geçici ve anahtarsız bir Compose projesi başlatır. Host portu açmaz; mevcut demo ve volume’larına dokunmaz. Geçici test kaynaklarını başarı veya hata sonrasında kaldırır.
- Gerçek Vue, Go ve PostgreSQL akışı kitle sayısını, akan ve tamamlanan taslağı, kaydedilen içeriğin yeniden açılmasını, onayın tek başına gönderim yaratmadığını ve açık başlatma sonrası canlı sayaçları doğrular. Gönderim provası gerçek API, PostgreSQL ve mock sağlayıcı üzerinden çalışır. Tarayıcıdaki iptal, zaman aşımı ve UTC istek yükü kontrolleri ilgili isteği ayrı olarak bekletir veya keser.
- Bu dilimde `make test`, `make check` ve GitHub Actions’ın kapsamı değişmedi. Tarayıcı provası ayrı çalıştırılır. Güncel test kapsamı için bkz. [altyapı spec’i](../infra/SPEC.md#teslim-dilimi-ana-test-komutunda-iki-süiti-çalıştır).

## Son ürün kontrolü

**Durum:** Tarihsel dilim. Başarı odaklı varsayılanın yerini [düşük oranlı hata modu](../delivery/SPEC.md#etkin-dilim-varsayılan-mockta-düşük-oranlı-hata) aldı.

- Varsayılan `docker compose up` ve örnek brief’in sonucu değişmez: bir sahte SMS ve bir sahte e-posta başarılı olur. Başlatma onay gerektirir. Ek servis, arayüz ayarı, API rotası veya gerçek sağlayıcı eklenmez.
- Geliştirici, yalnızca yerel Compose ayarıyla deterministik bir hata senaryosu seçebilir. Bu senaryoda sahte SMS sağlayıcısı ilk denemede `429` döndürür ve yeniden denemede kabul eder; sahte e-posta sağlayıcısı kalıcı ret döndürür. Mevcut sağlayıcı gecikmesi korunur. Tek örnek kampanyada bekleyen yeniden deneme ve ardından `Gönderildi: 1`, `Başarısız: 1` görülür.
- Hatalı ayar açık hata ile reddedilir. Sağlayıcı denemeleri mevcut bütçe, hız ve tekilleştirme kurallarından geçer. README’de anahtarsız çalıştırma komutu, beklenen sayaçlar ve varsayılan moda dönüş yer alır. Go testleri ve izole Compose tarayıcı kontrolü kanıtı kaydedilir.

**Kapsam dışı:** Yeni kampanya özelliği, model karşılaştırması, oturum dışa aktarma veya maskeleme, uzak depoya yayın ve teslim e-postası. Gerçek Claude denemesi isteğe bağlıdır; ilk çağrı çiftinin kanıtı [doğrulama rehberinde](../VERIFICATION.md#canlı-claude-provaları) saklanır.
