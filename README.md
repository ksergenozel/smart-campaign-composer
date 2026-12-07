# Smart Campaign Composer

Kampanya isteğinden SMS ve e-posta taslağı üreten ilk demo. Gerçek mesaj göndermez.

## Çalıştırma

Docker ve Docker Compose gerekir. Proje kökünde:

```sh
docker compose up
```

[http://localhost:8080](http://localhost:8080) adresini aç. [Örnek kampanya isteğini](docs/CASE.md) gir ve **Taslak oluştur** düğmesine bas. SMS, e-posta konusu ve gövdesi ekranda görünür. Go, Node veya API anahtarı kurman gerekmez.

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

## Mimari

Nginx, derlenmiş Vue arayüzünü sunar ve `/api/` isteklerini Go servisine iletir. Go servisi girdiyi ve sahte dil modelinin JSON çıktısını doğrular. SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir. [Altyapı kararları](docs/infra/DECISIONS.md) seçimlerin gerekçelerini içerir.

## Bilinen sınırlamalar

- Sahte dil modeli her geçerli kampanya isteğinde aynı örnek taslağı döndürür. `.env.example` ilerideki Claude bağlantısı içindir; bu dilim anahtarı kullanmaz.
- Kitle ve başlangıç verisi, içerik akışı, kişiselleştirme, düzenleme ve onay, gönderim kuyruğu, sahte gönderim sağlayıcısı ve canlı takip henüz yok. Ölçüm ve sağlık kontrolü uç noktaları da sonraki çekirdek işlerde eklenir.
