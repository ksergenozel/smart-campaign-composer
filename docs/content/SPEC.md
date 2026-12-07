# İçerik gereksinimleri

## Çekirdek gereksinimler

- SMS ve e-posta içeriği arayüzde parça parça görünür. Tamamlanan yapılandırılmış çıktı sunucuda doğrulanır.
- SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir. Tanımlı kişiselleştirme değişkenlerini destekle ve değişkenler yerine konduktan sonra uzunlukları doğrula.

## İlk dilim: Kitleden akan taslağa

**Hedef:** [Kitle önizlemesinden](../audience/SPEC.md) sonra, API anahtarı olmadan klavyeyle **İçerik** adımına geç ve doğrulanmış bir taslak gör.

### Kabul ölçütleri

- Kitle adımında **İçeriği oluştur** düğmesine klavyeyle ulaş ve `Enter` ile etkinleştir. Odak **İçerik** başlığına geçer. Kampanya isteği ve kitle sonucu korunur.
- SMS, e-posta konusu ve gövdesi tamamlanmadan önce ekranda parça parça görünür. Arayüz, parçaların geçici olduğunu belirtir. Sunucu tamamlanan yapılandırılmış çıktıyı doğruladıktan sonra arayüz taslağı tamamlanmış gösterir. SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir.
- **Geri** klavyeyle çalışır ve odağı Kitle başlığına döndürür. Akış sürüyorsa geri gitmek onu iptal eder; geç gelen parçalar ekranı değiştirmez. Tamamlanmış taslak geri gidince korunur. İstek veya segment değişirse önceki taslak kullanılmaz.

### Hata davranışı

- API hatası, yarıda kesilen akış veya geçersiz nihai çıktı durumunda kullanıcı **İçerik** adımında kalır. Kısmi içerik tamamlanmış taslak olarak gösterilmez. Kampanya isteği ve kitle korunur; kullanıcı **Tekrar dene** düğmesini klavyeyle etkinleştirerek yeni bir akış başlatabilir.

### Kapsam dışı

Taslak düzenleme, kişiselleştirme, gerçek Claude bağdaştırıcısı, önizleme ve onay, gönderim. Bunlar sonraki çekirdek işlerdir. Bu spec yeni teknoloji veya paket seçmez.

**Ertelenen bonus:** A/B varyantları; kullanıcı diline göre içerik.

## Claude dilimi: Kitle kuralı ve akan taslak

**Durum:** İncelemeye açık.

**Hedef:** Claude’u mevcut kitle ve taslak üretim sınırlarına bağla. Önizleme, doğrulama, onay ve sahte gönderim kuralları korunur.

### Claude kabul ölçütleri

- `ANTHROPIC_API_KEY` boşsa Compose anahtarsız demoyu mevcut sahte üreticilerle açar. Anahtar `.env` üzerinden verildiğinde yalnız Go servisine iletilir ve kitle ile taslak üretimi Claude’a gider. Bir model hatası sahte sonuçla gizlenmez. Anahtar, sağlayıcının ham hata içeriği ve bağlantı bilgileri arayüze veya loglara yazılmaz.
- Claude kitle için yalnızca [mevcut koşul sözlüğünde](../audience/SPEC.md#kitle-dilimi-brief-kataloğu-kural-sözleşmesi-ve-seed) yapılandırılmış aday kural veya açıklama ihtiyacı döndürür. Belirsiz ve desteklenmeyen brief’te önizleme oluşturma; koşul düşürerek kitleyi genişletme. Go alanları, operatörleri ve değerleri doğrulamaya devam eder. Modelin çıktısı SQL, saat, sayaç veya alıcı listesi olarak kullanılmaz.
- Claude taslağında SMS, e-posta konusu ve gövdesinin parçaları mevcut NDJSON akışında model üretirken görünür. Geçici parçalar, onaylanabilir taslak değildir. Geçerli tamamlanma sinyalinden ve sunucu doğrulamasından sonra `done` gönderilir; SMS 160 ve e-posta konusu 80 karakter sınırında kalır. Sağlayıcıya yalnız kampanya isteği ve ilgili sistem yönergesi gider; PostgreSQL alıcı kayıtları ve kanal izinleri gönderilmez.
- `make test` anahtarsız çalışır. HTTP sağlayıcı sınırında test sunucusuyla geçerli kitle ve akış, ilk parçanın bitişten önce iletilmesi, açıklama isteği, geçersiz çıktı, kesinti ve iptal doğrulanır. Demo için canlı API çağrısı şart değildir.

### Claude hata davranışı

- Sağlayıcı reddi, `429`, zaman aşımı, eksik çıktı veya erken kapanma halinde geçerli sonuç varmış gibi davranma. Akış başlamadan genel API hatası, başladıktan sonra son `error` olayı döndür. Brief ve mevcut kitle sonucu korunur, kullanıcı klavyeyle tekrar deneyebilir.
- **Geri** veya tarayıcının iptali Claude isteğine iletilir. İptal edilmiş ya da tamamlanmamış akış onaya açılamaz. İstek ve yanıt boyutu ile bekleme süresi sınırlıdır.

### Claude kapsamı dışında

Kural dilini genişletme, yeni kitle verisi, kişiselleştirme, otomatik model geçişi, ücretli canlı model karşılaştırması ve gerçek SMS/e-posta. Model kimliği ve istemci seçimi uygulama planında kesinleşir.
