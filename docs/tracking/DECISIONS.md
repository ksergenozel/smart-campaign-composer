# Takip kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Kanal döngülerinin canlılığını bellekte izle

**Durum:** Uygulandı. [Ölçütler](SPEC.md#etkin-dilim-işçi-heartbeati).

**Seçim ve gerekçe:** Her kanal kendi atomik heartbeat’ini günceller. Bir kanalın ilerlemesi diğerinin durmasını gizlemez. PostgreSQL kontrolü önceliklidir; bekleyen gönderim, heartbeat düzelene kadar canlı uyarı gösterir. API ve işçi aynı süreçte olduğu için yeni tablo gerekmez.

**Sınır:** Bu işçi döngüsü sinyalidir. Teslimat gecikmesi, sağlayıcı sağlığı veya süreçler arası sahiplik sinyali değildir.

## Ölçümü kalıcı gönderim işlerinden çıkar

**Durum:** Uygulandı. Bkz. [takip kabul ölçütleri](SPEC.md#takip-dilimi-sağlık-ölçüm-ve-yeniden-deneme) ve [doğrulama kaydı](PLAN.md).

**Seçim ve gerekçe:** Sağlık kontrolü Go’nun PostgreSQL erişimini ölçer. Ölçüm uç noktası mevcut iş durumlarını ve saklanan deneme sayısını kullanır. Tek veri kaynağıyla uygulama yeniden başlatıldığında toplamlar korunur. Servis bağlantı hatasını sıfır iş gibi göstermez.

**Alternatif ve bedeli:** Bellek sayaçları daha ucuz okunur, ancak yeniden başlatmada sıfırlanır ve veritabanıyla ayrışabilir. Prometheus metin biçimi hazır toplayıcılara uyum sağlar; case bir toplayıcı istemediği için demo önce doğrudan okunabilir JSON sunar. Ayrı izleme altyapısı zaman serileri ve uyarılar sağlar; bu demo için yeni servis ve bakım yükü getirir.
