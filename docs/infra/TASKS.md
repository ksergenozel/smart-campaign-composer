# Altyapı görevleri

## Tamamlananlar

- [x] CI’daki Go kontrolleri için aynı iş içinde paylaşılan derleme önbelleğini yerelde doğrula. [Ölçütler](SPEC.md#go-derleme-önbelleğini-paylaş) · [Süre karşılaştırması](PLAN.md#go-derleme-önbelleğini-paylaş).

- [x] Uzak depoda anahtarsız `make check` çalıştı. [Başarılı GitHub Actions koşusu](https://github.com/ksergenozel/smart-campaign-composer/actions/runs/48365572669) (`a99e1f1`). [CI ile hız ölçümünün ayrımı](../delivery/PLAN.md#ci-güvenilirlik-testi-ve-hız-provası).

- [x] Kampanya kartları, Claude rozeti, dil sayaçları ve yerel zaman seçiciyi düzenle. [Doğrulama](PLAN.md#kampanya-ekranlarını-sadeleştir).

- [x] API ve işçiyi SIGINT/SIGTERM ile kontrollü kapat. [Doğrulama](PLAN.md#kontrollü-api-kapanması).

- [x] API olaylarını ve Claude çağrı sonuçlarını kişisel veri olmadan JSON olarak kaydet. [Doğrulama](PLAN.md#yapılandırılmış-api-logları).

- [x] Vitest ve Go süitlerini `make test` altında çalıştır. [Doğrulama](PLAN.md#ana-test-komutunda-iki-süit).

- [x] NDJSON ve kayıt kuyruğu sınırlarını Docker’da test et. [Doğrulama](PLAN.md#ön-yüz-sınır-testleri).

- [x] Kampanya çalışma alanı: kalıcı taslak, beş adım, kullanılabilir demo ve kişiselleştirme editörü. [Doğrulama kaydı](CAMPAIGN-WORKSPACE.md#doğrulama-kaydı).
- [x] GitHub Actions workflow’unu ekle ve anahtarsız kontrol komutunu yerelde doğrula. [Doğrulama kaydı](PLAN.md#github-actions-yerel-doğrulaması).

- [x] `make test` yanında yalnız Docker Compose ile aynı anahtarsız testleri çalıştırma yolunu doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-testleri-yalnız-docker-compose-ile-çalıştır).

- [x] Arayüz ve sunucu için Docker tabanlı biçim, lint ve tip kontrolleri ekle. `make check` geçti; Vue şablon tipi, lint ve biçim hataları geçici kaynakla ayrıca doğrulandı. Bkz. [Kod kontrolleri](../../README.md#kod-kontrolleri).

- [x] Compose ile API anahtarı olmadan başlat, Vue ekranından doğrulanmış taslak oluştur ve Docker testlerini çalıştır. [Doğrulama](PLAN.md#doğrulama): `make test`, Compose ve Chromium üzerinden başarılı taslak, boş istek ve API reddi kontrol edildi.

- [x] API anahtarı gerektirmeyen ilk dilimin teknoloji seçimini yap ve belgele. Bkz. [Kararlar](DECISIONS.md).
