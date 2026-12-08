# Altyapı planı

**Durum:** Uygulandı ve Docker ile tarayıcıda doğrulandı. Bkz. [tamamlanan görevler](TASKS.md), [kabul ölçütleri](SPEC.md) ve [altyapı kararları](DECISIONS.md).

**Hedef:** Tek komutla açılan Vue ekranından kampanya isteği gönder ve API anahtarı olmadan doğrulanmış SMS ve e-posta taslağını gör.

**Yaklaşım:** Bir Go API servisi çalıştır. Nginx, derlenmiş Vue dosyalarını sunsun ve `/api/` isteklerini Go servisine iletsin. İlk dilim için Go standart kütüphanesi ve Vue + TypeScript + Vite öneriliyor. Onaylanan sürümler: Go 1.27, Node 24, Vue 3.5.47, Vite 8.4.1, Vue eklentisi 6.1.1, TypeScript 6.0.3 ve Nginx `stable-alpine`. Ek HTTP, yönlendirme, durum yönetimi veya UI kütüphanesi yok.

## Değişecek dosyalar

- Kök: `compose.yaml`, `Makefile`, `README.md`, `.gitignore`, `.env.example`. Gerçek `.env` yerelde isteğe bağlıdır ve Git’e girmez. İlk dilimde ayrı `compose.test.yaml` yok; `make test` için aynı `backend/Dockerfile` içindeki test hedefi yeterli. Ayrı test topolojisi gerekirse ekle.
- Go: `backend/go.mod`, `backend/Dockerfile`, `backend/cmd/api/main.go` ve `backend/internal/draft/` altında taslak davranışı ve yanındaki `_test.go` dosyaları. `main.go` sunucuyu ve bağımlılıkları bağlar. `go.sum` yalnızca Go araçları üretirse eklenir. Model değerlendirme örnekleri gerektiğinde ilgili paketin `testdata/` dizinine koy; şimdilik ayrı `eval/` yok. Bu düzen, [resmî Go sunucu rehberindeki](https://go.dev/doc/modules/layout#server-project) `cmd/` ve `internal/` önerisini izler. [Russ Cox’un uyarısına](https://github.com/golang-standards/project-layout/issues/117) uygun olarak bunu zorunlu bir standart sayma; `pkg/` ve boş katmanlar ekleme.
- Vue: `frontend/` altında derleme dosyaları, `Dockerfile`, Nginx yapılandırması ve `src/` altında `App.vue`, `main.ts`, `api/`, `styles/tokens.css`. Taslak formu ve sonucu ilk ekranda kalır. `components/` ve `views/` gerçek ayrım oluşunca, `router/` ikinci gezinilebilir ekran gerekince eklenir.

## Kırmızı

- Go HTTP testlerinde `POST /api/drafts` için geçerli istekten SMS, e-posta konusu ve gövdesi dönmesini bekle. Boş istek model çağrısı yapmadan `400` dönmeli. Geçersiz JSON, eksik taslak alanı veya 160/80 sınırını aşan model çıktısı kullanılabilir taslak üretmemeli (`502`).
- Önce testleri yaz, Docker’daki Go test ortamında çalıştır ve taslak davranışı henüz olmadığı için başarısız olduklarını doğrula. Sağlayıcı sınırı dışındaki uygulama davranışlarını gerçek kodla test et.

## Yeşil

- İstek ve model çıktısı doğrulamasını, deterministik sahte sağlayıcıyı ve API’yi ekle. Aynı testleri yeşile getir.
- Vue ekranını bağla. Başarılı yanıtta üç alanı göster; hatada kullanılabilir taslak gösterme. Vue’yu Docker içinde derleyip Nginx üzerinden sun.

## Doğrulama

- `make test`: Gerçek API anahtarı ve yerel Go/Node gerektirmeden testler geçmeli.
- `docker compose up --build`: Temiz bir kopyada Vue ekranı açılmalı. [Örnek istek](../CASE.md) gönderildiğinde tarayıcıda üç taslak alanı görünmeli. Boş istek ve API hatasında kullanılabilir taslak gösterilmemeli.
- Kurulum ve bu dilimin sınırlamalarını `README.md` dosyasına yaz; yalnızca doğrulanan görevi kapat.

Veritabanı kararı, şema geçişleri ve tekrar çalıştırılabilir başlangıç verisi kitle diliminde ele alınır ve teslimde aynı `docker compose up` akışından çalışır. Gerçek Claude entegrasyonu ayrı çekirdek dilimdir: anahtar yoksa sahte sağlayıcı, varsa Claude. Testler her zaman sahte sağlayıcıyla çalışır. Bonuslar çekirdek akış doğrulanana kadar bekler.
