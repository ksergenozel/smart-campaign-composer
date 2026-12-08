# Gönderim görevleri

## Etkin görev

- [ ] [Bonus sırasına](../handoff/PLAN.md#bonus-sırası) göre tek seferlik zamanlanmış gönderimi doğrula. [Kabul ölçütleri](SPEC.md#bonus-tek-seferlik-zamanlanmış-gönderim) · [TDD planı](PLAN.md#etkin-dilim-tek-seferlik-zamanlanmış-gönderim).

## Tamamlananlar

- [x] `429` sonrasında işçi sonucu yazamadan kapanırsa sağlayıcının istediği beklemeyi koru. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-kapanmada-429-beklemesini-koru).

- [x] Her sağlayıcı denemesi öncesinde kanal uygunluğunu yeniden denetle. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-denemeden-önce-kanal-iznini-denetle).

- [x] Gönderim hatalarını, ölçümleri ve sağlık uç noktalarını doğrula. [Takip doğrulaması](../tracking/PLAN.md).

- [x] Kanal başına hız sınırını, sınırlı yeniden denemeyi ve tekilleştirmeyi sağlayıcı hatası, gecikme, `429` ve kaybolan yanıtla doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-hız-sınırı-ve-güvenli-yeniden-deneme).

- [x] Onayları, gönderim işlerini ve durumlarını PostgreSQL’de kalıcı tut. [Doğrulama kaydı](PLAN.md#kalıcılık-doğrulaması).

- [x] Onaylı kopyayı kanal izinleriyle kuyruğa al, sahte sağlayıcıya asenkron ilet ve temel durumu klavyeyle izle. [Doğrulama kaydı](PLAN.md#doğrulama).
