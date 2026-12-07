# Kitle kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Kitle önizlemesini deterministik veriyle başlat

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** İlk klavye akışında model, örnek şehir ve süreyi döndürür. Sunucu JSON kuralını doğrular ve beş sahte kaydı gerçekten filtreler. Böylece model çıktısı ve sayaç, anahtar ve yeni bağımlılık olmadan uçtan uca doğrulanır.

**Alternatif ve bedeli:** Önce gerçek Claude ve kalıcı başlangıç verisini bağlamak daha çeşitli brief’leri destekler ancak ilk kullanıcı akışını geciktirir. Bunlar sonraki çekirdek dilimlere kalır.
