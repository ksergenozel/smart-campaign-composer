# İçerik gereksinimleri

## Çekirdek gereksinimler

- SMS ve e-posta içeriği arayüzde parça parça görünür. Tamamlanan yapılandırılmış çıktı sunucuda doğrulanır.
- SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir. Tanımlı kişiselleştirme değişkenlerini destekle ve değişkenler yerine konduktan sonra uzunlukları doğrula.

## Etkin dilim: Kitleden akan taslağa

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
