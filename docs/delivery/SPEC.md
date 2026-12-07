# Gönderim gereksinimleri

## Çekirdek gereksinimler

- Onaylı mesajları bir kuyruk üzerinden asenkron olarak sahte sağlayıcıya gönder. Yalnızca ilgili kanalda izni olan kullanıcıları dahil et.
- Kanal başına saniyede en fazla 100 mesaj gönder. Yeniden deneme davranışını tanımla ve yinelenen gönderimleri önle. Sahte sağlayıcı hata, gecikme ve `429` üretebilmeli.

## İlk dilim: Onaylı kampanyayı sahte sağlayıcıya gönder

**Hedef:** [Önizleme ve onaydan](../approval/SPEC.md) sonra klavyeyle **Gönderim** adımına geç ve sahte teslimatı izle.

### Kabul ölçütleri

- **Gönderimi başlat**, yalnızca ekrandaki sürüm onaylıysa kullanılabilir. `Tab` ve `Enter` ile açıkça etkinleştirilir. İstemci yalnızca onay kimliğini gönderir; sunucu metni ve segmenti kendi değişmez onay kaydından alır.
- Sunucu, onaylı segmente uyan sahte alıcıları belirler ve her kanal için izni ayrı kontrol eder. Örnek kampanyada SMS ve e-posta teslimatı gösterilebilir; izinsiz kanala ve segment dışındaki alıcıya iş açılmaz. İzinli alıcı yoksa sıfır iş ve açıklayıcı durum gösterilir.
- İstek sağlayıcı sonucunu beklemeden döner. İşçi, kuyruktaki işleri arka planda sahte sağlayıcıya iletir; gerçek mesaj gönderilmez. Arayüz, **Gönderim** başlığına odaklanır ve sunucudan gelen **Kuyrukta**, **Gönderildi** ve varsa **Başarısız** sayılarını sayfa yenilemeden gösterir.
- Aynı onay kimliğiyle tekrar başlatma mevcut gönderimi döndürür ve ikinci kez iş oluşturmaz. Gönderim başladıktan sonra geri gezinmek gönderimi geri almaz.

### Hata davranışı

- Eksik veya bilinmeyen onayla iş oluşturulmaz. Başlatma isteği başarısız olursa önizleme ve onay bilgisi korunur, hata gösterilir ve klavyeyle yeniden denenebilir. Sağlayıcı hatası **Gönderildi** olarak gösterilmez.

### Kapsam dışı

Bu ilk dilimde yalnızca sahte sağlayıcı ve mevcut örnek veri ile uçtan uca gönderim gösterilir. Kalıcı kuyruk, kanal başına 100 mesaj/s sınırı, sınırlı yeniden deneme, denemeler arası teslimat tekilleştirmesi ve sağlayıcının `429` senaryoları sonraki çekirdek güvenilirlik dilimine aittir. Ölçümler ve sağlık kontrolü [takip diliminde](../tracking/SPEC.md) tamamlanır.

**Ertelenen bonus:** Zamanlanmış gönderim.

## Kalıcılık dilimi: Onaylar ve gönderim

**Hedef:** İlk demodaki beş adımı koru. Onayları, gönderim işlerini ve durumlarını [ana PostgreSQL veritabanında](../DECISIONS.md#ana-veritabanı-olarak-postgresql-kullan) sakla.

### Kalıcılık kabul ölçütleri

- Go servisi yeniden başlatılınca kaydedilmiş onay, aynı kimlikle gönderim başlatmak için kullanılabilir. Bekleyen işler işlenmeye devam eder; gönderim kimliği ve tamamlanmış işlerin durumu korunur.
- Yeniden başlatmada sağlayıcıya iletilmiş olabilecek ve sonucu kaydedilmemiş iş belirsiz olarak işaretlenir; otomatik gönderilmez ve gönderildi sayılmaz. Mevcut durum yanıtında bu iş `failed` toplamına girer.
- Aynı onayla eşzamanlı başlatma istekleri aynı gönderim kimliğini döndürür. İstekleri servis yeniden başladıktan sonra tekrarlamak yeni iş oluşturmaz.
- `docker compose up` ek kurulum veya API anahtarı istemeden demoyu başlatır. `make test`, geçici gerçek PostgreSQL üzerinde kalıcılık ve eşzamanlı başlatma davranışını Docker içinde doğrular.

### Kalıcılık hata davranışı

- Bir gönderim ve ona ait işler eksik kaydedilirse başlatma başarılı sayılmaz. Veritabanına ulaşılamadığında sunucu güvenli bir hata döndürür; arayüz düzenlenen metni korur.

### Kalıcılık kapsamı dışında

Mevcut sahte kitle ve arayüz akışı korunur. Davranışsal hız sınırı, sağlayıcı hataları ve `429`, sınırlı yeniden deneme, sağlayıcı kabul edip sonuç kaydedilemediğinde yeniden denemeler arası tekilleştirme bir sonraki gönderim dilimine aittir. Onaylanan tablo sınırları için bkz. [kalıcı gönderim modeli](DECISIONS.md#onay-gönderim-ve-işi-ayrı-kaydet).
