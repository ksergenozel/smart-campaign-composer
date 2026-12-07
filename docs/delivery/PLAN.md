# Gönderim uygulama planı

**Hedef:** Onaylı kampanyayı klavyeyle kuyruğa al ve sahte teslimat durumunu aynı ekranda izle.

[Görevler](TASKS.md) · [Onaylanan gereksinimler](SPEC.md) · [Kuyruk kararı](DECISIONS.md)

## Değişecek dosyalar

- `backend/internal/audience/`: `Segment.Matches(user User, now time.Time) bool` ile önizleme ve gönderimde aynı eşleşme kuralını kullan. Örnek veriyi ve sabit saati iki akış için tek yerde tut. Sahte kullanıcılara sabit kimlik, SMS izni ve e-posta izni ekle.
- `backend/internal/delivery/handler.go`, `handler_test.go` ve `mock.go`: Onay kaydını oku, işleri ve sayaçları oluştur, işçiyi çalıştır ve sahte sağlayıcıya ilet. `backend/cmd/api/main.go`: Onay işleyicisinin tek örneğini gönderimle paylaş ve rotaları bağla.
- `frontend/src/api/delivery.ts`, `frontend/src/App.vue`, `frontend/src/components/ApprovalStep.vue` ve `frontend/src/components/DeliveryStep.vue`: Başlatma ve durum sorgusu, klavye geçişi ve sayaçlar. `README.md`: Kurulum adımları ve sınırlar.

## Kırmızı

- [x] Gerçek HTTP işleyicilerinden iki onay al: aynı segment, farklı metin. İlk onay kimliğiyle gönderim başlat. Sağlayıcı çağrısını kanalla bekletirken HTTP yanıtı dönmeli: `202`, `queued: 2`, `sent: 0`, `failed: 0`. Biri yalnızca SMS, diğeri yalnızca e-posta iznine sahip iki eşleşen alıcı kullan; segment dışındaki izinli alıcıya ve izinsiz kanallara iş açılmamalı. Sağlayıcıya ikinci onayın değil, ilk onayın tam metni gitmeli.
- [x] Aynı onay için eşzamanlı ve tekrarlanan başlatmalar aynı gönderim kimliğini döndürür; sağlayıcı her iş için bir kez çağrılır. Eksik, bozuk veya fazladan alanlı istek `400`, bilinmeyen onay `404` döndürür ve iş açmaz. Sıfır uygun alıcıda bütün sayaçlar `0` kalır. Sağlayıcı bir işi reddederse o iş yalnızca `failed` sayılır. Bilinmeyen gönderim kimliğine durum sorgusu `404` döndürür. `make test` ile davranışların henüz bulunmadığını gör.
- [x] Mevcut demoda Docker Chromium ile klavyeden onaya ulaş. **Gönderimi başlat** henüz bulunmadığı için tarayıcı kontrolü başarısız olmalı.

## Yeşil

- [x] `POST /api/deliveries` yalnızca `{ "approval_id": "…" }` kabul eder. `GET /api/deliveries/{id}` ve başarılı başlatma aynı biçimi döndürür: `{ "delivery_id": "…", "queued": 2, "sent": 0, "failed": 0 }`. Gönderim kimliğini sunucu üretir; onay kimliğine göre tekilleştirme ve kuyruk ekleme aynı kilit altında yapılır. İşçi sağlayıcıyı kilit dışında çağırır; iş sonuçlanana kadar `queued` sayısına dahildir.
- [x] Sağlayıcı sınırı `func(context.Context, Message) error`. `Message`, sahte kullanıcı kimliğini, `sms`/`email` kanalını ve ilgili onaylı metni taşır. Demo sağlayıcısı kısa gecikmeyle başarı döndürür; ağ isteği yapmaz. Testlerde sağlayıcı sınırından gecikme ve hata verilir; seçim, kuyruk ve durum mantığı gerçek kodla doğrulanır.
- [x] Vue’da gönderim düğmesini yalnızca güncel onaydan sonra göster. Başlatma sürerken ikinci istek açma ve düzenlemeyi engelle; hata olursa metni ve onayı koru. Başarıda **Gönderim** başlığına odaklan. Durumu istekler üst üste binmeden düzenli sorgula; sayaçlar bittiğinde veya ekrandan çıkınca dur. Sorgu hatasında son durumu ve tekrar deneme seçeneğini göster. **Geri** önizlemeye döner; sunucudaki iş sürer ve aynı onayla tekrar açıldığında mevcut gönderim görünür.

## Doğrulama

- [x] `make check` Docker’da biçim, lint, tip denetimi ve Go testlerini geçirir. `docker compose -p scc-keyless up --build -d` ile demoyu derle ve başlat.
- [x] Docker Chromium’da fare kullanmadan örnek kampanyayı onayla ve gönderimi başlat. Başlıktaki odağı, canlı sayaç geçişini, iki sahte teslimatı ve geri dönüp aynı gönderimi yeniden açmayı doğrula. Onaysız veya değişmiş sürümde düğme görünmemeli. Ayrı bir geçici kurulumda API’yi onaydan sonra yeniden başlat; eski onay `404` döndürünce hata ve mevcut form ekranda kalmalı.
- [x] Sonuçları bu dosyaya kaydet, README’yi güncelle ve [görevi](TASKS.md) yalnızca kontroller geçerse kapat. Değişikliği `feat/delivery/queue-approved` dalına commit et.

**Kapsam:** Yeni bağımlılık veya Compose servisi yok. Onaylar, kuyruk ve durumlar yeniden başlatmada silinir. Kalıcılık, hız sınırı, yeniden deneme ve denemeler arası tekilleştirme sonraki çekirdek dilimlerdir.

**Sonuç:** Go testleri önce gönderim uç noktaları bulunmadığından `404` verdi; uygulamadan sonra geçti. Docker Chromium kontrolü önce gönderim düğmesi bulunmadığı için başarısız oldu. Uygulamadan sonra klavyeyle son adıma geçildi, sayaç `Kuyrukta: 2` durumundan `Gönderildi: 2` durumuna geldi, aynı onayla mevcut gönderim yeniden açıldı ve düzenlenen metin için yeniden onay gerekti. Dış port açmayan ayrı Compose kurulumunda sunucu onay sonrası yeniden başlatıldı; gerçek `404` yanıtında önizleme ve düzenlenen metin korundu. `make check` geçti.
