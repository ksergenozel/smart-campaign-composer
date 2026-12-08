# Altyapı görevleri

## Etkin görev

- [ ] `make test` yanında yalnız Docker Compose ile aynı anahtarsız testleri çalıştırma yolunu doğrula. [Kabul ölçütleri](SPEC.md#altyapı-dilimi-testleri-yalnız-docker-compose-ile-çalıştır) · [TDD planı](PLAN.md#etkin-dilim-testleri-yalnız-docker-compose-ile-çalıştır).

## Tamamlananlar

- [x] Arayüz ve sunucu için Docker tabanlı biçim, lint ve tip kontrolleri ekle. `make check` geçti; Vue şablon tipi, lint ve biçim hataları geçici kaynakla ayrıca doğrulandı. Bkz. [Kod kontrolleri](../../README.md#kod-kontrolleri).

- [x] Compose ile API anahtarı olmadan başlat, Vue ekranından doğrulanmış taslak oluştur ve Docker testlerini çalıştır. [Doğrulama](PLAN.md#doğrulama): `make test`, Compose ve Chromium üzerinden başarılı taslak, boş istek ve API reddi kontrol edildi.

- [x] API anahtarı gerektirmeyen ilk dilimin teknoloji seçimini yap ve belgele. Bkz. [Kararlar](DECISIONS.md).
