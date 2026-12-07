# Onay gereksinimleri

## Çekirdek gereksinimler

- Pazarlamacı taslağı önizleyebilir, düzenleyebilir ve onaylayabilir.
- Açık onay olmadan gönderim yapma. Son düzenlemeleri doğrula ve onaylanan sürümü gönder.

## Etkin dilim: Taslağı düzenle, önizle ve onayla

**Hedef:** [Doğrulanan içerikten](../content/SPEC.md) klavyeyle **Önizleme ve onay** adımına geç. Kitleyi ve son metni birlikte kontrol edip açıkça onayla.

### Kabul ölçütleri

- **Önizlemeye geç** yalnızca içerik akışı başarıyla doğrulandığında kullanılabilir. `Tab` ve `Enter` ile geçince odak yeni adımın başlığına gider. Ekranda segment, eşleşen kişi sayısı, SMS, e-posta konusu ve gövdesi görünür.
- Üç metin alanı klavyeyle düzenlenebilir. SMS ve konu için sayaçlar mevcut uzunluğu ve 160/80 sınırını gösterir. Metin alanında `Enter` satır ekler; onay yalnızca **Onayla** düğmesi açıkça etkinleştirilince istenir.
- **Geri** odağı İçerik başlığına döndürür. Aynı brief ve segmentle yeniden açıldığında düzenlemeler korunur. Brief veya segment değişirse eski düzenlemeler ve önceki onay yeni bağlamda kullanılamaz.
- Sunucu onay anında son metni doğrular ve onaylanan içerik ile hedef segmentin değişmez bir kopyasını kaydeder. Arayüz, onayın başarıyla kaydedildiğini ve henüz gönderim yapılmadığını bildirir. Bir onay isteği sürerken ikinci onay isteği başlatılmaz. Daha sonra yapılan düzenleme önceki onaylı kopyayı değiştirmez; düzenlenen sürüm yeniden açıkça onaylanmalıdır.

### Hata davranışı

- Boş alan veya SMS/konu sınırı aşımı sunucuda reddedilir. Geçersiz istek onay kaydı oluşturmaz. Doğrulama veya API hatasında kullanıcı aynı adımda kalır; düzenlemeler korunur, hata görünür ve kullanıcı klavyeyle düzelterek ya da yeniden deneyerek devam edebilir.

### Kapsam dışı

[Kuyruk, sahte gönderim ve takip](../delivery/SPEC.md) sonraki çekirdek dilimlere aittir. Bu adım mesaj göndermez. Kişiselleştirme ve alıcıya göre işlenmiş mesaj sınırlarının kontrolü de bu dilime dahil değildir.

**Bonus:** Yok.
