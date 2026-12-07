# Gönderim görevleri

## Etkin görev

- [ ] Onayları, gönderim işlerini ve durumlarını PostgreSQL’de kalıcı tut. [Kabul ölçütleri](SPEC.md#kalıcılık-dilimi-onaylar-ve-gönderim). [Onaylanan veri modeli](DECISIONS.md#onay-gönderim-ve-işi-ayrı-kaydet).

## Sıradaki

- [ ] Kanal başına hız sınırını, sınırlı yeniden denemeyi ve denemeler arası tekilleştirmeyi sağlayıcı hatası, gecikme ve `429` ile doğrula.

## Tamamlananlar

- [x] Onaylı kopyayı kanal izinleriyle kuyruğa al, sahte sağlayıcıya asenkron ilet ve temel durumu klavyeyle izle. [Doğrulama kaydı](PLAN.md#doğrulama).
