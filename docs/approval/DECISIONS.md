# Onay kararları

## Kanal seçimini onaylı içerikte sakla

**Durum:** Uygulandı. [Doğrulama](PLAN.md#kampanya-kanallarını-seç).

**Seçim ve gerekçe:** Claude’un `requested_channels` yanıtı, kitle ekranındaki seçim için öneridir. Segment ve SQL değişmez; anahtarsız mod öneri üretmez. Pazarlamacının seçimi `LocalizedContent.channels` alanında saklanır ve taslak, onay, dil yönlendirmesi, A/B ve kuyruk bu seçimi kullanır. Alanı olmayan kayıt iki kanalı korur. Açık `[]`, `null`, tanınmayan veya yinelenen kanal adı geçersizdir. Seçilmeyen alan boş bırakılabilir ve o kanala iş oluşturulmaz.

**Alternatif ve bedeli:** Kanalı segment koşuluna eklemek, kitle eşleşmesini içerik kararıyla karıştırır. Model önerisini otomatik onay saymak pazarlamacının kontrolünü kaldırır; bu nedenle öneri yalnız değiştirilebilir başlangıç seçimidir.

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Onay anındaki kopyayı sunucuda kaydet

**Durum:** Değişmez onay ilkesi geçerli. İlk bellekte saklama yaklaşımının yerini [PostgreSQL kaydı](../delivery/DECISIONS.md#onay-gönderim-ve-işi-ayrı-kaydet) aldı.

**Seçim ve gerekçe:** Sunucu segmenti ve son metni tekrar doğrular, onaylanan kopyayı bellekte tutar ve bir onay kimliği döndürür. Sonraki düzenlemeler bu kaydı değiştiremez. Bu ilk dilim ayrı servis gerektirmez; uygulama yeniden başlarsa onaylar silinir.

**Alternatif ve bedeli:** İlk onay diliminde kalıcı veritabanı kullanmak yeniden başlatmada kayıtları korur, ancak şema ve kurulum işini bu dilime katar. Kalıcı saklama, gönderim kuyruğunun dayanıklılığıyla birlikte ele alınabilir.
