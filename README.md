# Smart Campaign Composer

Kampanya isteğinden hedef kitleye, akan taslağa, açık onaya ve sahte gönderime klavyeyle ilerleyebildiğin demo. Gerçek mesaj göndermez.

## Çalıştırma

Docker ve Docker Compose gerekir. Proje kökünde:

```sh
docker compose up
```

[http://localhost:8080](http://localhost:8080) adresini aç. [Örnek kampanya isteğini](docs/CASE.md) yaz, `Tab` ile **Kitleyi bul** düğmesine geç ve `Enter` ile gönder. Arayüz segmenti ve eşleşen iki kişiyi gösterir. `Tab` ve `Enter` ile **İçeriği oluştur** düğmesini etkinleştir; SMS, e-posta konusu ve gövdesi parça parça görünür. Taslak doğrulanınca **Önizlemeye geç**. Kitleyi kontrol et, SMS ve e-postayı düzenle ve **Onayla** düğmesini açıkça etkinleştir. Ardından **Gönderimi başlat** düğmesini etkinleştir. Gönderim ekranında bir SMS ve bir e-posta işinin kuyruktan gönderildi durumuna geçtiğini gör. **Geri** önceki adıma döndürür; başlayan işleri durdurmaz. Go, Node veya API anahtarı kurman gerekmez.

Durdurmak için `docker compose down` çalıştır.

## Test

```sh
make test
```

`make` yoksa Docker ile aynı testleri çalıştır:

```sh
docker build --target test --tag smart-campaign-composer-test backend
docker run --rm smart-campaign-composer-test
```

## Kod kontrolleri

Aşağıdaki komutlar Go veya Node kurmadan Docker içinde çalışır:

| Komut | Arayüz | Sunucu |
| --- | --- | --- |
| `make lint` | Vue ve TypeScript için ESLint; uyarılar hata sayılır | `go vet` |
| `make format-check` | Prettier ile biçimi kontrol eder | `gofmt` ile biçimi kontrol eder |
| `make format` | Prettier kaynak dosyalarını biçimlendirir | `gofmt` kaynak dosyalarını biçimlendirir |
| `make typecheck` | `vue-tsc` ile Vue şablonlarını ve TypeScript’i denetler | `go build ./...` ile tüm paketleri derler |
| `make check` | Biçim, lint ve tip denetimini çalıştırır | Biçim, lint, derleme ve testleri çalıştırır |

## Mimari

Nginx, derlenmiş Vue arayüzünü sunar ve `/api/` isteklerini Go servisine iletir. Go servisi girdiyi ve model çıktısını doğrular. Taslak parçaları tek HTTP yanıtında satır satır JSON olarak akar. Sunucu, SMS için 160 ve e-posta konusu için 80 karakter sınırını kontrol ettikten sonra tamamlanma olayı gönderir. Gönderim işçisi onaylı metni kullanır, kanal izinlerini uygular ve işleri sahte sağlayıcıya iletir. Arayüz durum sayaçlarını sunucudan alır. Bkz. [altyapı kararları](docs/infra/DECISIONS.md) ve [gönderim kararları](docs/delivery/DECISIONS.md).

## Bilinen sınırlamalar

- Sahte dil modeli sabit segment ve taslak üretir. Sunucu beş sahte kaydı filtreler ve gönderimde kanal izinlerini uygular. Kalıcı başlangıç verisi, önizlemede kanal bazında kişi sayısı ve gerçek Claude bağlantısı sonraki dilimlere aittir.
- Onaylar, kuyruk ve gönderim durumları bellekte saklanır; yeniden başlatınca silinir. Aynı onayla yeniden başlatma yeni iş açmaz. Kalıcı kuyruk, kanal hız sınırı, yeniden deneme ve denemeler arası tekilleştirme henüz yok. Kişiselleştirme, ölçüm ve sağlık uç noktaları da sonraki çekirdek işlerdir.
