# Smart Campaign Composer

Kampanya isteğinden hedef kitle önizlemesine klavyeyle ilerleyebildiğin demo. Gerçek mesaj göndermez.

## Çalıştırma

Docker ve Docker Compose gerekir. Proje kökünde:

```sh
docker compose up
```

[http://localhost:8080](http://localhost:8080) adresini aç. [Örnek kampanya isteğini](docs/CASE.md) yaz, `Tab` ile **Kitleyi bul** düğmesine geç ve `Enter` ile gönder. Arayüz segmenti ve eşleşen iki kişiyi gösterir. `Tab` ve `Enter` ile **Geri** dediğinde yazdığın istek korunur. Go, Node veya API anahtarı kurman gerekmez.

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

- Sahte dil modeli her geçerli isteğe aynı örnek segmenti döndürür. Sayaç beş sahte kaydı gerçekten filtreler. Kalıcı başlangıç verisi ve kanal uygunluğu sonraki dilimlere aittir. `.env.example` ilerideki Claude bağlantısı içindir.
- SMS ve e-posta taslak API’si çalışır; içerik adımı henüz kitle akışına bağlı değil. İçerik akışı, kişiselleştirme, düzenleme ve onay, gönderim kuyruğu, sahte gönderim sağlayıcısı ve canlı takip henüz yok. Ölçüm ve sağlık kontrolü uç noktaları da sonraki çekirdek işlerde eklenir.
