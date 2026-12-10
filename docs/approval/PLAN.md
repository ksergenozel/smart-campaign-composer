# Onay uygulama planı

## Kampanya kanallarını seç

[Ölçütler](SPEC.md#kampanya-kanallarını-seç). Önce gerçek PostgreSQL üzerinde `sms` onayı, `[]` reddi ve anahtarsız iki kanal davranışını; yerel Claude HTTP sınırında önerinin önizlemeye geçmesini ve tek kanallı taslak şemasını sına. Mevcut sunucu `channels` alanını tanımadığı ve `requested_channels` çıktısını reddettiği için testler kırmızı olmalı.

- **Sunucu:** Kanal listesini `LocalizedContent` ile doğrula ve sakla. Taslak üretimini seçilen alanlarla sınırla; onay ve kuyruk aynı seçimi kullansın. Claude önerisini segmentten ayrı tut.
- **Arayüz:** Kitle ekranına iki seçim ekle; boş seçimi ilerletme. Kaydedilen seçimi üretim, düzenleme ve onaya taşı. Seçim değişirse önceki taslak ve onayı geçersiz kıl.
- **Doğrulama:** Hedefli Go testleri, `make check` ve anahtarsız `make test-browser`. Canlı Claude provası ayrı, geçici bir Compose ortamında yapıldı; tüm teslimatlar sahte.

**Sonuç:** İlk çalıştırmada tek kanal onayları `400`, önerili Claude önizlemesi `502` döndürdü ve tek kanallı akış tamamlanmadı. Sonrasında PostgreSQL testleri kanal alanı olmayan onayın iki iş oluşturduğunu, `[]` ve `null` değerlerinin `400` döndüğünü ve tek kanal onaylarının yalnız seçilen işi oluşturduğunu gösterdi. İki dil ve A/B ile SMS’e uygun iki alıcıya birer A/B işi yazıldı; yalnız e-posta izni olan alıcı dışarıda kaldı. Yerel Claude testleri önerinin ve tek alanlı şemanın taşındığını doğruladı. `make check` ve `make test-browser` geçti; Chromium boş seçimi yeniden yükleme sonrasında korudu, 44 iki kanallı ve 21 yalnız SMS teslimatı gözledi.

**Canlı Claude tarayıcı provası:** Varsayılan `claude-haiku-5-5` ve `low` ile aynı 144 kişilik kitleye yönelik üç brief denendi. Öneriler yalnız SMS, yalnız e-posta ve iki kanal olarak geldi. Kullanıcı seçimi değiştirip sayfayı yenilediğinde son seçim korundu. SMS’ten e-postaya geçiş yeni onay üretti; sonuç 23 e-posta ve sıfır SMS oldu. E-postadan SMS’e geçişte 21 SMS ve sıfır e-posta, iki kanal birlikte seçildiğinde 21 SMS ve 23 e-posta tamamlandı. PostgreSQL işleri kanal başına doğruladı. Bu, sabit örneklerle yapılan bir prova; model başarım ölçümü değil.

## Alan bazlı onay hatası

- Kırmızı: PostgreSQL A/B taşma testinde `field`, `language`, `variant` bekle. Chromium’da yer tutucu hatasının editör altındaki açıklamaya bağlandığını sına.
- Yeşil: Go mevcut doğrulayıcılardan güvenli alan bilgisini geçirir. Vue ilgili editörü açar ve odağı alana taşır. `make check` ve `make test-browser` çalıştır.

**Hedef:** Klavyeyle kitleyi ve düzenlenmiş taslağı önizle, sunucuda doğrula ve açık onayın değişmez kopyasını kaydet.

[Görevler](TASKS.md) · [Onaylanan gereksinimler](SPEC.md) · [Kayıt kararı](DECISIONS.md)

## Değişecek dosyalar

- `backend/internal/approval/handler.go` ve `handler_test.go`: `POST /api/approvals` için istek doğrulaması ve süreç içinde eşzamanlı erişime güvenli kayıt. `backend/cmd/api/main.go` rotayı bağlar.
- `backend/internal/draft/handler.go` ve `backend/internal/audience/preview.go`: Onayın da kullanması için mevcut taslak ve segment tiplerini ve doğrulamasını paylaş. Var olan akış ve kitle testlerini koru.
- `frontend/src/App.vue`: Adım geçişleri ve onay durumunun brief/segment ile ilişkisi. `frontend/src/components/ApprovalStep.vue`: Kitle özeti, düzenleme alanları, sayaçlar ve açık onay. `frontend/src/api/approvals.ts`: `approveDraft(segment, draft)` çağrısı. `README.md`: Demo adımları ve kayıt sınırı.

## Kırmızı

- [x] HTTP testi: `{ "segment": { "city": "İstanbul", "lookback_days": 30 }, "draft": { "sms": "Yeni SMS", "email_subject": "Yeni konu", "email_body": "Yeni gövde" } }` ile `201` ve `{ "approval_id": "…" }` bekle. Dönen kimlikle sunucu kaydını kontrol et; segment ve üç metin alanı istekteki değerlerle aynı olmalı. Aynı segment için farklı metinle ikinci onay, ilk kaydı değiştirmemeli.
- [x] Doğrulama testi: Boş alan, 161 karakterlik SMS, 81 karakterlik konu, eksik veya desteklenmeyen segment, bozuk JSON ve fazla büyük istek reddedilir. Bozuk veya geçersiz istek için `400`, boyut sınırı aşılırsa `413` bekle; hiçbiri kayıt veya onay kimliği üretmez. 160 ve 80 karakterlik Unicode sınır örnekleri kabul edilir.
- [x] `make test` çalıştır ve ilk başarısızlığın onay davranışı henüz bulunmadığı için oluştuğunu doğrula. Docker Chromium’da mevcut içerik akışını tamamla; **Önizlemeye geç** henüz olmadığı için klavye kontrolünün başarısız olduğunu gör.

## Yeşil

- [x] Yalnızca `segment` ve `draft` kabul eden, boyutu sınırlı bir JSON isteği oku. Bilinmeyen alanları reddet. Mevcut segment kurallarını ve taslak doğrulamasını yeniden kullan; eşleşme sayısını istemciden alıp kayda güvenilir veri olarak yazma. Doğrulama geçince segmenti ve metni değer olarak belleğe kaydet, sunucunun ürettiği kimliği dön. İşleyici kuyruk veya sağlayıcı çağırmaz.
- [x] Geçerli taslaktan **Önizlemeye geç** ile adım başlığına odaklan. Kitleyi ve düzenlenebilir üç metin alanını göster. SMS ve konu sayaçları Go ile aynı Unicode karakter sayımını kullanır. Metin alanındaki `Enter` satır ekler; yalnızca **Onayla** düğmesi istek gönderir.
- [x] İstek sürerken ikinci onayı ve düzenlemeyi engelle. Hata olursa metni koru, anlaşılır bir hata göster ve yeniden denemeye izin ver. Başarıda onayı ve gönderim yapılmadığını bildir. **Geri** ile İçerik başlığına odaklan. Aynı brief ve segmentle düzenlemeleri koru; bunlar değişince eski düzenlemeleri ve ekrandaki onayı temizle. Metin düzenlenince önceki kayıt değişmez, yeni metin açık onay bekler.

## Doğrulama

- [x] `make test` Docker’da geçer; kitle ve akış testleri çalışmaya devam eder. `docker compose -p scc-keyless up --build -d` ile uygulamayı derle ve çalıştır.
- [x] Docker Chromium’da fare kullanmadan taslağa ulaş; akış tamamlanmadan önizlemeye geçilemediğini kontrol et. Önizlemeye geç, SMS’i sınırın üstüne çıkar, onayla ve gerçek sunucu reddinden sonra değerin kaldığını gör. Düzelt, geri dön ve düzenlemenin korunduğunu gör. Onayla; başarı mesajı görünür ve gönderim başlamaz. Sonra metni düzenle, önceki onayın artık bu metin için görünmediğini ve yeni onay gerektiğini doğrula.
- [x] Sonuçları bu dosyaya kaydet, README’yi güncelle ve [görevi](TASKS.md) yalnızca kontroller geçerse kapat. Değişikliği `feat/approval/preview-and-approve` dalına commit et.

**Kapsam:** Yeni paket, veritabanı, kuyruk veya servis yok. Gerçek gönderim, kişiselleştirme ve takip sonraki çekirdek işlerdir.

**Sonuç:** Go testleri önce onay davranışı bulunmadığından `404` ile başarısız oldu, uygulamadan sonra geçti. Docker Chromium’da klavyeyle önizleme, gerçek `400`, düzenlemenin korunması, açık onay, yeniden düzenleme ve brief değişikliği doğrulandı. Uygulama gönderim isteği başlatmadı. Beklenen `400` dışında tarayıcı uyarısı veya hatası görülmedi.
