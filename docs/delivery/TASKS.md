# Gönderim görevleri

## Etkin görev

- [ ] Her sağlayıcı denemesi öncesinde kanal uygunluğunu yeniden denetle. [Kabul ölçütleri](SPEC.md#gönderim-dilimi-denemeden-önce-kanal-iznini-denetle) · [TDD planı](PLAN.md#etkin-dilim-denemeden-önce-kanal-iznini-denetle).

## Sıradaki

- [ ] `429` sonrasında işçi sonucu yazamadan kapanırsa sağlayıcının istediği beklemeyi koru. [Kapanış kanıtı](../handoff/PLAN.md#teslim-öncesi-açıkları-kapatma-sırası).

## Tamamlananlar

- [x] Gönderim hatalarını, ölçümleri ve sağlık uç noktalarını doğrula. [Takip doğrulaması](../tracking/PLAN.md).

- [x] Kanal başına hız sınırını, sınırlı yeniden denemeyi ve tekilleştirmeyi sağlayıcı hatası, gecikme, `429` ve kaybolan yanıtla doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-hız-sınırı-ve-güvenli-yeniden-deneme).

- [x] Onayları, gönderim işlerini ve durumlarını PostgreSQL’de kalıcı tut. [Doğrulama kaydı](PLAN.md#kalıcılık-doğrulaması).

- [x] Onaylı kopyayı kanal izinleriyle kuyruğa al, sahte sağlayıcıya asenkron ilet ve temel durumu klavyeyle izle. [Doğrulama kaydı](PLAN.md#doğrulama).
