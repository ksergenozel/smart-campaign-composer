# Altyapı kararları

## Kampanya durumunu sunucuda hesapla

**Durum:** Uygulandı. [Doğrulama](PLAN.md#kampanya-durumları-ve-örnek-briefler).

**Seçim ve gerekçe:** Kampanya listesi her kart için bir durum döndürür: **Taslak** (onay yok), **Onaylandı** (onay var, gönderim yok), **Zamanlandı** (plan saati gelecekte ve hiçbir iş başlamadı), **Gönderiliyor** (kuyrukta veya işlenen iş var), **Tamamlandı** (bekleyen iş yok ve sorun yok) ve **Sorunlarla Tamamlandı** (en az bir iş başarısız veya sonucu belirsiz). Durum PostgreSQL’deki onay, plan saati ve iş durumlarından okunur; ayrı bir alan saklanmaz, bu yüzden gönderim ekranıyla çelişmez. Atlanan işler (izin veya iletişim bilgisi değişti) bir sorun sayılmaz.

**Alternatif ve bedeli:** Durumu kampanya satırında saklamak, işçinin her iş sonucunda kampanyayı da güncellemesini gerektirir ve iki kaynağın ayrışma riskini getirir. Hesaplama her liste isteğinde iş tablosunu gruplar; 100 kampanyalık listede bu maliyet küçüktür.

## Anahtarsız demoya örnek brief kataloğu ekle

**Durum:** Uygulandı. [Doğrulama](PLAN.md#kampanya-durumları-ve-örnek-briefler).

**Seçim ve gerekçe:** `audience.Examples`, brief ekranında listelenen beş örneğin tek kaynağıdır: başlık, kısa özet, brief ve beklenen kitle kuralı. Anahtarsız mod bu brief’leri kural kataloğundan önce eşler. Sahte taslaklar brief’teki konuya göre seçilir; geri kazanım ve erken erişim örnekleri kendi metinlerini alır. Örnekler Claude modunda da listelenir; o zaman brief’i Claude yorumlar. Kayıtlı model eval kataloğu değişmez.

Her örnek gerçek bir kampanya gibi okunur: konum ile en az bir davranış koşulunu birleştirir, ikisi dört veya beş koşul kullanır. Koşullar birbiriyle çelişmez; örneğin geri kazanım “son 90 günde aldı” ile “son 30 günde almadı” koşullarını birlikte kullanır. Her örnek demo verisinde hem SMS hem e-posta alıcısı bulur. Tek koşullu Samsun brief’i listede yoktur; 550 mesajlık ölçümü tekrarlanabilir tutmak için anahtarsız modda eşlenmeye devam eder.

**Alternatif ve bedeli:** Örnekleri yalnız arayüzde tutmak, anahtarsız sunucu davranışıyla eşleşmeyi garanti etmez. Eval kataloğunu doğrudan listelemek, sınır durumları ve açıklama gerektiren brief’leri de demoya taşırdı.

## Taslakları en fazla üç eşzamanlı istekle üret

**Durum:** Uygulandı. [Doğrulama](PLAN.md#eşzamanlı-taslaklar-ve-örnek-kataloğu).

**Seçim ve gerekçe:** Her dil/varyant ayrı `POST /api/drafts` akışıdır. Tarayıcı hedefleri sırayla başlatır ve en fazla üçünü aynı anda yürütür; biri bitince sıradaki başlar. Altı taslaklı bir kampanya kabaca üçte bir sürede biter. Bir taslak başarısız olursa yeni istek başlamaz; çalışanlar biter ve hazır taslaklar korunur. Sınır, düşük Anthropic hız sınırlı hesaplarda `429` riskini ve aynı anda değişen kart sayısını küçük tutar.

**Alternatif ve bedeli:** Tek istekte bütün dilleri üretmek akışı ve onarımı karmaşıklaştırır; bir dilin hatası hepsini yeniden üretir. Sınırsız paralellik büyük kampanyalarda hız sınırına takılır. Sınırı sunucuda uygulamak birden fazla sekme için daha doğru olur; tek kullanıcılı demoda gerekmez.

## Arayüzü Insider One görsel diliyle uyumlu yap

**Durum:** Uygulandı. [Doğrulama](PLAN.md#insider-one-görsel-dili).

**Seçim ve gerekçe:** Renkler, yazı tipleri ve bileşen biçimleri [Insider One ürün demo sayfasındaki](https://insiderone.com/product-demo-hub/) uygulama görsellerinden çıkarıldı: sıcak krem zemin, koyu üst bar, kırmızı üst çizgili kartlar, hap biçimli gradyan düğmeler ve değişkenler için kırmızı etiketler. Figtree ve Red Hat Display, `@fontsource-variable` paketleriyle uygulamaya dahil edilir; demo çevrimdışı çalışır ve dış font servisine istek gitmez. Insider One logosu ve adı kullanılmaz; üst barda yalnızca uygulamanın adı yer alır. Boşluklar 4 px tabanlı tek bir ölçekten gelir: kontrol içi 4–8 px, ilişkili öğeler arası 12–16 px, gruplar arası 24 px, adım bölümleri ve eylem satırı arası 32 px. Yan yana düğmeler her zaman `gap` kullanan bir eylem satırındadır. A/B varyantları önizlemede ve düzenleme panelinde aynı renkle (A kırmızı, B mavi) gösterilir. Düğme ve tablo başlıkları Başlık Biçimindedir. Gönderim ekranındaki yedi durum sayacı sabit kalır; değeri 0 olanlar soluk gösterilir, böylece canlı güncelleme düzeni kaydırmaz. Gradyanın koyu ucu `#C8261F` seçildi; beyaz düğme metni 5,6:1 kontrastla WCAG AA sınırını geçer. Sınıf adları ve metinler değişmediği için akış ve testler aynı kalır.

**Alternatif ve bedeli:** Google Fonts bağlantısı bağımlılık eklemez, ancak her açılışta dış istek yapar ve çevrimdışı çalışmaz. Sayfadaki turuncu tonla beyaz metin 3,0:1 kontrastta kalır. Sol menülü bir uygulama kabuğu, tek iş akışlı bu demo için yeni gezinme düzeni gerektirir.

## Go derleme önbelleğini CI işi içinde paylaş

**Durum:** Yerelde doğrulandı. [Süre karşılaştırması](PLAN.md#go-derleme-önbelleğini-paylaş).

**Seçim ve gerekçe:** `GO_BUILD_CACHE_VOLUME`, `go vet`, `go build` ve Go testleri için aynı derleme önbelleğini bağlar. GitHub’ın geçici runner’ı volume’u yalnız kendi işi içinde kullanır. Go testleri `-count=1` ile her koşuda yeniden çalışır.

**Alternatif ve bedeli:** Koşular arasında önbellek taşımak soğuk derlemeyi de azaltabilir; aktarım süresi ve ek yönetim gerektirir. Önce aynı iş içindeki tekrarlanan derlemeyi kaldırıyoruz.

## Kampanya taslağını sunucuda sakla

**Durum:** Kabul edildi. [Kabul ölçütleri ve test planı](CAMPAIGN-WORKSPACE.md).

**Seçim ve gerekçe:** PostgreSQL’de kampanya kaydı ilerlemeyi, seçimi ve taslak metnini saklar. Sürüm kontrolü eski sekmenin üzerine yazmasını önler. Kampanya onayı ve gönderim mevcut kayıtlar üzerinden bağlanır; değişmiş taslak eski onayla gönderilemez. Vue her adım için ayrı adres gösterir; bu dar akışta yeni router bağımlılığı yoktur.

**Alternatif ve bedeli:** Tarayıcı depolaması daha küçük değişiklik olurdu; farklı tarayıcıda, API yeniden açıldığında veya gönderim bağlantısı kaybolduğunda tek otorite sağlamaz. Onay ve kuyruk motorunu baştan yazmak mevcut güvenlik, zamanlama ve yeniden deneme kontrollerini riske atardı.

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## İlk Vue dilimini Go üzerinden sun

**Durum:** Yerini başka karar aldı. [Nginx kararı](#vueyu-nginx-ile-sun) bu kararı yeniden ele alır.

**Seçim ve gerekçe:** Vue uygulamasını Docker içinde derle. Derlenmiş sayfayı ve API’yi tek Go servisiyle sun. Değerlendiren kişi tek port kullanır; sayfa API’ye aynı kaynaktan erişir. Sağlayıcı sınırında sahte dil modeli kullan. Sağlayıcılar aynı sunucu tarafı doğrulamasından geçsin.

**Alternatif ve bedeli:** Go ve Vue’yu ayrı servislerde çalıştırmak. Ayrı bir ön yüz geliştirme servisi değişiklikleri anında gösterir ancak ilk dilime ikinci bir servis ve API yönlendirme ayarı ekler. Yalnızca ön yüz geliştirme akışı bunu gerektirirse yeniden değerlendir.

## Vue’yu Nginx ile sun

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Vue’yu Docker içinde derle. Nginx derlenmiş dosyaları sunsun ve API isteklerini tek Go servisine iletsin. Tarayıcı tek dış porttan aynı kaynağa erişir; Go API için ayrı bir dış port gerekmez.

**Alternatif ve bedeli:** Vue dosyalarını Go ile sunmak bir servis ve proxy ayarı kazandırır, ancak istenen Nginx topolojisini sonraki dilime bırakır. Nginx seçilirse, içerik akışı eklendiğinde parçaların proxy’de beklemediğini tarayıcıda doğrula.

## API adresini Docker DNS ile yeniden çöz

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Nginx, Compose içindeki `api` servisinin adresini Docker DNS üzerinden takip eder. API kapsayıcısı yeniden oluşturulunca eski IP adresi kullanılmaz. İçerik akışı için proxy tamponlaması kapalı kalır.

**Alternatif ve bedeli:** API yeniden oluşturulduğunda Nginx’i de yeniden başlatmak statik adres çözümünü korur, ancak bağımsız API toparlanmasında çalışan tarayıcı bağlantısını keser. Dinamik çözümleme, API döndükten sonra Nginx yeniden başlatılmadan durum sorgusunun devam etmesini sağlar.

## Kod kontrollerini Docker üzerinden çalıştır

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Arayüzde Vue/TypeScript destekli ESLint, Prettier ve `vue-tsc`; sunucuda Go’nun yerleşik `go vet`, `gofmt` ve `go build` komutlarını kullan. Kök dizindeki `make check`, biçim kontrolü, lint, tip denetimi ve testleri yerel dil araçları olmadan çalıştırır. `vue-tsc`, önceki `tsc` kontrolünün kapsamadığı Vue şablonlarını da denetler.

**Alternatif ve bedeli:** Yalnızca Vite derlemesine veya editör tanılarına güvenmek, Vue şablon tiplerini tekrarlanabilir bir komutla doğrulamaz. Go için ayrı bir linter eklemek daha fazla kural sağlar; bu dilimde yerleşik analiz yeterli.

## Mevcut test imajını Compose da derleyebilsin

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#altyapı-dilimi-testleri-yalnız-docker-compose-ile-çalıştır).

**Seçim ve gerekçe:** Test Compose dosyası mevcut Dockerfile’ın `test` hedefini derleyebilsin. Doğrudan çağrı, `up --build --exit-code-from test` ile süitin sonucunu iletir; ayrı proje adı ve `down --volumes` demo kaynaklarını korur. `make test` geliştirici için otomatik temizlik yolunu korur.

**Alternatif ve bedeli:** Yeni bir kabuk betiği temizlik komutunu otomatikleştirir ama ikinci bir giriş noktası ve kabuk bağımlılığı ekler. İmajı elle `docker build` ile hazırlamak bir Compose ayarını azaltır; değerlendiricinin komut sayısını ve imaj etiketiyle ilgili hata olasılığını artırır.

## GitHub Actions’ta mevcut kontrol komutunu kullan

**Durum:** Kabul edildi. [İş akışı ölçütleri](SPEC.md#bonus-github-actions-ile-anahtarsız-doğrulama).

**Seçim ve gerekçe:** Tek GitHub-hosted Ubuntu işi, yerelde kullanılan Docker tabanlı `make check` komutunu çalıştırır. Yerel ve CI kontrolleri aynı kalır; ayrı test veya yayın yetkisi gerekmez. Bkz. [workflow sözdizimi](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax) ve [runner imajı](https://github.com/actions/runner-images/blob/main/images/ubuntu/Ubuntu2404-Readme.md).

**Alternatif ve bedeli:** Arayüz ve sunucu için ayrı işler paralel çalışabilir; ilk dilimde mevcut komutu parçalamak konfigürasyon ve bakım yükünü artırır. CI’ya yalnız `make test` koymak daha dar olur, ancak mevcut biçim, lint ve tip kontrollerini dışarıda bırakır.
