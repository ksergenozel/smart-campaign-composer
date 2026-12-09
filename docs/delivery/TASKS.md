# Gönderim görevleri

## Etkin görev

- [ ] Toparlanmayı ve gönderimi advisory lock sahibine sınırla. [Plan](PLAN.md#gönderim-işçisi-sahipliği).

## Tamamlananlar

- [x] Sağlayıcı idempotency kaydını uygulama makbuzundan ayır. [Doğrulama](PLAN.md#sağlayıcı-idempotency-sınırı).

- [x] Varsayılan mock’ta düşük oranlı hata üret ve `none` ile hatasız çalıştır. [Doğrulama](PLAN.md#varsayılan-mockta-düşük-oranlı-hata).

- [x] Kanal başına sınırlı paralel gönderimi güvenlik regresyonları ve Compose ölçümüyle doğrula. [Kanıt](PLAN.md#kanal-başına-sınırlı-paralel-gönderim).

- [x] `429` sonrasında yalnız etkilenen kanalı `Retry-After` boyunca beklet ve yeniden başlatmada süreyi koru. [Doğrulama](PLAN.md#kanal-bazlı-429-beklemesi).

- [x] Gerçek API süreci planlanan anda kapalıyken zamanlanmış gönderimin kurtarıldığını doğrula. [Kanıt](PLAN.md#plan-saati-api-kapalıyken-geçerse).

- [x] İsteğe bağlı karma mock senaryosu. [Doğrulama](PLAN.md#karma-mock-senaryosu).

- [x] Kök tekilleştirme özetinde geçici ve kalıcı ret davranışını açıkla. [Doğrulama](PLAN.md#belge-düzeltmesi-tekilleştirme-ve-ret).

- [x] Tek seferlik UTC gönderimini mevcut PostgreSQL kuyruğuna ekle ve klavyeyle doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-tek-seferlik-zamanlanmış-gönderim).

- [x] `429` sonrasında işçi sonucu yazamadan kapanırsa sağlayıcının istediği beklemeyi koru. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-kapanmada-429-beklemesini-koru).

- [x] Her sağlayıcı denemesi öncesinde kanal uygunluğunu yeniden denetle. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-denemeden-önce-kanal-iznini-denetle).

- [x] Gönderim hatalarını, ölçümleri ve sağlık uç noktalarını doğrula. [Takip doğrulaması](../tracking/PLAN.md).

- [x] Kanal başına hız sınırını, sınırlı yeniden denemeyi ve tekilleştirmeyi sağlayıcı hatası, gecikme, `429` ve kaybolan yanıtla doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-hız-sınırı-ve-güvenli-yeniden-deneme).

- [x] Onayları, gönderim işlerini ve durumlarını PostgreSQL’de kalıcı tut. [Doğrulama kaydı](PLAN.md#kalıcılık-doğrulaması).

- [x] Onaylı kopyayı kanal izinleriyle kuyruğa al, sahte sağlayıcıya asenkron ilet ve temel durumu klavyeyle izle. [Doğrulama kaydı](PLAN.md#doğrulama).
