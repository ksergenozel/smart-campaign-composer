# Teslim planı

## Temiz kopya provası

**Hedef:** [Teslim gereksinimlerini](SPEC.md) yerel kullanıcı ayarları veya API anahtarı olmadan doğrula. Mevcut demo veritabanına dokunma.

- [x] `master` (`ccba0ae`) dalını yeni bir dizine klonla. `.env`, yerel `node_modules` ve çalışma ağacı değişikliği olmadığını doğrula.
- [x] Ayrı Compose projesinde `docker compose up -d` çalıştır. `8080` mevcut demoda kullanıldığı için yalnızca host portunu kaldır; aynı Nginx, Go ve PostgreSQL servislerini kullan. Taze PostgreSQL’de 3.000 alıcıyı ve Go konteynerinin anahtarsız olduğunu doğrula.
- [x] Temiz kopyada `make test` çalıştır. Docker Chromium’da klavyeyle örnek brief → `2/1/1` kitle sayıları → akan taslak → kişiselleştirme → açık onay → canlı gönderim akışını doğrula. `/api/health` ve kanal bazında `/api/metrics` yanıtlarını kontrol et. Prova kaynaklarını kapat.

**Sonuç:** `make test` geçti. Onay tek başına iş açmadı. Açık başlatma sonrası PostgreSQL’de bir gönderim ve iki sahte kabul kaydı oluştu; ölçümler bir SMS ve bir e-posta gösterdi. Mevcut demo durdurulmadı ve Claude çağrısı yapılmadı.

## Son ürün kontrolü

**Hedef:** [Onaylı hata senaryosunu](SPEC.md#son-ürün-kontrolü) mevcut Go, PostgreSQL ve Vue demosunda yeniden üret. Yeni bağımlılık, servis, şema, API veya arayüz ekleme. Oturum kayıtlarına dokunma.

**Değişecek dosyalar:** `backend/internal/delivery/{mock,handler,worker}.go` ile ilgili Go testleri, `backend/cmd/api/main.go`, `compose.yaml` ve `README.md`. Alan belgeleri sonucu kaydeder.

### Kırmızı

- [ ] `TestMockDeliveryScenario` testinde gerçek PostgreSQL kuyruğundan bir SMS ve bir e-posta başlat. Boş ayarda iki kabul ve kanal başına bir deneme bekle. `retry-and-reject` ayarında sağlayıcının ilk SMS çağrısında `429` ve 2 saniye bekleme, e-posta çağrısında `400` verdiğini doğrula. SMS’in yeniden deneme beklediğini, ardından bir SMS kabulü ve bir kalıcı e-posta reddi oluştuğunu kontrol et. SMS için iki, e-posta için bir deneme ve toplam tek sağlayıcı kabulü bekle. Bilinmeyen ayar, sağlayıcı başlatılmadan hata vermeli.
- [ ] `ANTHROPIC_API_KEY= make test` çalıştır. Beklenen ilk hata: `(*MockProvider).ConfigureScenario(string) error` henüz yok.

### Yeşil

- [ ] `MOCK_DELIVERY_SCENARIO` değerini Compose’dan API’ye geçir. `ConfigureScenario` boş ayarı başarı modu, `retry-and-reject` değerini hata modu olarak kabul etsin. Başka değerde Go açılışta ayar adını ve geçerli seçeneği bildirsin; girdinin kendisini loglama.
- [ ] İşçi, PostgreSQL’de ayırdığı deneme numarasını `Message.Attempt` alanında iletsin. Sahte sağlayıcı mevcut gecikmeyi ve hata eşlemesini kullansın: ilk SMS çağrısında `429`, sonraki SMS çağrısında başarı, e-posta çağrısında kalıcı ret. Sayaç süreç belleğinde tutulmasın. Mevcut içerik/teslimat anahtarı testlerinde deneme numarasını payload eşitliğinden ayrı doğrula.
- [ ] `ANTHROPIC_API_KEY= make test` çalıştır. Beklenen sonuç: yeni senaryo testi ve mevcut hız, gecikme, deneme sınırı ve tekilleştirme testleri geçer.

### Doğrulama

- [ ] İzole Compose projesinde geçersiz ayarın API’yi durdurduğunu doğrula. Taze PostgreSQL ve boş Claude anahtarıyla hata modunda Docker Chromium’u klavyeyle kullan. Açık onaydan önce kuyruk oluşmamalı; başlatınca önce **Yeniden deneme bekliyor: 1**, sonra **Gönderildi: 1**, **Başarısız: 1** görülmeli. `/api/metrics` SMS için iki, e-posta için bir deneme göstermeli.
- [ ] Başka bir taze anahtarsız Compose projesinde ayar olmadan aynı akışın iki başarı ürettiğini doğrula. Mevcut demo veritabanına dokunma. README’ye çalıştırma, beklenen sonuç ve varsayılana dönüş komutlarını yaz; aynı içerik daha önce kabul edildiyse tekilleştirme uygulanacağını belirt.
- [ ] `ANTHROPIC_API_KEY= make check` çalıştır. Sonuçları burada kaydet, [görevi](TASKS.md) kapat ve değişiklikleri commit et. Yayın veya entegrasyon yapma.

## Yayın öncesi kontroller

- [x] Git tarafından izlenen dosyaları ve yerel dallardan erişilebilen geçmişi ön taramadan geçir. `.env` kayıtlı değil. Anthropic anahtarı, GitHub belirteci, AWS erişim anahtarı, özel anahtar ve örnek dışı e-posta desenlerinde eşleşme bulunmadı. Bu sınırlı tarama, manuel gizlilik incelemesinin yerini tutmaz.
- [ ] [AI oturum kayıtlarını](../ai-sessions/README.md) envanterle, yalnız hassas değerleri maskele ve yayımlanacak kopyayı incele. Son teslim değişikliklerini de oturum kapsamına al. Erişilemeyen kayıtların nedenini belgele.
- [ ] Yayın içeriğini ve depo hedefini onayla. Herkese açık depo yok; yayın ve e-posta yanıtı ayrı onay gerektirir.
