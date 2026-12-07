# İçerik kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Taslak parçalarını tek HTTP yanıtında taşı

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Mevcut `POST /api/drafts` isteğine satırlarla ayrılmış JSON (NDJSON) akışı döndür. Aynı bağlantı brief’i alır ve metin parçalarını iletir. Go ve tarayıcının yerleşik araçları yeterli; Nginx yalnızca bu rotada akışı tamponlamaz. Sunucu doğrulamadan `done` olayı göndermez.

**Alternatif ve bedeli:** `EventSource` kullanmak bir oluşturma isteğiyle ayrı bir dinleme isteği gerektirir. Tek bir POST akışı için bu, ek durum ve uç nokta getirir. SSE çerçevelerini POST yanıtında `fetch` ile okumak da mümkün; bu dilimde satır başına bir JSON nesnesi daha az ayrıştırma gerektirir.
