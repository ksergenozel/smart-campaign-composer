# Kitle gereksinimleri

## Çekirdek gereksinimler

- Kampanya isteğinden doğrulanmış bir segment üretilir. Arayüz, segmente uyan kişi sayısını gösterir.
- Desteklenmeyen kuralları reddet. Sorguyu sunucu oluşturur; modelin ürettiği SQL çalıştırılmaz. Eşleşen herkesi gönderime uygun sayma; uygunluğu kanal bazında belirle.

## Etkin dilim: Kampanya isteğinden kitle önizlemesine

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
