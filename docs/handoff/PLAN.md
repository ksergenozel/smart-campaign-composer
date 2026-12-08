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

- [x] `TestMockDeliveryScenario` testinde gerçek PostgreSQL kuyruğundan bir SMS ve bir e-posta başlat. Boş ayarda iki kabul ve kanal başına bir deneme bekle. `retry-and-reject` ayarında sağlayıcının ilk SMS çağrısında `429` ve 2 saniye bekleme, e-posta çağrısında `400` verdiğini doğrula. SMS’in yeniden deneme beklediğini, ardından bir SMS kabulü ve bir kalıcı e-posta reddi oluştuğunu kontrol et. SMS için iki, e-posta için bir deneme ve toplam tek sağlayıcı kabulü bekle. Bilinmeyen ayar, sağlayıcı başlatılmadan hata vermeli.
- [x] `ANTHROPIC_API_KEY= make test` ilk çalıştırmada `ConfigureScenario` ve `Message.Attempt` tanımsız olduğu için beklendiği gibi başarısız oldu.

### Yeşil

- [x] `MOCK_DELIVERY_SCENARIO` değerini Compose’dan API’ye geçir. `ConfigureScenario` boş ayarı başarı modu, `retry-and-reject` değerini hata modu olarak kabul etsin. Başka değerde Go açılışta ayar adını ve geçerli seçeneği bildirsin; girdinin kendisini loglama.
- [x] İşçi, PostgreSQL’de ayırdığı deneme numarasını `Message.Attempt` alanında iletsin. Sahte sağlayıcı mevcut gecikmeyi ve hata eşlemesini kullansın: ilk SMS çağrısında `429`, sonraki SMS çağrısında başarı, e-posta çağrısında kalıcı ret. Sayaç süreç belleğinde tutulmasın. Mevcut içerik/teslimat anahtarı testlerinde deneme numarasını payload eşitliğinden ayrı doğrula.
- [x] `ANTHROPIC_API_KEY= make test` geçti. Yeni senaryo testi ve mevcut hız, gecikme, deneme sınırı ve tekilleştirme testleri çalıştı.

### Doğrulama

- [x] İzole Compose projesinde geçersiz ayar API’yi anlaşılır bir hatayla durdurdu. Hata modunda anahtarsız Docker Chromium klavye akışında onay tek başına gönderim başlatmadı. Açık başlatma sonrası **Yeniden deneme bekliyor: 1**, ardından **Gönderildi: 1**, **Başarısız: 1** görüldü. `/api/metrics` ve PostgreSQL iki SMS, bir e-posta denemesi ve yalnız bir SMS kabulü gösterdi.
- [x] Ayrı taze anahtarsız Compose projesinde varsayılan mod birer denemede iki kabul üretti. Geçici test projeleri ve volume’ları kapatıldı; çalışan demoya dokunulmadı. [README](../../README.md) çalıştırmayı, tekilleştirmeyi ve varsayılan moda dönüşü açıklıyor.
- [x] `ANTHROPIC_API_KEY= make check` geçti. [Görev kaydı](TASKS.md) güncellendi. Claude çağrısı, yayın veya entegrasyon yapılmadı.

## Değerlendirici rehberi

**Hedef:** [Kabul ölçütlerini](SPEC.md#değerlendirici-rehberi) yalnız belge değişikliğiyle karşıla.

- Ana README’yi kurulum, kopyalanabilir brief, klavye demosu, test ve mimari sırasına göre düzenle. `docs/README.md` ile gereksinimleri testlere bağla; güncel olmayan karar durumlarını düzelt.
- Yerel belge bağlantıları doğrulandı. Özgün case içindekiler bağlantıları kaynak metni korumak için değişmedi.
- **Sonuç:** `0b6f8c8` ürün sürümünün temiz klonunda `make test` ve `make check` geçti. `.env` olmadan `docker compose up`, 3.000 alıcı ekledi. Çalışan demoyla port çakışmaması için yalnızca host portu geçici olarak kaldırıldı. Docker Chromium klavye akışında README’deki brief `2/1/1` sayıları, akan taslak, geçersiz değişken reddi, kişiselleştirme, açık onay ve iki kabul üretti. Aynı veritabanında SMS ve e-posta konusu değiştirilince hata modu bir yeniden deneme, bir başarı ve bir kalıcı ret gösterdi. Varsayılan moda geçince üç kabul kaydı korundu. Deneme kaynakları kapatıldı; mevcut demoya ve AI oturum kayıtlarına dokunulmadı.

## Yayın öncesi kontroller

- [x] Git tarafından izlenen dosyaları ve yerel dallardan erişilebilen geçmişi ön taramadan geçir. `.env` kayıtlı değil. Anthropic anahtarı, GitHub belirteci, AWS erişim anahtarı, özel anahtar ve örnek dışı e-posta desenlerinde eşleşme bulunmadı. Bu sınırlı tarama, manuel gizlilik incelemesinin yerini tutmaz.
- [ ] [AI oturum kayıtlarını](../ai-sessions/README.md) envanterle, yalnız hassas değerleri maskele ve yayımlanacak kopyayı incele. Son teslim değişikliklerini de oturum kapsamına al. Erişilemeyen kayıtların nedenini belgele.
- [ ] Yayın içeriğini ve depo hedefini onayla. Herkese açık depo yok; yayın ve e-posta yanıtı ayrı onay gerektirir.
