# Kitle uygulama planı

**Hedef:** Kampanya isteğinden doğrulanmış kitle önizlemesine klavyeyle geç, geri dön ve hata halinde yeniden dene.

**Yaklaşım:** Go, mevcut sahte model sınırında segment üretir ve yalnızca desteklenen kuralı doğrulayıp sahte kullanıcı verisi üzerinde uygular. Vue, ilk iki adımı mevcut sayfada gösterir. Yeni servis veya paket eklenmez.

**Görev ve kapsam:** [Görevler](TASKS.md) · [Onaylanan gereksinimler](SPEC.md)

## Değişecek dosyalar

- `backend/internal/audience/`: Segment doğrulaması, test verisi, eşleşme sayımı, HTTP işleyicisi ve yanlarındaki Go testleri. `backend/cmd/api/main.go`, yeni uç noktayı mevcut taslak API’siyle birlikte sunar.
- `frontend/src/App.vue` ve `frontend/src/api/audience.ts`: Kampanya isteği ve kitle adımları, istek durumu ve klavye odağı. Gerekirse görünür odak için `frontend/src/styles/tokens.css`.
- `README.md`: Demo adımları ve bu dilimde kalan sınırlar.

## Kırmızı

- [x] `POST /api/audience/preview` sözleşmesini Go HTTP testlerinde tanımla. İstek `{ "brief": "…" }`; başarı yanıtı `segment` ve `match_count` içerir. Segment `city` ve `lookback_days` alanlarıyla, o şehirde belirtilen süre içinde sepetine ürün eklemiş ama aynı süre içinde satın almamış kişileri tarif eder. Test saati sabitken biri tam zaman sınırında olan iki uygun kayıt için `2`; başka şehir, süre dışında kalan sepet ve süre içinde satın alma eşleşmez. Uygun kayıt yoksa `200` ve `0` bekle.
- [x] Boş istek için `400`; sahte sağlayıcıdan bozuk JSON, desteklenmeyen alan veya geçersiz süre geldiğinde `502` bekle. Hata yanıtı eşleşme sayısı içermemeli. `make test` çalıştır ve testlerin yeni davranış henüz olmadığı için başarısız olduğunu doğrula.
- [x] Mevcut demo üzerinde tarayıcı kontrolünü kırmızı çalıştır: klavyeyle **Kitleyi bul** düğmesine ulaş ve kitle adımına geç. Düğme ve adım henüz olmadığı için senaryo başarısız olmalı.

## Yeşil

- [x] Desteklenen ilk kuralı doğrula ve bellekteki deterministik sahte kullanıcı verisi üzerinde say. Ölçülen zaman aralığı başlangıç ve bitişi kapsar; gelecekteki kayıtlar sayılmaz. Sağlayıcı çıktısından sorgu veya ifade çalıştırma. Bu ilk dilimde örnek isteğe sabit segment dönen sahte model yeterli; farklı segmentleri gerçek modelden çıkarma ve kalıcı başlangıç verisi sonraki çekirdek işlerdir.
- [x] Vue’da kitle adımına geçince başlığa, **Geri** ile dönünce metin alanına odaklan. Girdi korunur; değişiklik önceki sonucu geçersiz kılar. İstek başarısızsa aynı adımda hata göster ve yeniden denemeye izin ver. Taslak API’si yerinde kalır, içerik adımı bu dilimde bağlanmaz.

## Doğrulama

- [x] `make test` ile Docker’da tüm Go testlerini çalıştır. Doğrulama ve sayım mantığı gerçek kodla, model çıktısı sağlayıcı sınırında test edilir.
- [x] `docker compose up --build` ile yalnızca bu projeyi çalıştır. Tarayıcıda fare kullanmadan örnek isteği gönder; segmenti, sayıyı ve başlık odağını gör. Geri dön, metni düzenle ve yeniden gönder. Boş istekte ve gerçek API hatasında aynı adımda kalındığını, metnin korunduğunu ve tekrar denemenin çalıştığını kontrol et. `Tab`, `Shift+Tab`, görünür odak ve metin alanında `Enter` ile yeni satırı da doğrula.
- [x] README’yi güncelle. Sonuçları kaydetmeden görevi kapatma. Yalnızca bu dilime ait dosyaları commit et.

**Sonuç:** Docker’da `make test` geçti. Compose, API ve Vue derlemesini tamamladı. Docker Chromium ile klavye odağı, satır sonu, sonuç sayısı, geri dönüş, gerçek HTTP `400` sonrası girdiyi koruma ve yeniden deneme doğrulandı.
