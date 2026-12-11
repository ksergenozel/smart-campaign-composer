# Teslim gereksinimleri

## Etkin dilim: README vitrini

**Hedef:** Değerlendirici README’yi açtığında ilk ekranda ürünü görür ve ne yapıldığını 30 saniyede kavrar. Vitrin, Claude açıkken gerçek arayüzden alınan bir GIF ve ekran görüntülerinden oluşur.

**Kabul ölçütleri:**

- README başlığının ve tek cümlelik tanımın hemen altında döngülü GIF yer alır. Kayıt dolu kampanya listesinden başlar, tek kampanyanın brief → kitle → içerik → onay → canlı gönderim akışını kesintisiz izler ve listeye döner. GIF 30 saniyeyi ve 10 MB’ı aşmaz; gerekirse kaydın bütünü hızlandırılır.
- Kadraj sabittir; tarayıcının içerik alanının tamamı görünür. Sayfa doğal şekilde kayar. Kırpma, hareketli yakınlaştırma ve yapay imleç yoktur. GIF’in altında aynı örnek kampanya akışından altı tam pencere görüntüsü, açıklamaları ve alternatif metinleriyle üçerli iki satırda yer alır.
- Çekimdeki üç örnek kampanya geçici ortamda arayüzden oluşturulur. Ürün yeni veritabanıyla kampanyasız açılır; kampanya seed’i eklenmez ve 8080’deki demo değişmez.
- Görseller `docs/assets/` altındadır. Tek bir komut veriyi oluşturur, görüntüleri alır ve GIF’i üretir. Komut yalnız Docker ve `.env` ister.
- Görsellerde API anahtarı, yerel dosya yolu veya gerçek kişi verisi yoktur; alıcılar sentetiktir.

**Hata davranışı:** Anahtar yoksa komut açık hata verir ve anahtarsız çekime geçmez. Claude bir adımda başarısız olursa komut durur, geçici kaynakları temizler ve mevcut görselleri değiştirmez.

**Kapsam dışı:** README içinde oynayan video, hata senaryosu kampanyası, ürün davranışında değişiklik, `make check` ve CI kapsamı.

### Gönderim görselinin kadrajı

- `delivery.png`, `segment.png` gibi 2x tam pencere çekimidir. Üst kenarda beyaz panel başlar; gezinme çubuğu, kampanya başlığı ve adım şeridi görünmez. Gönderim sayaçları ve A/B tablosu görünür.

### Üç kampanyalı çekim

- Liste tam kadraj ve normal ölçekte kalır. GIF, Zamanlandı ve Taslak kartlarıyla başlar. Son listede ve `list.png`’de soldan sağa üç kart görünür: Tamamlandı, Zamanlandı, Taslak. Tamamlanan kart GIF’te takip edilen kampanyadır. Uygulamanın son güncellemeye göre liste sırası değişmez.
- Diğer beş PNG, segment örneğindeki gibi ilgili beyaz panelin üst kenarından başlar: Kitle, İçerik, Önizleme ve Onay, Gönderim ve Kampanya Özeti. Taslak görüntüsü tüm taslaklar yazıldıktan sonra alınır. Gezinme çubuğu, kampanya başlığı ve adım şeridi kadraj dışında kalır. Daha fazla içerik için ölçek hafifçe küçültülür; çıktı yine 2560×1600’dür. GIF doğal kaydırmayı, sabit 1280×800 pencereyi ve kesintisiz gerçek Claude akışını korur.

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
