# Altyapı kararları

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
