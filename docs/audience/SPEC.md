# Kitle gereksinimleri

## Çekirdek gereksinimler

- Kampanya isteğinden doğrulanmış bir segment üretilir. Arayüz, segmente uyan kişi sayısını gösterir.
- Desteklenmeyen kuralları reddet. Sorguyu sunucu oluşturur; modelin ürettiği SQL çalıştırılmaz. Eşleşen herkesi gönderime uygun sayma; uygunluğu kanal bazında belirle.

## İlk dilim: Kampanya isteğinden kitle önizlemesine

**Hedef:** Kampanya isteği → Kitle → İçerik → Önizleme ve onay → Gönderim akışının ilk geçişini kur. Bu dilimde yalnızca ilk iki adımı bağla.

### Kabul ölçütleri

- [Örnek kampanya isteğini](../CASE.md) klavyeyle yazıp **Kitleyi bul** düğmesini etkinleştirince, sunucunun doğruladığı segment ve bilinen sahte veri kümesindeki eşleşme sayısı **Kitle** adımında görünür. Sıfır eşleşme, hata yerine `0` olarak gösterilir.
- `Tab` ve `Shift+Tab` ile kontrollere erişilir, odak görünür kalır. Odaktaki düğme `Enter` ile etkinleşir; metin alanındaki `Enter` yeni satır açar. Kitle adımına geçince odak adım başlığına gider.
- Klavyeyle **Geri** düğmesini etkinleştirince kampanya isteği korunur ve odak metin alanına döner. İstek değişirse önceki kitle sonucu artık kullanılamaz.

### Hata davranışı

- Boş istek, desteklenmeyen segment kuralı veya API hatasında kullanıcı kampanya isteği adımında kalır. Girdi korunur, anlaşılır bir hata gösterilir ve klavyeyle yeniden deneme yapılabilir. Başarısız istek kitle sonucu göstermez.

### Kapsam dışı

İçerik adımına geçiş, onay, gönderim ve takip sonraki çekirdek dilimlere aittir. Bu dilim için yeni teknoloji veya paket seçimi yapılmadı.

**Bonus:** Yok.

## Kitle dilimi: Brief kataloğu, kural sözleşmesi ve seed

**Durum:** İncelemeye açık.

**Hedef:** Doğal dil brief’inden doğrulanmış bir segment al. Gerçek PostgreSQL verisi üzerinde önizleme yap ve aynı kuralı onaylı gönderim yolunda kullan. Katalog ve anahtarsız testler, [sonraki canlı Claude karşılaştırmasına](../content/TASKS.md#canlı-claude-karşılaştırması) dayanak olur.

### Kabul ölçütleri

- `docker compose up`, aynı PostgreSQL’de `users` ve `events` tablolarını kurar ve yaklaşık 3.000 sahte kullanıcıyı yükler. Veri; birden çok şehir, kanal izinlerinin farklı birleşimleri, birden çok olay, hiç olay olmaması ve zaman sınırı örnekleri içerir. Tekrar başlatma kullanıcı veya olay çoğaltmaz, kayıtlı gönderim geçmişini silmez. Gerçek iletişim bilgisi kullanılmaz; eski gönderimlerdeki alıcı kimlikleri başka kişilere atanmaz.
- Pazarlamacı mevcut doğal dil alanını kullanır. Kampanya amacı, teklif ve ton içerik girdisidir. İlk kural sözlüğü: `city` için `eq` veya `in`; `cart_add` ve `purchase` için `exists` veya `not_exists`. Koşullar **VE** ile birleşir. `in` aynı alan içindeki alternatifleri ifade eder; gruplar arası **VEYA** kabul edilmez. Boş veya koşulsuz segment herkese gönderim anlamına gelmez.
- Olay zaman penceresi `last_days` ile sınırlıdır: 1–365 tam gün, UTC ve referans anından geriye kayan aralık. Başlangıç dahil, bitiş hariç. Referans anını sunucu seçer; model üretmez. Önizleme, onay ve gönderim aynı referans anını ve doğrulanmış kuralı kullanır. Kişi sayısı, uyan olay sayısı değildir: bir alıcı bir kez sayılır. Gönderim, kitle eşleşmesine ek olarak güncel kanal iznini ve iletişim bilgisini kontrol eder.
- En az sekiz katalog örneği; tek şehir, şehir listesi, olumlu ve olumsuz olay koşulları, sıfır eşleşme, zaman sınırı, belirsiz brief ve desteklenmeyen gruplar arası **VEYA** yollarını kapsar. Kabul edilen örneklerde kural ve sabit seed üzerindeki beklenen eşleşmeler; diğer örneklerde beklenen açıklama veya ret kayıtlıdır. `make test`, gerçek PostgreSQL üzerinde katalog sonuçlarını API anahtarı olmadan doğrular.
- Mevcut klavye akışı korunur. Önizleme, doğrulanmış koşulları ve eşleşen kişi sayısını okunur biçimde gösterir. Sahte modelin desteği örneklerle sınırlıysa bu sınır açıkça belirtilir; bilinmeyen brief’e örnek kitle otomatik uygulanmaz.

### Hata davranışı

- Belirsiz veya desteklenmeyen istek için düzeltme iste ve brief’i koru. Geçersiz model çıktısında segment döndürme. Alan, operatör veya koşul atarak kapsamı genişletme. SQL’i sunucu oluşturur; değerler parametre olarak geçer.
- **Geçiş önerisi:** Kuyruğa daha önce yazılmış işler ve gönderim geçmişi korunur. Eski veri kümesine göre onaylanmış ama henüz başlatılmamış gönderim için yeni önizleme ve onay gerekir. Daha büyük seed üzerinde eski onayla sessizce yeni işler oluşturulmaz.

### Kapsam dışı

Katalog ekranı veya tablosu, zorunlu brief alanları, `not_in` ve sayısal operatörler, diğer zaman pencereleri, gruplar arası **VEYA**, kişiselleştirme, ayrı kanal önizleme sayaçları, gerçek Claude bağlantısı ve ücretli model karşılaştırması. Mevcut teslimat güvenilirliği kuralları değişmez.
