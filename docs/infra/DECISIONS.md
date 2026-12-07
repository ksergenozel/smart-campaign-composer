# Altyapı kararları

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
