# Teslim kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## README vitrinini tekrarlanabilir bir çekim komutuyla üret

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#etkin-dilim-readme-vitrini).

**Seçim ve gerekçe:** Ayrı bir Compose projesinde Claude açık uygulamayı kuran, kampanyaları gerçek arayüzden oluşturan, ekran görüntülerini alan ve kayıttan GIF üreten bir Playwright betiği kullan. Arayüz son günlerde sık değişti; değişince görseller tek komutla yenilenir. Hareket GIF ile gösterilir, çünkü GitHub README’de depodaki MP4 dosyasını oynatmaz; `<video>` yalnız tarayıcı oturumuyla yüklenen `user-attachments` adresinde çalışır ve bu yükleme bir issue veya yorum bırakır.

**Alternatif ve bedeli:** Tek seferlik çekim depoya daha az kod koyar; arayüz değişince görseller eskir ve yenilemek elle yapılır. Anahtarsız çekim deterministik ve ücretsizdir fakat Claude’un gerçek çıktısını göstermez. Claude metinleri ve bekleme süreleri çekimden çekime değişebilir.

**Kadraj ve veri:** Kırpılmış ekranlar, atlanan beklemeler ve ürüne eklenen kampanya seed’i yerine tek sabit pencerede kesintisiz akış kaydedilir. Üç örnek kampanya yalnız çekim ortamında arayüzden hazırlanır. Aynı pencereden alınan ekran görüntüleri kayıttaki kampanyayı takip eder.

## Sağlayıcı hatasını yerel demo ayarıyla göster

**Durum:** `retry-and-reject` seçeneği geçerli. O dönemdeki hatasız varsayılanın yerini [düşük oranlı hata modu](../delivery/SPEC.md#etkin-dilim-varsayılan-mockta-düşük-oranlı-hata) aldı. [İlk kabul ölçütleri](SPEC.md#son-ürün-kontrolü).

**Seçim ve gerekçe:** `retry-and-reject` ile ilk SMS denemesinde `429`, e-postada kalıcı ret üret. Değerlendiren kişi, ek servis kurmadan aynı ekran üzerinden yeniden denemeyi ve son durumu tekrarlanabilir biçimde görebilir.

**Alternatif ve bedeli:** Hataları rastgele üretmek varsayılan akışın sonucunu değiştirir ve gösterimin tekrarını zorlaştırır. Arayüzden veya API’den senaryo seçimi eklemek, değerlendiricinin ihtiyaç duymadığı yeni bir ürün yüzeyi açar.
