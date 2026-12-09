# Teslim kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Sağlayıcı hatasını yerel demo ayarıyla göster

**Durum:** `retry-and-reject` seçeneği geçerli. O dönemdeki hatasız varsayılanın yerini [düşük oranlı hata modu](../delivery/SPEC.md#etkin-dilim-varsayılan-mockta-düşük-oranlı-hata) aldı. [İlk kabul ölçütleri](SPEC.md#son-ürün-kontrolü).

**Seçim ve gerekçe:** `retry-and-reject` ile ilk SMS denemesinde `429`, e-postada kalıcı ret üret. Değerlendiren kişi, ek servis kurmadan aynı ekran üzerinden yeniden denemeyi ve son durumu tekrarlanabilir biçimde görebilir.

**Alternatif ve bedeli:** Hataları rastgele üretmek varsayılan akışın sonucunu değiştirir ve gösterimin tekrarını zorlaştırır. Arayüzden veya API’den senaryo seçimi eklemek, değerlendiricinin ihtiyaç duymadığı yeni bir ürün yüzeyi açar.
