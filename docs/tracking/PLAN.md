# Takip planı

**Hedef:** [Onaylanan takip dilimini](SPEC.md#takip-dilimi-sağlık-ölçüm-ve-yeniden-deneme) mevcut Go API, PostgreSQL ve Vue üzerinde tamamla.

**Yaklaşım:** Sağlık kontrolü PostgreSQL’e bakar. Ölçüm ve tek gönderim durumu, aynı SQL sayaçlarını kullanır. Tarayıcı mevcut kısa aralıklı sorgulamayı sürdürür. Yeni paket, migration, servis veya Claude çağrısı yok.

## İşçi heartbeat’i

- [x] **Kırmızı:** PostgreSQL açıkken taze ve eski heartbeat ile `/api/health` ve gönderim GET’ini sına; bir kanal taze kalırken diğerinin eskimesi de `worker_stalled` dönsün. Boş kuyrukta iki değerin Run başlangıcında ve sonra ilerlediğini doğrula. Mevcut PostgreSQL kesinti testi `unavailable` dönmeye devam etsin.
- [x] **Yeşil:** `delivery.Handler` iki atomik kanal saati tutar. `Run` başlangıç saatlerini, dispatcher’lar kendi döngü saatini yazar. `tracking.go` ve `handler.go` ortak sağlık hesabını kullanır. `frontend/src/api/delivery.ts` ve `DeliveryStep.vue` bekleyen iş için canlı uyarıyı gösterir; tekrar sorgulamayı kesmez.
- [x] **Doğrulama:** Eski kod, eski heartbeat ile `200` döndürdü ve GET alanı eksikti. Yeşilde PostgreSQL regresyonları ve anahtarsız `make check` geçti. İzole Chromium/Compose provasındaki geçici kullanıcı tablosu kilidi dispatcher’ları durdurdu; sağlık `503 worker_stalled` döndü ve uyarı göründü. Kilit bırakılınca uyarı temizlendi ve 44 iş tamamlandı. 8080 demosu değişmedi.

### 1. Sağlık ve ortak kuyruk sayaçları

- [x] **Kırmızı:** `backend/internal/delivery/tracking_test.go` içinde `TestHealthTracksDatabaseAvailability` ve `TestMetricsCountPersistedJobs` yaz. Gerçek PostgreSQL ile sağlık `200`, erişilemeyen bağlantıda süre sınırlı `503`. Metrikler boş şemada iki kanal için sıfır verir; karışık iş durumlarında her iş tek sayaçta yer alır. Kanal başına toplam deneme doğru hesaplanır. Yeni handler aynı değerleri okur. Depolama hatası `503` verir, sayaç veya ham hata dönmez. `make test` uç noktalar yokken beklenen `404` ile kırmızı olmalı.
- [x] **Yeşil:** `backend/internal/delivery/handler.go` içindeki `Register` yoluna `GET /api/health` ve `GET /api/metrics` ekle; `tracking.go` içinde işle. Sağlıkta `db.PingContext`, her iki uç noktada bir saniyelik süre sınırı, genel JSON hata ve `Cache-Control: no-store` kullan. Sağlık yanıtı `{"status":"ok"}` veya `{"status":"unavailable"}`. Ölçüm yanıtı `sms` ve `email` nesneleri taşır. Nginx’in mevcut `/api/` yönlendirmesini kullan, yeni rota kuralı ekleme.
- [x] **Yeşil:** `store.go` ve `tracking.go` ortak SQL sayaç seçimini kullansın. `queued`: `status='queued' AND attempts=0`; `retrying`: `status='queued' AND attempts>0` (süresi gelmiş olsa da başlayana kadar); `processing`, `sent`, `failed`, `uncertain`, `skipped`: saklanan durum. `reserved_attempts`: `COALESCE(sum(attempts),0)`. Ölçüm bütün işler üzerinde kanal başına, `readStatus` yalnız istenen gönderimde sayar. `readStatus` bilinmeyen kimlik için `404`, boş gönderim için sıfır üretmeye devam eder. Başlatma yanıtı yeni sayaç biçimini kullanır. 1–3 deneme bütçesi, hız sınırı ve işçi davranışı değişmez.
- [x] **Doğrula:** `backend/internal/delivery` testlerinde sonuçlanana kadar `queued + processing + retrying` toplamını kullan ve eski belirsiz işleri `uncertain` olarak doğrula. Sahte sağlayıcının gecikmeli çağrı, geçici hata, başarı ve kalıcı ret yollarında aynı gönderimin canlı API sayaçlarını kontrol et. PostgreSQL kesinti ve geri gelişi ayrı Compose projesinde doğrulanacak. `make test` yeşil olmalı.

### 2. Canlı takip ve kullanım kanıtı

- [x] **Kırmızı:** Docker Chromium’da ayrı, anahtarsız Compose projesinde klavyeyle gönderim adımına ilerle. Çalışan işte **İşleniyor** sayacı ve durum kesintisinde **Durumu tekrar al** eylemi görünmeli; mevcut arayüz bu ölçütü karşılamaz. Postgres durduğunda sağlık ve ölçüm `503` döner. Tarayıcı son bilinen sayaçları korur.
- [x] **Yeşil:** `frontend/src/api/delivery.ts` ve `frontend/src/components/DeliveryStep.vue` yeni sayaçları kullanır. İşlemde ve otomatik tekrar bekleyen işleri ayrı göster; `uncertain` için ayrı satır kullan. Bekleyen toplamı sıfırsa sorguyu durdur. Ağ hatasında son değerleri güncellenmemiş olarak belirt; **Durumu tekrar al** yalnız aynı kimlik için GET yapar. Bir sorgu sürüyorsa ikincisini başlatma; geri dönüşte zamanlayıcıyı ve isteği iptal et.
- [x] **Doğrula:** `ANTHROPIC_API_KEY= make check` çalıştır. Port yayımlamayan ayrı Compose projesinde `/api/health` ve `/api/metrics` uç noktalarını Nginx üzerinden kontrol et. PostgreSQL’i durdurup yeniden başlat; aynı API süreç kimliğiyle `200` geri gelsin. Klavyeyle durum sorgusunu tekrar çalıştır, yeni gönderim açılmadığını ve terminal durumda sorgunun durduğunu doğrula. Yeniden deneme ve kalıcı hata senaryoları gerçek PostgreSQL ve sahte sağlayıcı kullanan Go testlerinde; tarayıcı kontrolü ağ cevabı değiştirilmeyen Compose projesinde çalışır. README’ye komutları, sayaç anlamlarını ve sınırları yaz. Sonucu bu dosyaya kaydet, görevi ve karar kaydını güncelle, sonra commit et.

### İnceleme odağı

- Boş kanal ve boş gönderimde sayaçlar sıfırdır; bilinmeyen gönderim `404`, erişilemeyen depolama `503` döndürür. İşi bitirmeyen geçici ret başarısız sayılmaz. Ayrılmış deneme kabul edilen mesaj değildir. Yeniden sorgula düğmesi yalnız durum okur.

**Doğrulama (bu dilimin kaydı):** Yeni Go testleri önce sağlık ve ölçüm uç noktalarında `404`, gönderim durumunda eksik sayaçlar gördü. Uç noktalar eklendikten sonra `make test` ve anahtarsız `make check` geçti. Go testleri gerçek PostgreSQL üzerinde gecikmeli işlem, `429` sonrası bekleme, başarı, kalıcı ret ve yeniden başlatmada sayaçları doğruladı. Docker Chromium önce **İşleniyor** satırını bulamadı. Arayüz değişikliğinden sonra izole Compose projesinde PostgreSQL durduğunda sağlık ve ölçüm `503` döndü, tarayıcı son sayaçları korudu. PostgreSQL geri gelince API yeniden başlamadan sağlık `200` döndü. Klavyeyle aynı gönderimin durumu yeniden okundu; tek gönderim 12 sahte kabul kaydıyla tamamlandı ve sorgulama durdu.
