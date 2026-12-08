# Teslim kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Sağlayıcı hatasını yerel demo ayarıyla göster

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#son-ürün-kontrolü).

**Seçim ve gerekçe:** Mevcut sahte sağlayıcıda tek, isteğe bağlı Compose senaryosu göster. İlk SMS denemesinde `429`, e-postada kalıcı ret üret. Değerlendiren kişi aynı ekran üzerinden hem yeniden denemeyi hem de son durumu görebilir; varsayılan başarılı demo korunur.

**Alternatif ve bedeli:** Hataları rastgele üretmek varsayılan akışın sonucunu değiştirir ve gösterimin tekrarını zorlaştırır. Arayüzden veya API’den senaryo seçimi eklemek, değerlendiricinin ihtiyaç duymadığı yeni bir ürün yüzeyi açar.
