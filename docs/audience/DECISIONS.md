# Kitle kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Kitle önizlemesini deterministik veriyle başlat

**Durum:** İlk demoda uygulandı. Yerini [PostgreSQL seed’i ve kural sözleşmesi](PLAN.md#tamamlanan-dilim-brief-kataloğu-kural-sözleşmesi-ve-seed) aldı.

**Seçim ve gerekçe:** İlk klavye akışında model, örnek şehir ve süreyi döndürür. Sunucu JSON kuralını doğrular ve beş sahte kaydı gerçekten filtreler. Böylece model çıktısı ve sayaç, anahtar ve yeni bağımlılık olmadan uçtan uca doğrulanır.

**Alternatif ve bedeli:** Önce gerçek Claude ve kalıcı başlangıç verisini bağlamak daha çeşitli brief’leri destekler ancak ilk kullanıcı akışını geciktirir. Bunlar sonraki çekirdek dilimlere kalır.

## Sahte kullanıcıları ve olayları ayrı sakla

**Durum:** Uygulandı. [Seed ve kural doğrulaması](PLAN.md#tamamlanan-dilim-brief-kataloğu-kural-sözleşmesi-ve-seed).

**Seçim ve gerekçe:** Aynı PostgreSQL veritabanında `users` sahte alıcıları, `events` ise onların zaman damgalı alışveriş geçmişini temsil eder. Başlangıçta `users`: `id`, `first_name`, `email`, `phone`, `city`, `sms_opt_in`, `email_opt_in`; `events`: `id`, `user_id`, `type`, `occurred_at`. İzinler varsayılan olarak kapalıdır. Bir kanal için hem izin hem iletişim bilgisi gerekir. İlk olay türleri `cart_add` ve `purchase`. Örnek segment aynı zaman aralığında sepet olayı olan ve satın alma olayı olmayan kullanıcıyı bir kez sayar.

**Alternatif ve bedeli:** Kullanıcıda yalnızca son sepet ve satın alma zamanını saklamak daha az kayıt gerektirir, ancak olay geçmişini kaybeder. `last_name`, `created_at`, `birth_date` ve `amount` alanlarını ilgili kişiselleştirme veya segment kuralı gerektiğinde değerlendir. İlk gönderim kalıcılığı dilimi örnek alıcılarla devam etti; yeni kitle diliminde PostgreSQL seed’i kullanılır.

## Brief kataloğunu küçük bir test seti olarak tut

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Brief doğal dil olarak kalır. Katalog, sabit veri ve saat üstünde beklenen kuralları ve eşleşmeleri gösteren örneklerden oluşur. Birkaç açık operatör, `last_days` ve düz **VE** ile başla; aynı alan için alternatifleri `in` ile ifade et. İlk dilimin sınırları için bkz. [kitle gereksinimleri](SPEC.md#kitle-dilimi-brief-kataloğu-kural-sözleşmesi-ve-seed).

**Alternatif ve bedeli:** Genel kural ağacı ve katalog ekranı daha fazla brief’i kapsar; doğrulama, kullanıcı arayüzü ve model hata alanını büyütür. Yeni operatör veya pencereyi ancak beklenen alıcıları gösterebilen bir örnekle ekle. Katalog, [seçilecek Claude ayarının karşılaştırmasına](../content/TASKS.md#canlı-claude-karşılaştırması) da girdi olur.

## Kitle verisi değişince eski onayla yeni iş açma

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Eski gönderimleri ve oluşturulmuş işleri koru. Başlatılmamış eski onay için yeniden önizleme ve onay iste; beş kayıtla alınan onay birkaç bin kayıtlık veri seti için kullanılmamalı.

**Alternatif ve bedeli:** Eski onayları yeni kurala otomatik dönüştürmek daha az kullanıcı adımı gerektirir; fakat onay sırasında görülmeyen alıcıları gönderime dahil edebilir. Yeni onay bir ek adım getirir ve mevcut gönderim geçmişini değiştirmez.

## Kanal sayılarını mevcut uygunluk sonucundan hesapla

**Durum:** Kabul edildi. [Kanal sayacı kabul ölçütleri](SPEC.md#kitle-dilimi-kanal-bazında-uygun-alıcı-sayıları).

**Seçim ve gerekçe:** Üç sayıyı önizlemenin mevcut `MatchingUsers` sonucundan çıkar. SQL’in hesapladığı kanal uygunluğu hem önizlemede hem gönderimde kullanılır. Onay ekranı aynı anlık sayıları gösterir; gönderim güncel izinleri ve iletişim bilgisini yeniden kontrol eder.

**Alternatif ve bedeli:** Ayrı bir sayaç sorgusu daha az veri taşıyabilir, ancak mevcut demo ölçeğinde ek sorgu veya paylaşılan SQL altyapısı gerektirir. Önizleme sayısını gönderim hedefi olarak sabitlemek sonradan değişen izinleri yansıtmaz.
