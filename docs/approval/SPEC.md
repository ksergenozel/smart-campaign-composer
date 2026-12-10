# Onay gereksinimleri

## Kampanya kanallarını seç

- Claude, brief’te açıkça geçen kanalları önizleme yanıtında `requested_channels` olarak önerebilir. Öneri kitle koşulunu, sayıları veya gönderimi değiştirmez. Anahtarsız mod öneri üretmez.
- Kitle ekranında SMS ve e-posta ayrı seçilir. Yeni önizlemede öneri varsa başlangıç seçimi olarak uygulanır; öneri yoksa iki kanal seçilir. Kullanıcı seçimi değiştirebilir ve seçim taslakla saklanır. İkisi de kaldırılırsa üretim başlamaz.
- Onay içeriğinde `channels` alanı olmayan kayıt iki kanal olarak okunur; açık `[]` geçersizdir ve onay/üretim `400` döner. Yalnız seçilen alanlar üretilir, doğrulanır ve gönderim işi olabilir. Dil ve A/B yönlendirmesi seçili ve izinli alıcılar üzerinde çalışmaya devam eder.
- Kitle kuralı ve tablo şeması değişmez. Model yalnız önerir; onaylanan `channels` gönderim kapsamını belirler.

## Etkin dilim: Alan bazlı onay hatası

- Uzunluk, ad yer tutucusu veya boş/geçersiz metin hatasında ilgili dil, varyant ve alanı belirt; alıcı veya metin değerini hata yanıtına taşıma. Yapısal hatalar genel kalır.
- Kontrol ve onay ekranı ilgili editörü açar, alanın altında Türkçe açıklamayı gösterir ve odağı alana taşır. Hatalı istek onay kaydı üretmez.

## Çekirdek gereksinimler

- Pazarlamacı taslağı önizleyebilir, düzenleyebilir ve onaylayabilir.
- Açık onay olmadan gönderim yapma. Son düzenlemeleri doğrula ve onaylanan sürümü gönder.

## İlk dilim: Taslağı düzenle, önizle ve onayla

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
