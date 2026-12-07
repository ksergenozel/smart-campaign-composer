# Gönderim gereksinimleri

## Çekirdek gereksinimler

- Onaylı mesajları bir kuyruk üzerinden asenkron olarak sahte sağlayıcıya gönder. Yalnızca ilgili kanalda izni olan kullanıcıları dahil et.
- Kanal başına saniyede en fazla 100 mesaj gönder. Yeniden deneme davranışını tanımla ve yinelenen gönderimleri önle. Sahte sağlayıcı hata, gecikme ve `429` üretebilmeli.

**Bonus:** Zamanlanmış gönderim.
