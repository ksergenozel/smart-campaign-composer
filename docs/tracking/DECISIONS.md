# Takip kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Ölçümü kalıcı gönderim işlerinden çıkar

**Durum:** Temel yaklaşım kabul edildi. [Takip kabul ölçütleri](SPEC.md#takip-dilimi-sağlık-ölçüm-ve-yeniden-deneme). JSON biçiminin ve ortak sorgunun ayrıntıları [uygulama planında](PLAN.md).

**Seçim ve gerekçe:** Sağlık kontrolü Go’nun PostgreSQL erişimini ölçer. Ölçüm uç noktası mevcut iş durumlarını ve saklanan deneme sayısını kullanır. Tek veri kaynağıyla uygulama yeniden başlatıldığında toplamlar korunur. Servis bağlantı hatasını sıfır iş gibi göstermez.

**Alternatif ve bedeli:** Bellek sayaçları daha ucuz okunur, ancak yeniden başlatmada sıfırlanır ve veritabanıyla ayrışabilir. Prometheus metin biçimi hazır toplayıcılara uyum sağlar; case bir toplayıcı istemediği için demo önce doğrudan okunabilir JSON sunar. Ayrı izleme altyapısı zaman serileri ve uyarılar sağlar; bu demo için yeni servis ve bakım yükü getirir.
