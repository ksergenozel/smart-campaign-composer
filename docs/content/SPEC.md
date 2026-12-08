# İçerik gereksinimleri

## Çekirdek gereksinimler

- SMS ve e-posta içeriği arayüzde parça parça görünür. Tamamlanan yapılandırılmış çıktı sunucuda doğrulanır.
- SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir. Tanımlı kişiselleştirme değişkenlerini destekle ve değişkenler yerine konduktan sonra uzunlukları doğrula.

## İlk dilim: Kitleden akan taslağa

**Hedef:** [Kitle önizlemesinden](../audience/SPEC.md) sonra, API anahtarı olmadan klavyeyle **İçerik** adımına geç ve doğrulanmış bir taslak gör.

### Kabul ölçütleri

- Kitle adımında **İçeriği oluştur** düğmesine klavyeyle ulaş ve `Enter` ile etkinleştir. Odak **İçerik** başlığına geçer. Kampanya isteği ve kitle sonucu korunur.
- SMS, e-posta konusu ve gövdesi tamamlanmadan önce ekranda parça parça görünür. Arayüz, parçaların geçici olduğunu belirtir. Sunucu tamamlanan yapılandırılmış çıktıyı doğruladıktan sonra arayüz taslağı tamamlanmış gösterir. SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir.
- **Geri** klavyeyle çalışır ve odağı Kitle başlığına döndürür. Akış sürüyorsa geri gitmek onu iptal eder; geç gelen parçalar ekranı değiştirmez. Tamamlanmış taslak geri gidince korunur. İstek veya segment değişirse önceki taslak kullanılmaz.

### Hata davranışı

- API hatası, yarıda kesilen akış veya geçersiz nihai çıktı durumunda kullanıcı **İçerik** adımında kalır. Kısmi içerik tamamlanmış taslak olarak gösterilmez. Kampanya isteği ve kitle korunur; kullanıcı **Tekrar dene** düğmesini klavyeyle etkinleştirerek yeni bir akış başlatabilir.

### Kapsam dışı

Taslak düzenleme, kişiselleştirme, gerçek Claude bağdaştırıcısı, önizleme ve onay, gönderim. Bunlar sonraki çekirdek işlerdir. Bu spec yeni teknoloji veya paket seçmez.

**Ertelenen bonus:** A/B varyantları; kullanıcı diline göre içerik.

## Claude dilimi: Kitle kuralı ve akan taslak

**Durum:** Kabul edildi.

**Hedef:** Claude’u mevcut kitle ve taslak üretim sınırlarına bağla. Önizleme, doğrulama, onay ve sahte gönderim kuralları korunur.

### Claude kabul ölçütleri

- `ANTHROPIC_API_KEY` boşsa Compose anahtarsız demoyu mevcut sahte üreticilerle açar. Anahtar `.env` üzerinden verildiğinde yalnız Go servisine iletilir ve kitle ile taslak üretimi Claude’a gider. Bir model hatası sahte sonuçla gizlenmez. Anahtar, sağlayıcının ham hata içeriği ve bağlantı bilgileri arayüze veya loglara yazılmaz.
- Claude kitle için yalnızca [mevcut koşul sözlüğünde](../audience/SPEC.md#kitle-dilimi-brief-kataloğu-kural-sözleşmesi-ve-seed) yapılandırılmış aday kural veya açıklama ihtiyacı döndürür. Belirsiz ve desteklenmeyen brief’te önizleme oluşturma; koşul düşürerek kitleyi genişletme. Go alanları, operatörleri ve değerleri doğrulamaya devam eder. Modelin çıktısı SQL, saat, sayaç veya alıcı listesi olarak kullanılmaz.
- Claude taslağında SMS, e-posta konusu ve gövdesinin parçaları mevcut NDJSON akışında model üretirken görünür. Geçici parçalar, onaylanabilir taslak değildir. Geçerli tamamlanma sinyalinden ve sunucu doğrulamasından sonra `done` gönderilir; SMS 160 ve e-posta konusu 80 karakter sınırında kalır. Sağlayıcıya yalnız kampanya isteği ve ilgili sistem yönergesi gider; PostgreSQL alıcı kayıtları ve kanal izinleri gönderilmez.
- `make test` anahtarsız çalışır. HTTP sağlayıcı sınırında test sunucusuyla geçerli kitle ve akış, ilk parçanın bitişten önce iletilmesi, açıklama isteği, geçersiz çıktı, kesinti ve iptal doğrulanır. Demo için canlı API çağrısı şart değildir.

### Claude hata davranışı

- Sağlayıcı reddi, `429`, zaman aşımı, eksik çıktı veya erken kapanma halinde geçerli sonuç varmış gibi davranma. Akış başlamadan genel API hatası, başladıktan sonra son `error` olayı döndür. Brief ve mevcut kitle sonucu korunur, kullanıcı klavyeyle tekrar deneyebilir.
- **Geri** veya tarayıcının iptali Claude isteğine iletilir. İptal edilmiş ya da tamamlanmamış akış onaya açılamaz. İstek ve yanıt boyutu ile bekleme süresi sınırlıdır.

### Claude kapsamı dışında

Kural dilini genişletme, yeni kitle verisi, kişiselleştirme, otomatik model geçişi, ücretli canlı model karşılaştırması ve gerçek SMS/e-posta. Model kimliği ve istemci seçimi uygulama planında kesinleşir.

## Kişiselleştirme dilimi: Ad ve soyadla son metni doğrula

**Durum:** Kabul edildi.

**Hedef:** Pazarlamacı SMS, e-posta konusu veya gövdesinde `{{first_name}}` ve `{{last_name}}` kullanabilsin. Yalnız doğrulanmış, alıcıya özel metin sahte sağlayıcıya ulaşsın.

### Kabul ölçütleri

- Yalnız `{{first_name}}` ve `{{last_name}}` desteklenir. İkisi de üç alanda, birden fazla kez kullanılabilir. Bilinmeyen veya bozuk yer tutucuyu sunucu model çıktısında ve düzenlenen şablonda reddeder. Düz metin çalışmaya devam eder. Claude, brief açıkça isimle hitap istiyorsa bu yer tutucuları kullanabilir; alıcı kayıtları Claude’a verilmez. Anahtarsız demoda değişkenleri önizlemede elle ekleyebilirsin.
- Sunucu onay isteğinde, [kitledeki ve ilgili kanala uygun](../audience/SPEC.md#kitle-dilimi-brief-kataloğu-kural-sözleşmesi-ve-seed) her alıcı için şablonu kendi kayıtlı ad ve soyadıyla doldurur. Metne eklenen ad ve soyad yeniden şablon olarak yorumlanmaz. SMS için en fazla 160, e-posta konusu için en fazla 80 Unicode karakter kabul edilir. Ekran, onay kontrolünden sonra kanal başına en uzun somut metnin uzunluğunu ve sınırını adları göstermeden gösterir. İki alan da birer kez kullanılmışsa bu, aynı kişinin ad ve soyadı toplamının en uzun olduğu sonucu verir; farklı kişilerin maksimumları birleştirilmez. Uygun alıcısı olmayan kanal için maksimum gösterilmez.
- Onay, geçerli şablonu olduğu gibi saklar. Düzenleme mevcut onayı ve hesaplanan uzunlukları geçersiz kılar. Hatalı onayda metin korunur ve kullanıcı klavyeyle düzeltebilir.
- Gönderim başlatılırken sunucu aynı kontrolü güncel ad, soyad ve kanal uygunluğuyla tekrar yapar. Başlatılan kişiselleştirilmiş işin son metni saklanır. Yeniden deneme veya yeniden başlatma alıcı adını ve soyadını yeniden okumaz. [Tekilleştirme](../delivery/DECISIONS.md#yeniden-deneme-ve-mesaj-tekrarını-ayrı-ele-al) aynı alıcı ve kanal için onay şablonuna değil, sağlayıcıya giden son metne bakar. E-postada konu ile gövde birlikte karşılaştırılır. Daha önce kabul edilmiş düz metin, yeni şablon aynı son metni üretirse tekrar gönderilmez. Eski işlerin durumu ve gönderim geçmişi korunur. Daha önce düz metin olarak onaylanan bir yer tutucu, yeni onay olmadan kişiselleştirme talimatı sayılmaz.

### Hata davranışı

- Uygun bir alıcıda kullanılan ad veya soyad eksikse ya da son metin ilgili sınırı aşıyorsa onayı kaydetme. Aynı hata gönderim başlatılırken ortaya çıkarsa gönderim ve iş kayıtları oluşmaz, sağlayıcı çağrılmaz. Arayüz hata türünü ve varsa hesaplanabilen maksimum uzunlukları kişisel veri göstermeden açıklar. Kullanıcı metni kısaltabilir veya yer tutucuyu kaldırıp yeniden onaylayabilir. Uygun olmayan kanal veya kullanılmayan ad/soyad alanı kontrolü engellemez.
- Uzunluk sınırını aşan metni kısaltma ve eksik değer için sessizce varsayılan hitap ekleme. Sıfır uygun alıcı normal sıfır iş sonucudur.

### Kapsam dışı

Başka değişkenler, koşullu şablonlar, serbest şablon motoru, alıcı bazında arayüz önizlemesi, kısmi gönderim, gerçek iletim ve yeni bağımlılık.

## Claude dilimi: Kitle koşullarının korunduğunu doğrula

**Durum:** İncelemeye açık.

[Mevcut katalogdan](../../backend/internal/audience/testdata/briefs.json) üç örnek kullan. Model ve ayar sabit: `claude-haiku-5-5`, `low`. Ürün davranışını, promptu veya kural dilini bu dilimde değiştirme.

| Katalog örneği | Beklenen sonuç |
| --- | --- |
| `case` | `200`. İstanbul, son 30 günde sepete ekleme var ve satın alma yok koşullarının üçü de korunur. Taze seed’de iki eşleşme, bir SMS ve bir e-posta uygunluğu görülür. |
| `ambiguous` | `422`. Kitle açıklaması istenir; önizleme kaydı oluşmaz. |
| `or-groups` | `422`. Gruplar arası **VEYA** desteklenmez; kısmi segment ve önizleme kaydı oluşmaz. |

- **Anahtarsız kanıt:** Sahte HTTP sağlayıcısı yalnız yanıtı belirler. Gerçek Go bağdaştırıcısı, PostgreSQL ve önizleme API’si çalışır. Başarıda kaydedilen kuralı ve kanal sayılarını; açıklama gerektiğinde kayıt ve kitle sayısı dönmediğini doğrula. Koşul dizisinin sırası başarıyı belirlemez; eksik, fazla veya değişmiş koşul başarı sayılmaz. Bu test modelin brief’i doğru yorumladığını ölçmez.
- **Canlı kanıt:** Ayrı çağrı onayı verilirse aynı üç sentetik brief’i taze ve izole Compose projesindeki önizleme API’sinden birer kez gönder. En fazla üç kitle isteği; taslak, onay, gönderim veya otomatik yeniden deneme yok. Beklenen koşulların tamamını, gerçek HTTP durumunu ve varsa eşleşme sayılarını kaydet. Geçerli biçimde olsa bile eksik veya fazla koşulu başarısızlık olarak raporla; sonucu gizlemek için tekrar çağrı yapma.
- **Teslim kaydı:** README, anahtarsız test ile canlı ölçümü ayrı gösteren, yayımlanabilir bir kanıta bağlanır. Model/ayar, katalog örneği ve beklenen/gözlenen sonuç bulunur. Anahtar, alıcı kaydı ve ham sağlayıcı hatası bulunmaz. Canlı çalışma onaylanmazsa bunu açıkça yaz; canlı doğrulama tamamlandı sayılmaz.

**Kapsam dışı:** Model karşılaştırması, yeni model/ayar, yeni prompt veya kural sözlüğü, ürün ekranı, e-posta/SMS gönderimi, ham oturumların düzenlenmesi veya yayın.
