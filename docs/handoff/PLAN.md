# Teslim planı

Güncel durum için [teslim kontrol listesine](TASKS.md) bak. Aşağıdaki prova sonuçları, belirtilen sürümlere ait tarihsel kanıtlardır.

## README vitrini

[Kabul ölçütleri](SPEC.md#etkin-dilim-readme-vitrini) · [Karar](DECISIONS.md#readme-vitrinini-tekrarlanabilir-bir-çekim-komutuyla-üret)

**Değişecek dosyalar:**

- `tests/journey/run.sh`: `.env` içinde anahtar yoksa çıkış kodu `1` ile durur. Portsuz ve geçici bir Compose projesini anahtarla başlatır, çekimi Docker Chromium’da çalıştırır, GIF’i ffmpeg imajıyla üretir. Görselleri önce geçici klasöre yazar; yalnız her adım başarılıysa `docs/assets/` altına taşır. Başarı veya hatada projeyi ve volume’u kaldırır.
- `tests/journey/capture.cjs`: liste boş başlar; üç örnek arayüzden hazırlanır. 1280×800 pencereyi değiştirmeden tek kampanyanın tüm akışını kaydet. Her ekran çizimini Chrome DevTools Protocol ile kayıpsız PNG olarak al; ekran görüntülerini aynı pencereden 2x al.
- `tests/journey/run.sh`: GIF’i kayıpsız karelerin tamamından, 1280×800 ve 256 renkle üret; 30 saniye sınırı için kayıt boyunca tek hız kullan. Yayınlamadan önce tüm görsellerin boyutlarını, GIF süresini ve byte sınırını denetle.
- `Makefile`: `journey` hedefi. `make check` ve CI değişmez.
- `docs/assets/`: `journey.gif` ve altı PNG. `README.md`: vitrin bölümü.

**Kırmızı:** Mevcut PNG ve GIF ölçülerini `ffprobe` ile karşılaştır; eski çıktı aynı sabit kadraj koşulunu karşılamaz. `ANTHROPIC_API_KEY= make journey` açık hata vermeli; `docs/assets/` değişmemeli.

**Yeşil:** Anahtarla `make journey` başarıyla biter. GIF 30 saniyeden kısa ve 10 MB’tan küçüktür. Altı PNG vardır. API logunda başarılı Claude çağrıları görünür; anahtar loglarda ve görsellerde yoktur.

**Doğrulama:** GIF ve görselleri gözle incele. README’yi GitHub görünümüne yakın biçimde yerel olarak render et. `git diff --check` ve README bağlantı kontrolü. Commit ve push kullanıcı incelemesinden sonra.

**Sonuç (2026-12-11):** `ANTHROPIC_API_KEY= make journey` çıkış kodu `1` ile durdu ve `docs/assets/` oluşmadı. İlk anahtarlı çekimde `select.txt` ffmpeg kapsayıcısında okunamadı ve GIF kesilmeden üretildi; seçim ifadesi artık dosya olarak ffmpeg’e verilir ve GIF süresi 30 saniyeyi aşarsa komut durur. Bir çekimde Claude erken erişim brief’ini bir kez belirsiz buldu; çekim aynı isteği arayüzden bir kez tekrarlar ve bunu loga yazar. Son çekim 19 başarılı Claude çağrısı yaptı (hata yok, anahtar logda yok); GIF 28 saniye, 1024×640, 5,5 MB. Altı ekran görüntüsü 2560×1600 (1280×800, 2x), taslak görüntüsü 2048×1280. Görseller tek tek ve README GitHub’ın `/markdown` API’siyle render edilerek incelendi; bağlantı kontrolü ve `git diff --check` temiz.

**Sabit kadraj provası:** Eski çıktı 1024×640, 2048×1280 ve 2560×1600 boyutlarını karıştırıyordu. İlk kesintisiz çekim 16,8 MB olduğu için mevcut dosyaları değiştirmedi. İkinci çekim 64 renk ve 8 kare/sn ile 9.134.663 byte’a indi: 46,84 saniyelik çekimin tamamı 1,67× hızda 28,01 saniye. GIF ve altı PNG 1280×800. Geçici liste boş başladı; üç arka plan kampanyası arayüzden eklendi. Kayıtta dördüncü kampanya 81 kişilik kitleye ulaştı; Türkçe ve Fransızca için dört taslak üretildi, SMS kişiselleştirildi ve 63 sahte gönderim tamamlandı (A: 32, B: 31). 15 Claude çağrısı başarılıydı. 8080’deki demo ve ürün seed’i değişmedi.

**Kalite düzeltmesi:** İncelemede “Claude: Aktif” rozeti griydi ve yazılar bulanıktı. Neden üç katmanlıydı: Playwright kaydı VP8’i 1 Mbit/sn ile kodluyor, GIF 64 renge indiriliyor, ekran görüntüleri 1x alınıyordu. Kayıt artık DevTools’un kayıpsız PNG karelerinden üretilir; GIF 256 renk ve 1280×800, fotoğraflar 2560×1600. Son çekim 543 kare ve 49,31 saniye kaydetti; GIF 1,76× hızda 29 saniye ve 2.421.023 byte. Rozet yakın çekimde yeşil görünür. SMS kişiselleştirmesi Claude’un metnini korur; yalnız başına “Merhaba {{first_name}}!” eklenir. Taslak görüntüsü yazım sürerken, liste görüntüsü dört kampanyayla, önizleme yeşil kontrol paneliyle alınır. Özet görüntüsü “Gönderim Ayarları”ndan başlar ve onaylanan Fransızca metinleri gösterir; özetin brief ve segment kısmı segment görüntüsünü tekrar eder. Taslak görüntüsü yazılan Türkçe kartları izler; böylece iki görüntü farklı taslakları gösterir. 2x ekran görüntüsü alınırken Claude kartı bitirebildiğinden, taslak görüntüsü yalnız çekimden sonra hâlâ yazılan bir kart varsa saklanır. Erken erişim örneği canlı Claude’da bir çekimde iki kez belirsiz sayıldı. Neden ve düzeltme [kitle planında](../audience/PLAN.md#erken-erişim-örneğinde-canlı-claude-belirsizliği); düzeltmeden sonra zamanlanan arka plan kampanyası yeniden erken erişim oldu. Son çekim 12 başarılı Claude çağrısı yaptı; 63 sahte gönderim tamamlandı.

### Gönderim görselinin kadrajı

- `tests/journey/capture.cjs`: `delivery.png` çekiminden önce mevcut `scrollToTop` yardımcısıyla beyaz gönderim panelini üst kenara yaklaştır.
- Yalıtılmış anahtarsız Compose ortamında aynı örnek brief, dil seçimi ve A/B ile gönderimi tamamla. Kaydırmadan önce ve sonra panelin konumunu ölç; yalnız yeni `delivery.png` dosyasını al. 2560×1600 ölçüyü, sayaçları ve A/B tablosunu kontrol et.

**Sonuç:** Chromium eski kadrajda panelin üst kenarını 323 px, yeni kadrajda 18 px ölçtü. Gezinme çubuğu, kampanya başlığı ve adım şeridi pencerenin üstünde kaldı. Yeni görselde 63 sahte gönderim ve A/B tablosunun tamamı görünüyor. GIF ve diğer görseller değişmedi.

### Üç kampanyalı çekim

- `tests/journey/capture.cjs`: taslak ve zamanlanmış örnekleri kayıttan önce oluştur; ana kampanyayı gerçek arayüzde kaydet. Kayıt başında `Zamanlandı`, `Taslak`; sonda `Tamamlandı`, `Zamanlandı`, `Taslak` sırasını Playwright ile doğrula.
- Listeyi mevcut 1280×800 pencerede normal ölçekte çek. Editör sayfalarını yalnız çekim tarayıcısında %90 ölçekte göster. Panel çekimlerinden önce mevcut kaydırma yardımcısını kullan ve üst gezinme alanının kadraj dışında olduğunu doğrula.
- `make journey` çıktısında kart sırasını, ortak kadrajı, yazım anını, 63 sahte gönderimi, yedi dosyanın ölçülerini ve GIF süresini doğrula. README açıklamalarını görüntülerle karşılaştır.

**Sonuç:** İlk çekimde içerik paneli yeterince yukarı kayamadı; kontrol adım şeridinin 7,75 pikselini yakaladı. Çekim tarayıcısında içerik ve onay sayfalarının altına kaydırma payı eklenince kontrol geçti. Son çekimde 11 Claude çağrısı başarılı oldu. Üç kart doğru sırada, gönderim sayısı 63 ve altı PNG 2560×1600. GIF 1280×800 ve 29 saniye. GIF örnek kareleri ve altı PNG görsel olarak incelendi.

**Düzeltme:** İncelemede GIF’in iki taslak kartla başladığı, önizleme ve özet görüntülerinin panel başından alınmadığı ve taslak görüntüsünün yazım sırasında alındığı görüldü. Liste son güncellemeye göre sıralanır ve zamanlanmış kampanya sonradan güncellenemez. Bu yüzden ürün sırası korundu: GIF Zamanlandı ve Taslak kartlarıyla başlar, Tamamlandı → Zamanlandı → Taslak ile biter. Önizleme ve özet görüntüleri panel başından, taslak görüntüsü dört taslak hazır olduktan sonra alınır. Yeni çekim 11 başarılı Claude çağrısı yaptı; 63 sahte gönderim tamamlandı. GIF 29 saniye ve 1280×800.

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
