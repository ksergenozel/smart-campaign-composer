# Teslim planı

Güncel durum için [teslim kontrol listesine](TASKS.md) bak. Aşağıdaki prova sonuçları, belirtilen sürümlere ait tarihsel kanıtlardır.

## Kampanya kartları ve planlanan saat

- `tests/browser/smoke.cjs`: üç gerçek kampanya ile 3/2/1 sütun, uzun başlık ve alt eylem yerleşimini doğrula. İstanbul bağlamında gerçek bir zamanlama isteğiyle yerel ve UTC saati doğrula; yenilemede aynı plan korunur. Eski arayüz dikey kart ve yerel plan etiketi kontrollerini karşılamaz.
- `frontend/src/styles/tokens.css`: mevcut liste ve eylemleri CSS grid ve dikey flex ile düzenle. `frontend/src/components/DeliveryStep.vue`: aynı API zamanını yerel ve UTC biçimlendir. Yeni bileşen, paket veya API alanı yok.
- `make test-browser` ile kırmızı ve yeşili, sonunda `make check` ile tüm testleri doğrula.

**Sonuç:** İlk tarayıcı koşusunda yalnız UTC görünüyordu. Saat düzeltmesinden sonra kart kontrolü 1200 ve 800 px’te tek sütun buldu. Son koşuda Chromium 1200/800/390 px’te 3/2/1 sütunu ve alt eylem hizasını doğruladı. Gerçek planlama isteği UTC gönderdi; yerel ve UTC saat yeniden yüklemede korundu. Plan saatinden önce deneme sayısı değişmedi.

## Son belge turu

- İnceleme rehberini case gereksinimleri ve kanıt bağlantıları etrafında düzenle. Karar özetlerini ve teslim durumunu güncel tut. Eski planları, özgün case ve e-posta metinlerini ve eval çıktılarını koru.
- Yalnız Markdown değişsin. Yerel belge hedeflerini, başlık bağlantılarını ve doğrulama rehberindeki test satırlarını kontrol et. Ham oturum kayıtları bu turun dışında.

## Kalıcı tarayıcı provası

[Ölçütler](SPEC.md#kalıcı-tarayıcı-provası). Uygulama değişmez. Daha önce doğrulanan Chromium imajı ile mevcut geçici Compose akışını depoya al.

- [x] `tests/browser/smoke.cjs` Vue’da yeni kampanya → 144 kişilik demo kitlesi → tek Türkçe taslak → akan ve son içerik → yeniden yükleme → onay → açık gönderim adımlarını çalıştırır. Onay sonrasında `/api/metrics` sıfır deneme; gönderim sonunda 21 SMS ve 23 e-posta kabulü bekler.
- [x] `tests/browser/run.sh` anahtarı ve hata senaryosunu boşaltır, ayrı proje açar, web portlarını kaldırır ve çıkışta yalnız o projeyi temizler. `make test-browser` komutu bunu çağırır. Doğrulama: test geçer; normal demo çalışmaya devam eder. Kasıtlı akış bozulmasıyla tarayıcı testinin başarısız olup çıkış kodunu ilettiğini de göster.

**Sonuç:** İzole Chromium provasında onay sonrası sıfır deneme, açık başlatma sonrası 21 SMS ve 23 e-posta kabulü görüldü. Geçici akış göstergesi kaldırılınca test beklenen kontrolde başarısız oldu; `make` hatayı iletti ve test volume’u silindi. Gösterge geri konduğunda test tekrar geçti. Mevcut demo sağlıklı kaldı.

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

## Teslim öncesi açıkları kapatma sırası

Bu liste case denetimindeki açıkları sıralar. Her teknik dilimde önce ilgili alanın `SPEC.md` dosyasında kabul ölçütlerini, ardından `PLAN.md` dosyasında kırmızı test ve doğrulama adımlarını netleştir. Sonraki dilime yalnız önceki dilimin kanıtı kaydedilince geç.

| Sıra | Açık ve sahibi | Kapanış kanıtı |
| --- | --- | --- |
| 1 | **Gönderim (tamamlandı):** Kuyruğa alındıktan sonra değişen kanal izni veya iletişim bilgisini her denemeden önce kontrol et. [Doğrulama kaydı](../delivery/PLAN.md#tamamlanan-dilim-denemeden-önce-kanal-iznini-denetle). | Gerçek PostgreSQL testlerinde ilk denemeden ve yeniden denemeden önce kapatılan izin sağlayıcı çağrısı üretmez. Diğer uygun kanal ve daha önce kabul edilmiş iş etkilenmez. Atlanan iş, canlı durum ve ölçümlerde görünür. |
| 2 | **Gönderim (tamamlandı):** `429` sonucu yazılmadan işçi kapansa da sağlayıcının beklemesini koru. [Doğrulama kaydı](../delivery/PLAN.md#tamamlanan-dilim-kapanmada-429-beklemesini-koru). | `429` sonrasında sonuç yazılmadan kesilen işçi için gerçek PostgreSQL testi. Yeni işçi sağlayıcının bekleme süresinden önce çağrı yapmaz; deneme bütçesi ve tek kabul kuralları korunur. |
| 3 | **Altyapı (tamamlandı):** `make test` korunur; aynı testler yalnız Docker Compose ile de çalışır. [Doğrulama kaydı](../infra/PLAN.md#tamamlanan-dilim-testleri-yalnız-docker-compose-ile-çalıştır). | Temiz kopyada iki yol da aynı anahtarsız Go/PostgreSQL testlerini çalıştırır. Geçici test kaynakları kapanır; demo verisi etkilenmez. Komutlar README’de bulunur. |
| 4 | **İçerik ve kitle (tamamlandı):** Çok koşullu, belirsiz ve desteklenmeyen brief’leri anahtarsız testte ve ayrı onaylı canlı denemede doğrula. [Anahtarsız kanıt](../content/PLAN.md#tamamlanan-adım-claude-kitle-koşullarını-anahtarsız-doğrula) · [Canlı kanıt](../content/PLAN.md#canlı-claude-kitle-doğrulaması). | Üç sentetik çağrı beklentiyle eşleşti. Yalnız geçerli brief önizleme üretti; koşul kaybı gözlenmedi. README her iki doğrulamaya da bağlanıyor. |
| 5 | **Teslim:** Ham AI oturumları, belge konumları, son gizlilik incelemesi ve public teslim. [Teslim görevleri](TASKS.md). | Kayıtların konumu teslim beklentisine göre net, ana README’den erişilebilir. Tüm araçlar ve paylaşılmayan kayıtların gerekçesi açıklanmış; hassas değerler maskelenmiş, son dışa aktarımdan sonraki değişiklikler izlenebilir. Yayımlanacak kopya ve ulaşılabilir Git geçmişi incelenmiş; açık depo ve tüm alıcılara yanıt ayrı onayla tamamlanmış. |

Bu tablo denetim sırasını kaydeder. Güncel yayın, CI ve oturum durumu [teslim görevlerinde](TASKS.md) izlenir.

## Bonus sırası

| Sıra | Bonus | Sahip |
| --- | --- | --- |
| 1 | GitHub Actions ile anahtarsız doğrulama: [uzak koşu geçti](https://github.com/ksergenozel/smart-campaign-composer/actions/runs/48365572669) | [Altyapı](../infra/TASKS.md) |
| 2 | Zamanlanmış gönderim: tamamlandı ve klavyeyle doğrulandı | [Gönderim](../delivery/TASKS.md) |
| 3 | Alıcı diline göre içerik: tamamlandı ve klavyeyle doğrulandı | [İçerik](../content/TASKS.md) |
| 4 | A/B varyantları: tamamlandı ve klavyeyle doğrulandı | [İçerik](../content/TASKS.md) |

Her dilimin yerel doğrulama kaydı ilgili alan planındadır. Uzak CI’ın sonucu, bağlı GitHub koşusuna ve commit’e aittir.

## Son sürümün temiz kopya provası

- `master` üzerinde ürün commit’i `ffcc9c4` ayrı bir yerel klona alındı. Klonda `.env` ve `frontend/node_modules` yoktu. `ANTHROPIC_API_KEY= make check` geçti; README’deki yalnız Docker Compose test yolu da çıkış kodu `0` döndürdü.
- Ürün, çalışan yerel demodan ayrı Compose projelerinde kuruldu. Chromium’da klavyeyle tek taslak akışı **2 sahte kabul** üretti. Türkçe ve Fransızca ile İngilizce yedeğin A/B akışında **6 taslak**, UTC planına ulaşıldıktan sonra **5 sahte kabul** görüldü. PostgreSQL, her alıcının iki kanalda aynı varyantı aldığını ve planlanan saatten önce kabul olmadığını doğruladı.
- Ayrı hata modunda **3 SMS** ikinci denemede kabul edildi ve **2 e-posta** ilk denemede kalıcı ret aldı. Canlı toplamlar varyant sayaçlarıyla eşleşti; tüm işler sonuçlanınca tarayıcı durum sorgusunu durdurdu. Geçici Compose kaynakları kaldırıldı; çalışan demo korundu.
- Bu prova ürün ve test akışını doğrular. Canlı Claude çağrısı, ilk GitHub Actions çalıştırması, ham oturum incelemesi, son gizlilik taraması ve yayın bu provada yapılmadı.

## Yayın öncesi kontroller

- [x] Git tarafından izlenen dosyaları ve yerel dallardan erişilebilen geçmişi ön taramadan geçir. `.env` kayıtlı değil. Anthropic anahtarı, GitHub belirteci, AWS erişim anahtarı, özel anahtar ve örnek dışı e-posta desenlerinde eşleşme bulunmadı. Bu sınırlı tarama, manuel gizlilik incelemesinin yerini tutmaz.
Oturum export’ları, son gizlilik kontrolü, temiz klon ve son commit’in anonim erişim doğrulaması [teslim kontrol listesinde](TASKS.md) izlenir. Depo erişimi ve e-posta yanıtı, export’ların teslim edildiği anlamına gelmez.
