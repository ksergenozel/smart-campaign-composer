# Kitle görevleri

## Sıradaki

- [ ] Kural sözleşmesini, brief kataloğunu ve PostgreSQL seed’ini birlikte tasarla. Bkz. [kitle tasarım notları](#kural-sözleşmesi-ve-brief-kataloğu).
- [ ] Kanal izinlerine göre gönderime uygun kişi sayılarını doğrula.

## Kural sözleşmesi ve brief kataloğu

**Durum:** Bir sonraki kitle dilimi için öneri; ürün davranışı veya alan listesi henüz kesinleşmedi.

- Pazarlamacı kısa bir doğal dil brief’i yazar. Kampanya amacı, teklif ve ton içerik üretimine; şehir ve olay koşulları kitleye aittir. Brief’te açıkça istenmeyen bir filtre uydurma. Belirsiz veya desteklenmeyen kural varsa tüm segmenti durdur ve açıklama iste; kuralı düşürüp kitleyi genişletme. Kanal izinleri modelden bağımsız uygulanır.
- Küçük bir örnek ve test kataloğuyla başla: `id`, `brief`, `expected_outcome` ve kabul edilen örneklerde `expected_segment` ile sabit seed üzerindeki beklenen alıcılar veya eşleşme sayısı. Amaç, davranış kategorisi ve karmaşıklık yalnızca örnekleri gruplayacaksa test etiketi olsun. Bu dilime katalog ekranı, veritabanı tablosu veya zorunlu brief formu ekleme.
- Başlangıç önerisi: profil alanı `city` için `eq` ve `in`; olaylar `cart_add` ve `purchase` için `exists` ve `not_exists`; zaman penceresi `last_days`; koşullar arasında düz **VE**. Aynı alanda şehirler arası **VEYA**, `in` ile ifade edilebilir. Alanlar veya farklı koşul grupları arasındaki **VEYA** örnekler gerektirene kadar kapsam dışı; **VE** olarak yorumlanmaz.
- `not_in` için eksik değer davranışını; `gte`, `gt`, `lte`, `lt` için sayısal alanı ve birimi önce tanımla. `before_days`, `this_month`, `last_month`, `this_week`, `last_week`, `x month` ve `all_time` örnek ihtiyacı doğdukça değerlendirilir. Kural sözleşmesinde referans anı, saat dilimi, kayan ve takvim penceresi farkı ile başlangıç/bitiş sınırları açık olmalı; ortak filtreyi sabit saatle doğrula.
- Örnek brief: `city = İstanbul` VE son 30 günde `cart_add` var VE aynı pencerede `purchase` yok. Model yalnızca yapılandırılmış aday kural üretir; sunucu alan, operatör ve değerleri doğrular, parametreli sorguyu kendisi kurar. Katalog, [canlı Claude karşılaştırmasına](../content/TASKS.md#canlı-claude-karşılaştırması) da girdi olur.

## Tamamlananlar

- [x] Kampanya isteğinden kitle önizlemesine klavyeyle geç. [Doğrulama kaydı](PLAN.md#doğrulama).
