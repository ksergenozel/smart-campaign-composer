# Gönderim kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## İlk sahte gönderimi süreç içi kuyrukla çalıştır

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Mevcut Go servisinde bir işçi ve bellekte kuyruk kullan. Onay, alıcı seçimi ve iş oluşturma sunucuda kalır. Vue başlatma sırasında yalnızca onay kimliğini gönderir, ardından gönderim durumunu sorgular. Örnek kampanya yeni servis, paket veya anahtar gerektirmeden baştan sona çalışır. Yeniden başlatma bekleyen işleri ve durumu siler.

**Alternatif ve bedeli:** Bu dilimde kalıcı veritabanı kuyruğu kurmak yeniden başlatmaya dayanıklılık sağlar, ancak şema ve işçi kurtarma kurallarını ilk demoya ekler. Kalıcılığı, tekrar deneme ve sağlayıcı tekilleştirmesiyle birlikte sonraki çekirdek güvenilirlik diliminde ele al.
