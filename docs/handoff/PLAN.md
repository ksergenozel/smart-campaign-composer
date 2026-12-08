# Teslim planı

## Temiz kopya provası

**Hedef:** [Teslim gereksinimlerini](SPEC.md) yerel kullanıcı ayarları veya API anahtarı olmadan doğrula. Mevcut demo veritabanına dokunma.

- [x] `master` (`ccba0ae`) dalını yeni bir dizine klonla. `.env`, yerel `node_modules` ve çalışma ağacı değişikliği olmadığını doğrula.
- [x] Ayrı Compose projesinde `docker compose up -d` çalıştır. `8080` mevcut demoda kullanıldığı için yalnızca host portunu kaldır; aynı Nginx, Go ve PostgreSQL servislerini kullan. Taze PostgreSQL’de 3.000 alıcıyı ve Go konteynerinin anahtarsız olduğunu doğrula.
- [x] Temiz kopyada `make test` çalıştır. Docker Chromium’da klavyeyle örnek brief → `2/1/1` kitle sayıları → akan taslak → kişiselleştirme → açık onay → canlı gönderim akışını doğrula. `/api/health` ve kanal bazında `/api/metrics` yanıtlarını kontrol et. Prova kaynaklarını kapat.

**Sonuç:** `make test` geçti. Onay tek başına iş açmadı. Açık başlatma sonrası PostgreSQL’de bir gönderim ve iki sahte kabul kaydı oluştu; ölçümler bir SMS ve bir e-posta gösterdi. Mevcut demo durdurulmadı ve Claude çağrısı yapılmadı.

## Son ürün kontrolü

`e7b167c` tabanında anahtarsız `make check` geçti. Takip tamamlandığı halde açık duran gönderim görevine [takip doğrulaması](../tracking/PLAN.md) bağlandı. Mevcut sahte sağlayıcının hata yolları Go testlerinde seçilebiliyor; Compose varsayılanı yalnız başarı yolunu çalıştırıyor. [Demo hata senaryosu](SPEC.md#son-ürün-kontrolü) önerildi; uygulama planı ve kod henüz yok. Oturum dışa aktarma ve maskeleme ürün işi bittikten sonraya bırakıldı.

## Yayın öncesi kontroller

- [x] Git tarafından izlenen dosyaları ve yerel dallardan erişilebilen geçmişi ön taramadan geçir. `.env` kayıtlı değil. Anthropic anahtarı, GitHub belirteci, AWS erişim anahtarı, özel anahtar ve örnek dışı e-posta desenlerinde eşleşme bulunmadı. Bu sınırlı tarama, manuel gizlilik incelemesinin yerini tutmaz.
- [ ] [AI oturum kayıtlarını](../ai-sessions/README.md) envanterle, yalnız hassas değerleri maskele ve yayımlanacak kopyayı incele. Son teslim değişikliklerini de oturum kapsamına al. Erişilemeyen kayıtların nedenini belgele.
- [ ] Yayın içeriğini ve depo hedefini onayla. Herkese açık depo yok; yayın ve e-posta yanıtı ayrı onay gerektirir.
