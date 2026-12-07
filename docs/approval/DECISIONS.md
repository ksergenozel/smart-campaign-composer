# Onay kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Onay anındaki kopyayı sunucuda kaydet

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Sunucu segmenti ve son metni tekrar doğrular, onaylanan kopyayı bellekte tutar ve bir onay kimliği döndürür. Sonraki düzenlemeler bu kaydı değiştiremez. Bu ilk dilim ayrı servis gerektirmez; uygulama yeniden başlarsa onaylar silinir.

**Alternatif ve bedeli:** İlk onay diliminde kalıcı veritabanı kullanmak yeniden başlatmada kayıtları korur, ancak şema ve kurulum işini bu dilime katar. Kalıcı saklama, gönderim kuyruğunun dayanıklılığıyla birlikte ele alınabilir.
