# Gönderim kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## İlk sahte gönderimi süreç içi kuyrukla çalıştır

**Durum:** İlk demoda uygulandı. Kalıcılık diliminde [yerini yeni karar aldı](#onay-gönderim-ve-işi-ayrı-kaydet).

**Seçim ve gerekçe:** Mevcut Go servisinde bir işçi ve bellekte kuyruk kullan. Onay, alıcı seçimi ve iş oluşturma sunucuda kalır. Vue başlatma sırasında yalnızca onay kimliğini gönderir, ardından gönderim durumunu sorgular. Örnek kampanya yeni servis, paket veya anahtar gerektirmeden baştan sona çalışır. Yeniden başlatma bekleyen işleri ve durumu siler.

**Alternatif ve bedeli:** Bu dilimde kalıcı veritabanı kuyruğu kurmak yeniden başlatmaya dayanıklılık sağlar, ancak şema ve işçi kurtarma kurallarını ilk demoya ekler. Sonraki dilim için bkz. [kalıcı gönderim modeli](#onay-gönderim-ve-işi-ayrı-kaydet).

## Onay, gönderim ve işi ayrı kaydet

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** `approvals` doğrulanmış segmenti ve onaylı metni değişmez olarak saklar. `deliveries` bir onayla başlatılan gönderimi temsil eder (`approval_id` benzersiz). `delivery_jobs` alıcı ve kanal başına bir iş saklar (`delivery_id`, `recipient_id`, `channel` birleşimi benzersiz). Gönderimi ve tüm işlerini tek işlemde yaz. Sıfır alıcılı gönderimin de kimliği kalır. Canlı sayaçları işlerden hesapla; işçi onaylanan metni okur.

**Alternatif ve bedeli:** Onay ile gönderimi aynı kayıtta tutmak bir tabloyu azaltır, ancak açık başlatma adımını ve sıfır alıcılı gönderimleri onay kaydının değişken durumuna bağlar. Ayrı `campaigns` tablosunu, taslağı yeniden açma veya onayları tek kampanya altında gruplama ihtiyacı oluşana kadar ertele. Bu dilim aynı onay altında çift iş açılmasını önler; farklı onaylar arası tekilleştirme kuralı açık kalır.

## Sonucu belirsiz işi otomatik gönderme

**Durum:** Kabul edildi. İlk kalıcılık dilimi için.

**Seçim ve gerekçe:** İşçide hiç başlamamış işler yeniden başlatma sonrası devam eder. Sağlayıcıya iletilmiş olabilecek ve sonucu kaydedilmemiş işi `uncertain` olarak sakla. Mevcut API bu işi `failed` toplamında gösterir.

**Alternatif ve bedeli:** Yarım kalan işi otomatik kuyruğa almak iş kaybını azaltır, fakat önceki çağrı kabul edildiyse çift teslimat oluşturabilir. Bu riski sonraki dilimde aynı iş kimliğiyle sağlayıcı tekilleştirmesi ve sınırlı yeniden denemeyle ele al.
