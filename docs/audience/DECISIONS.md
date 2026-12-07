# Kitle kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Kitle önizlemesini deterministik veriyle başlat

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** İlk klavye akışında model, örnek şehir ve süreyi döndürür. Sunucu JSON kuralını doğrular ve beş sahte kaydı gerçekten filtreler. Böylece model çıktısı ve sayaç, anahtar ve yeni bağımlılık olmadan uçtan uca doğrulanır.

**Alternatif ve bedeli:** Önce gerçek Claude ve kalıcı başlangıç verisini bağlamak daha çeşitli brief’leri destekler ancak ilk kullanıcı akışını geciktirir. Bunlar sonraki çekirdek dilimlere kalır.

## Sahte kullanıcıları ve olayları ayrı sakla

**Durum:** Kabul edildi. Uygulama sonraki kitle diliminde.

**Seçim ve gerekçe:** Aynı PostgreSQL veritabanında `users` sahte alıcıları, `events` ise onların zaman damgalı alışveriş geçmişini temsil eder. Başlangıçta `users`: `id`, `first_name`, `email`, `phone`, `city`, `sms_opt_in`, `email_opt_in`; `events`: `id`, `user_id`, `type`, `occurred_at`. İzinler varsayılan olarak kapalıdır. Bir kanal için hem izin hem iletişim bilgisi gerekir. İlk olay türleri `cart_add` ve `purchase`. Örnek segment aynı zaman aralığında sepet olayı olan ve satın alma olayı olmayan kullanıcıyı bir kez sayar.

**Alternatif ve bedeli:** Kullanıcıda yalnızca son sepet ve satın alma zamanını saklamak daha az kayıt gerektirir, ancak olay geçmişini kaybeder. `last_name`, `created_at`, `birth_date` ve `amount` alanlarını ilgili kişiselleştirme veya segment kuralı gerektiğinde değerlendir. Kalıcılık dilimi mevcut örnek alıcılarla devam eder.
