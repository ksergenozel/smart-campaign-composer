# Geliştirme retrospektifi

Bu belge geliştirme sırasında yakalanan önemli hataları, bunları nasıl fark ettiğimizi ve süreçte neyi değiştirdiğimizi kayda geçirir. Her bulgu bir commit, plan kaydı ya da test adına bağlıdır. Tablodaki kısa hash, düzeltmenin yapıldığı commit’tir.

Bulguların kaynağı dört sınıfta gösterilir:

- **Review:** Kullanıcının ya da bağımsız incelemenin bildirdiği bulgu.
- **Kırmızı test:** Düzeltmeden önce başarısız olan ve bulguyu yakalayan test ya da çalıştırma. Bu sınıfta yalnız commit’te yer alan test veya plan kaydındaki kırmızı çalıştırma gösterilir.
- **Temiz kopya veya tarayıcı kontrolü:** Temiz klonda, izole Compose projesinde ya da Chromium’da yapılan gözlem.
- **Kod incelemesi:** Diff ya da kaynak kodun okunmasıyla görülen hata. Ayrı bir çalıştırma kaydı yoksa bu açıkça yazılır.

Bu belgede yeniden üretilmiş bir kırmızı çalıştırma yoksa, kanıt sınıfı “plan kaydı” olarak belirtilir. Düzeltme öncesi kaynak ağacında yeniden üretim, test ve üretim dosyalarını birlikte geri alarak yapılmalıdır; yalnız test dosyası eklemek sınır testlerinde kırmızıyı doğrulamaz.

## Kanıt durumu özeti

- **Commit içi test kanıtı:** Düzeltme commit’inde kırmızı kontrol için test dosyası bulunan bulgular.
- **Plan kayıtlı kırmızı:** Düzeltmenin plan dosyasında kırmızı çalıştırma sonucu yazılmış bulgular; yeniden üretilmedi.
- **Doğrulama kaydı:** Yalnız temiz kopya, Compose veya tarayıcı kanıtı olan bulgular.
- **Belge veya ekran düzeltmesi:** Test dosyası olmayan düzeltmeler; kanıt commit mesajı, diff ve elle kontrol ile sınırlı.

## AI çıktılarını nasıl doğruladık

[Değerlendirme yönergesi](EMAIL.md#1-ai-kullanımı-ve-problem-çözme-yaklaşımın) Claude’un önerilerini sorgulamamızı, kodu anlayıp doğrulamamızı ve hataları yakalamamızı ister. Claude’dan gelen her yapılandırılmış çıktı aşağıdaki katmanlardan geçer:

1. **Şema sınırı.** Kitle ve taslak istekleri Claude’a `json_schema` gönderir ve `additionalProperties: false` kullanır (`backend/internal/claude/audience.go`, `backend/internal/claude/draft.go`).
2. **Katı ayrıştırma.** Tek bir JSON nesnesi beklenir. Kitle ayrıştırıcısı bilinmeyen alanları ve sonda ek JSON’u reddeder. Akan taslak ayrıştırıcısı, bunlara ek olarak tekrarlanan veya eksik taslak alanlarını reddeder (`DisallowUnknownFields`, `readDraft`).
3. **Kural doğrulaması.** Kitle koşulu yalnızca `city` ve son 1–365 gün penceresindeki sepet ya da satın alma olaylarıdır. Model çıktısı SQL olarak çalıştırılmaz; `ParseSegment` ve parametreli sorgular kullanılır (`backend/internal/audience/rules.go`).
4. **Şablon ve sınır doğrulaması.** SMS en fazla 160, e-posta konusu en fazla 80 Unicode karakterdir. Yalnız `{{first_name}}` ve `{{last_name}}` yer tutucuları kabul edilir (`backend/internal/draft/template.go`).
5. **Geçersiz çıktı için sahte sağlayıcı testleri.** Claude’un geçersiz JSON, yanlış kural, yanlış bitiş nedeni ve kesintili yanıt gibi durumlarını yerel HTTP/SSE sunucusu üretir (`claude/audience_test.go`, `claude/draft_test.go`, `claude/draft_repair_test.go`).
6. **Canlı kontroller.** Katalog brief’leri ve sentetik taslak istekleri ayrı onaylı oturumlarda çalıştırıldı. Sonuçlar [canlı kitle doğrulaması](content/PLAN.md#canlı-claude-kitle-doğrulaması) ve [kurtarma sürümü provası](content/PLAN.md#canlı-kitle-ve-taslak-kurtarma-sürümü-provası) kayıtlarında ayrıdır. Canlı sonuçlar model kalitesi kanıtı değildir.

Claude’un ilk doğrulama sürümünde ortaya çıkan açık, geçersiz üretimin tek denemede bırakılmasıydı. Bu yüzden düzeltme döngüsü eklendi; sağlayıcı hataları ise düzeltme başlatmaz.

## Yakalanan hatalar

| Bulgu | Kaynak | Commit | Süreçte değişen |
| --- | --- | --- | --- |
| Seed’deki 2.994 telefonlu kullanıcı yalnız 100 numara kullanıyordu. Aynı SMS aynı numaraya iki kez gidebiliyordu. Hata `7b0aeb3` ile geldi. | Review: kullanıcının aktardığı bağımsız review. Kod ve PostgreSQL sorgusu ile doğrulandı. | `8ad5abf` | Seed varsayımları ve tekilleştirme sınırı kendi PostgreSQL testleriyle ayrıldı. |
| Case brief’i testte `23/9/16`, ilk önizlemede `22/8/15` gösteriyordu. Bir sepet olayı tam 30 günlük sınırdaydı. | Temiz kurulumda ilk önizleme kontrolü. Commit mesajı taze kurulum sonucunu kaydediyor. | `028f72d` | Sınır olayları seed’de ayrı kurgulanır; sınır davranışı ayrı PostgreSQL testiyle korunur. |
| Kök `DECISIONS.md`, kabul edilmemiş gönderimleri yalnız “geçici ret” olarak anlatıyordu. Kod kalıcı reddi de kapsıyordu. | Review: ikinci review. `acceptedStatus` ve `TestPermanentRejectionDoesNotSuppressLaterApprovedMessage` ile karşılaştırıldı. Kod hatalı değildi; belge yanlıştı. | `bddcfbe` | Karar özetleri kabul ölçütü ve testlerle karşılaştırılır. |
| `make test` yalnız Go testlerini çalıştırıyordu. Değerlendirici Vitest testlerini göremiyordu. | Review: kullanıcı review’u. `make -n test` ile doğrulandı; geçici hatalı Vitest testiyle `make test` çıkış kodu `2` verdi. | `0c82617` | Değerlendiriciye gösterilen komutlar koşulan süitlerle yeniden doğrulanır. |
| Anahtarsız modda case brief’i Kocaeli kitlesini gösteriyordu. Kitle `144` kişiydi. | Review: kullanıcı, case brief’inin kitle sonucunu kontrol etti. | `8cc77af` | Demo sonucu katalog eşleşmesi ve serbest brief olarak ayrıldı. |
| Kanal izni veya iletişim bilgisi kuyrukta bekleyen iş sonrasında değişebiliyordu. Kırmızı testte izni kapatılmış alıcıya sağlayıcı çağrısı gitti. | Review: kullanıcının aktardığı bağımsız review. Kanıt sınıfı: plan kayıtlı kırmızı; [teslim planı](delivery/PLAN.md#tamamlanan-dilim-denemeden-önce-kanal-iznini-denetle) ilk çalıştırmadaki başarısızlığı kaydeder. Yeniden üretilmedi. | `cb9f2ed` | Her sağlayıcı denemesinden önce uygunluk kontrolü ayrı gereksinim oldu. |
| Sağlayıcı `429` verdikten sonra işçi sonucu yazamadan kapanırsa bekleme süresi kaybolabiliyordu. | Review: kullanıcının aktardığı bağımsız review. Kanıt sınıfı: plan kayıtlı kırmızı; [teslim planı](delivery/PLAN.md#tamamlanan-dilim-kapanmada-429-beklemesini-koru) kırmızı sonucu kaydeder. Yeniden üretilmedi. | `5f0ab7f` | Dış yanıt yolları yalnız dönüş değerinde değil, kalıcı durumda test edilir. |
| Yeniden başlatılan işçi kabul edilmiş son denemeyi başarısız sayabiliyordu. Geçici hata tek çağrıda kalabiliyor, gecikmiş iş erken başlayabiliyordu. | Plan kayıtlı kırmızı. [Teslim planı](delivery/PLAN.md#tamamlanan-dilim-hız-sınırı-ve-güvenli-yeniden-deneme) ilk çalıştırmadaki davranışları kaydeder. Yeniden üretilmedi. | `87adb8a` | Yeniden başlatma testleri kalıcı kabul kaydını ve bütçeyi kontrol eder. |
| Canlı takip ekranında çalışan iş için `İşleniyor` sayacı ve durum kesintisinde yeniden alma eylemi yoktu. | Kırmızı tarayıcı kontrolü: [takip planı](tracking/PLAN.md) bu eksikliği ölçüt olarak işaretledi. | `4a63f1e` | Sağlık ve sayaç uç noktaları kalıcı iş durumundan hesaplanır; kesinti `503` döner. |
| Nginx, API kapsayıcısı yeniden oluşturulunca eski adresi kullanıyordu. | Kalıcılık provası sırasında görüldü. [Kalıcılık kaydı](delivery/PLAN.md#kalıcılık-doğrulaması) ve [altyapı kararı](infra/DECISIONS.md#api-adresini-docker-dns-ile-yeniden-çöz) bunu kayıt altına aldı. | `0c33c28` | Yeniden oluşturma senaryosu kalıcılık provasına eklendi. |
| Ücretsiz brief için mock taslağı sepet ve `%30` indirimi metnini üretiyordu. | Regresyon testi. `TestDemoDraftDoesNotAddDiscountToFreeBrief` ilk kez `9623121` içinde eklendi. | `9623121` | Demo metinleri brief eşleşmesiyle ayrıca test edilir. |
| Yeni kampanya başlığı varsayılan `Yeni kampanya` değeriyle açılıyordu. | Review: kullanıcının bildirdiği başlık davranışı. Commit mesajı ve gözlem kaydı bunu tanımlar. | `b845053` | Kullanıcı tarafından bildirilen elle deneme bulguları kabul ölçütü olur. |
| Onay adımında A/B açıkken önizleme ve düzenleme aynı ekranda kalabalık görünüyordu. | Review: kullanıcı ekranı inceledi. Commit mesajı yeni karşılaştırmayı tanımlar. | `f51eeb8` | Kullanılabilirlik bulguları plan ve kabul ölçütü olarak yazılır. |
| Onay sonrası da uzunluk kontrol mesajı görünüyordu. | Kod incelemesi: diff’te `checkError` ve `draftCheck` onay durumuna bakmadan gösteriliyordu. Kanıt sınıfı: belge veya ekran düzeltmesi; ayrı test yok, kanıt diff ve elle kontrol ile sınırlı. | `1c75855` | Ekran durum mesajları onay durumuyla birlikte gözden geçirilir. |
| Zamanlanmış gönderim testi süreç kesintisi yerine SQL ile süresi dolmuş işi ilerletiyordu. | Kendi test incelememiz. Kanıt sınıfı: doğrulama kaydı; `tests/compose/scheduled-restart.sh` olumsuz provada başarısız oldu. | `e79a220` | Yeniden başlatma iddialarına gerçek süreç kesintisi kanıtı gerekir. |
| Mock hataları varsayılan demoda görünmüyordu; sağlayıcı hata yolları yalnız testlerde seçilebiliyordu. | Ürün denetimi kaydı: [son ürün kontrolü](handoff/PLAN.md#son-ürün-kontrolü), 3f4628c commit’inde yazıldı. Kanıt sınıfı: belge ve yeni özellik; kırmızı yeniden üretimi yok. | `0b6f8c8` | Denetim maddeleri onaylandıktan sonra ayrı plan öğelerine dönüştürülür. |
| Claude geçersiz kitle çıktısında tek denemede duruyordu; kullanıcıya kurtarma sunulmuyordu. | Review: kullanıcı, geçersiz çıktının nasıl kurtarıldığını sordu. | `c368019` | Sağlayıcı hataları ve yapılandırılmış çıktı hataları ayrıldı. |
| Akan taslak geçersiz çıktıda tek denemede duruyordu. | Review ve kurtarma planı. Yeni dilimde kırmızı testler ve Chromium/Nginx provası kullanıldı. | `52e9268` | Düzeltme dil ve varyant başına sınırlandırıldı; geçerli taslaklar korunur. |
| İlk uzak CI koşusunda yük testleri 16 saniyelik süre sınırını aştı. İşler ilerliyordu; başarısız veya belirsiz teslimat yoktu. | [GitHub Actions hata kaydı](https://github.com/ksergenozel/smart-campaign-composer/actions/runs/48361049043). | `a99e1f1` | CI tamamlanmayı ve güvenlik sınırlarını ölçer. Asgari hız ayrı Compose benchmark’ında ölçülür. |

## Commit geçmişi notları

- `d576eea` review açıklarını kapatma sırasını belirledi. Bu commit bir hata düzeltmesi değil, planlama kaydıdır.
- `3f4628c` ürün denetimi bulgularını kaydetti; sonraki iş `0b6f8c8` ile çalışan hata senaryosu oldu. `aea2fdd` ise hata senaryolarını testlere bağlayan README tablosunu ekledi.
- Bağımsız Opus incelemesi Pi oturum dizini izni nedeniyle bizim tarafımızdan başlatılamadı. Kullanıcının review’u da ayrı bir kaynaktır; yukarıdaki tablolarda kaynak olarak ayrıca belirtildi.
- Canlı Claude çağrıları ayrı onaylı oturumlarda yapıldı. Model kalitesi ya da gecikme için genel bir sonuç çıkarılmaz.

## Süreç değişiklikleri

- Her düzeltme önce başarısız olan bir testle başlar; yalnız belge düzeltmeleri bu kuralın dışındadır.
- Yeniden başlatma iddiaları süreç kesintisiyle doğrulanır (`tests/compose/scheduled-restart.sh`).
- Dış çağrı öncesi kontroller (`cb9f2ed`) ve sağlayıcı kabul kayıtları (`966cf0e`, `87adb8a`) ayrı senaryolar olarak test edilir.
- Karar özetleri ve değerlendiriciye gösterilen komutlar, koşulan test süitleriyle karşılaştırılır.
