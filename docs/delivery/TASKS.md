# Gönderim görevleri

## Etkin görev

- [ ] Kanal başına hız sınırını, sınırlı yeniden denemeyi ve tekilleştirmeyi sağlayıcı hatası, gecikme, `429` ve kaybolan yanıtla doğrula. [İncelenecek kabul ölçütleri](SPEC.md#güvenilirlik-dilimi-hız-sınırı-ve-güvenli-yeniden-deneme).

## Tamamlananlar

- [x] Onayları, gönderim işlerini ve durumlarını PostgreSQL’de kalıcı tut. [Doğrulama kaydı](PLAN.md#kalıcılık-doğrulaması).

- [x] Onaylı kopyayı kanal izinleriyle kuyruğa al, sahte sağlayıcıya asenkron ilet ve temel durumu klavyeyle izle. [Doğrulama kaydı](PLAN.md#doğrulama).
