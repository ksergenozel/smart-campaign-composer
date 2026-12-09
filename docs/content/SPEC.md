# İçerik gereksinimleri

## Çekirdek gereksinimler

- SMS ve e-posta içeriği arayüzde parça parça görünür. Tamamlanan yapılandırılmış çıktı sunucuda doğrulanır.
- SMS en fazla 160, e-posta konusu en fazla 80 karakter olabilir. Tanımlı kişiselleştirme değişkenlerini destekle ve değişkenler yerine konduktan sonra uzunlukları doğrula.

## Etkin dilim: Claude katalog eval’i

- Aynı sentetik brief’leri Haiku 5.5 low, Haiku 5.5 medium ve Sonnet 5.5 low ile çalıştır. Var olan 9 katalog girdisini değiştirme; 5 ek vaka yalnız eval girdisinde olsun. Önizleme kaydı, onay, alıcı verisi, gönderim ve yeni model istemi yok.
- Kitle puanı: mevcut ayrıştırıcıdan geçen koşulları ve şehir listelerini sırasız fakat eksiksiz karşılaştır. Sadece `ErrClarify` beklenen açıklama sayılır. Sağlayıcı hatası, model reddi ve düzeltme tükenmesi ayrı sonuçlardır.
- Her kabul beklenen brief için kitle sonucundan bağımsız tek Türkçe SMS/e-posta hedefi çalıştır. Böylece kitle hatası başka bir modelin taslak paydasını değiştirmez. İlk deneme ile düzeltme sonrası geçişi ayrı say; şablonu, ad sınırını, örnek adlarla oluşturulan 160/80 sınırını ve brief dışı teklif kontrolünü uygulamadan yeniden kullan. URL varlığını ayrı satır ölçütü olarak kaydet; bu sette URL istenmez.
- Varsayılan bütçe 1 USD. `YES=1` yoksa planı ve tahmini yazdır, API’ye bağlanma. Her gerçek model çağrısından (düzeltmeler dahil) önce bütçe kontrolü yap; bütçe yetmezse kısmi sonuçla dur. Token kullanımı bilinmiyorsa ücreti sıfır sayma. Yalnız eval konteynerine `.env` anahtarını geçir; test takımında ağ kullanımı yerel HTTP/SSE sunucusuyla sınırlı olsun.
- `eval/results/<tarih>-<etiket>.md` ve aynı adlı `.jsonl` dosyalarını üret. JSONL, deneme düzeyinde izinli alanları taşır (vaka kimliği, model/effort, süre, token, puan ve güvenli hata sınıfı); sağlayıcı gövdesi, taslak metni, düşünce blokları, başlıklar ve anahtar kayda girmez. Canlı sonucu commit’lemeden önce incele. Varsayılan model ancak ayrı onayla değişir.

## Etkin dilim: Claude sağlayıcı hatalarını ayır

- HTTP `400/401/403/404` için `502 llm_rejected`; `429`, `5xx`, ağ hatası veya zaman aşımı için `503 llm_unavailable`. Kitle ve henüz başlamamış taslak aynı JSON kodunu döndürür. Başlamış taslak HTTP durumunu değiştirmeden kodlu terminal NDJSON hatası verir.
- Sağlayıcı mesajı yanıta taşınmaz. Kullanıcıya kod başına sabit Türkçe mesaj gösterilir. Çağıran isteği iptal ederse mevcut iptal davranışı korunur; geçersiz çıktı, ret/kesilme ve düzeltme bütçesi mevcut yollarını kullanır. Bu dilimde log eklenmez.

## Etkin dilim: Ad yer tutucularını bağımsız kullan

- Yeni üretim ve onayda `{{first_name}}` ve `{{last_name}}` yalnız metin başı/sonu, Unicode boşluğu veya `, . ! ? : ; ( )` yanında kullanılabilir. İki yer tutucuyu boşlukla ayır. Düz ve kıvrık kesme işareti, tire, harf, rakam ve bitişik yer tutucu kabul edilmez. Düz metindeki `Ömer'e` geçerlidir.
- Kural SMS, e-posta konusu ve gövdesi için aynıdır. Claude’un tamamlanmış geçersiz çıktısı mevcut düzeltme döngüsüne girer. Pazarlamacı uzunluk kontrolünde ve onayda hangi alanı nasıl düzelteceğini görür; yeni onay kaydı oluşmaz.
- Alıcı adı yerine konduktan sonra 160/80 sınırları uygulanmaya devam eder. Önceden onaylanmış içerikler ve dondurulmuş işler değiştirilmez. Otomatik ek seçimi kapsam dışı.

## Üretilen taslakta teklif doğruluğu

- Sunucu, SMS, e-posta konusu ve gövdesindeki rakamla yazılmış yüzde ve tutarları brief’te arar. `%30`, `30 %` ve `yüzde 30` aynı değerdir; para birimleri birbirine çevrilmez. Düz sayılar (örneğin ürün adedi) bu kontrolün dışında kalır.
- Brief dışı değer üretilirse `done` gönderilmez. Claude’un normal biten geçersiz çıktısı mevcut `reset` ve düzeltme bütçesini kullanır. Pazarlamacının düzenlediği metni onaylarken teklif brief ile karşılaştırılmaz; şablon ve kişiselleştirilmiş uzunluk kontrolleri geçerlidir.
- Bu kontrol teklifin anlamını, yazıyla belirtilen sayıları veya tüm yerel sayı biçimlerini doğrulamaz. Nokta ve virgül kaldırılmaz ya da birbirine çevrilmez. Pazarlamacının onayı zorunludur.

## Etkin dilim: Geçersiz Claude kitle çıktısını düzelt

**Hedef:** [Kitle önizlemesinde](../audience/SPEC.md) yapısal veya kural doğrulamasından geçmeyen bir Claude çıktısını sınırlı sayıda düzelttir. Pazarlamacıya güvenli ve kullanılabilir bir sonraki adım ver.

- İlk istek ve en fazla iki düzeltme, tek kitle üretimi için en çok üç Claude çağrısıdır. Tümü 45 saniyelik tek üretim bütçesini paylaşır; SDK’nın otomatik yeniden denemesi kapalı kalır. Kullanıcının açıkça yeniden denemesi yeni bir bütçe başlatır.
- Yalnız tamamlandığı bildirilen fakat geçersiz JSON, sonuç sözleşmesi veya segment kuralı döndüren yanıt düzeltilir. Sunucu özgün brief’i ve kendi doğrulamasından gelen kısa nedeni kullanır; örneğin `2. koşul: gün sayısı 1–365 olmalı`. Modelden gelen ham çıktı, sağlayıcı hata gövdesi, SQL, kişisel veri ve alıcı bilgisi geri beslenmez. Yeni aday tüm koşullarıyla tekrar doğrulanır. Uygulama koşul silmez, değer düzeltmez veya sahte kitleye geçmez.
- Geçerli sonuç ilk fırsatta normal yoldan önizleme oluşturur. Geçersiz adaylar saklanmaz; yalnız ilk geçerli segment ve ilk istekte belirlenen referans anı kullanılır. Geçerli `clarify` hangi çağrıda gelirse gelsin durur ve mevcut `422` yolunu kullanır. Sağlayıcı reddi, kesinti, zaman aşımı, `429`, `max_tokens` veya iptal yeni düzeltme başlatmaz. Geçersiz adaylar ya da iptal önizleme oluşturmaz.
- Üç geçersiz yanıt sonunda API `502` ile sabit `audience_repair_exhausted` kodunu döndürür. Arayüz Brief adımında kalır: **“Geçerli bir hedef kitle oluşturamadık. Kampanya isteğin korundu.”** Kullanıcı brief’i düzenleyebilir veya **Tekrar dene** ile yeni bir istek başlatabilir. Beklerken tek ve dürüst bir durum gösterilir; mevcut JSON yanıtı ara denemeleri bildirmez. Basılı düğme yeni istek başlatmaz, sayfa terk edilirse bekleyen istek iptal edilir.

**Kapsam dışı:** Anlamsal doğruluğu garanti etme, desteklenen kural dilini genişletme, canlı Claude çağrısı, anahtarsız katalog davranışı, model ve bağımlılık değişikliği. Akan içerik ikinci dilimdir; her dil/varyant için ayrı üç çağrı sınırı, önceki geçici parçaları temizleme ve tamamlanmış taslakları koruma orada ele alınır.

## Etkin dilim: Geçersiz akan Claude taslağını düzelt

**Hedef:** [Kitle çıktısındaki](#etkin-dilim-geçersiz-claude-kitle-çıktısını-düzelt) hata sınıflandırmasını ve çağrı bütçesini içerik akışına taşı; metin üretildikçe görünmeye devam etsin.

- Bir `/api/drafts` isteği tek dil/varyant üretir. İlk çağrı ve en fazla iki düzeltme, **tek 45 saniyelik süre** ve **en çok üç Claude çağrısı** paylaşır. Bir dilin B taslağındaki hata, A taslağı veya başka bir dil için yeni çağrı başlatmaz. SDK otomatik tekrar yapmaz. Anahtarsız üretim değişmez.
- Sağlayıcının başarıyla bitirdiği ancak yapısı veya şablonu geçersiz olan çıktı düzeltilir: eksik/tekrarlı alan, yanlış tür, bozuk JSON, boş metin, geçersiz yer tutucu veya 160/80 şablon sınırı. Özgün brief, dil, varyant ve şema aynıdır; yalnız doğrulayıcının sabit ve güvenli son nedeni eklenir. Ham model yanıtı, sağlayıcı hatası veya alıcı bilgisi geri beslenmez. Kişiselleştirilmiş gerçek alıcı uzunlukları mevcut onay/başlatma kontrolünde kalır.
- Kesinti, `429`, ret, `max_tokens`, süre aşımı, yanıt/alan boyutu sınırı, yazma hatası veya kullanıcı iptali yeni düzeltme başlatmaz. Ayrıştırma hatası erken görülse bile sağlayıcının normal bitişi doğrulanmadan yeniden çağrı yapılmaz.
- Aynı NDJSON isteği içindeki `reset` olayı, sonraki çağrıdan önce yalnız o hedefin üç geçici alanını temizler. UI **“Taslak doğrulanamadı, yeniden hazırlanıyor…”** durumunu gösterir; sonraki parçalar eski metne eklenmez. Başka dil veya varyantın tamamlanmış taslağı korunur. Yalnız geçerli son aday `done` olur ve onaya girebilir.
- Üç aday da geçersizse güvenli bir son hata kodu döner. Süreç İçerik adımında durur; geçici metin kaydedilmez. Arayüz hatalı dil/varyantı belirtir ve **Bu taslağı tekrar dene** ile yalnız eksik hedeflerden devam eder. **Kitleye dön** ve sayfadan ayrılma etkin isteği iptal eder; geç olaylar görünümü değiştirmez.

**Kapsam dışı:** Gerçek alıcıya göre üretim sırasında doğrulama, otomatik model değişimi, canlı Claude çağrısı, yeni bağımlılık, kitle davranışı, yayın ve CI değişikliği.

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

**Bonuslar:** [Alıcının diline göre içerik](#bonus-alıcının-diline-göre-içerik) ve [A/B varyantları](#bonus-ab-varyantları) ayrı dilimlerde ele alınır.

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

## Etkin dilim: Claude model ve effort ayarı

- `ANTHROPIC_MODEL` boşsa `claude-haiku-5-5`; `ANTHROPIC_EFFORT` boşsa `low` kullanılır. İkisi de yalnız Go servisinin başlangıç ortamından okunur, arayüze gösterilmez.
- Effort yalnız `low`, `medium` veya `high` olabilir. Başka değer API başlamadan açık bir hatayla reddedilir. Model adı yerelde doğrulanmaz; sağlayıcı reddederse mevcut `llm_rejected` yolu kullanılır.
- Anahtarsız demo ve testler bu değişkenlerden bağımsız kalır.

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

**Durum:** Kabul edildi.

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

## Bonus: Alıcının diline göre içerik

**Durum:** Kabul edildi ve uygulandı. [Doğrulama](PLAN.md#tamamlanan-dilim-alıcının-diline-göre-içerik).

- Kitle ekranı kayıtlı dil tercihine göre SMS ve e-posta uygunluk sayılarını gösterir. Dili bilinmeyenleri ayrı sayar. Bir kişi iki kanala da uygun olabilir; kanal sayılarını kişi sayısı gibi toplama. İsim, şehir veya brief üzerinden dil tahmin etme. Dil tercihi kitle kuralını değiştirmez; yalnız içerik yönlendirmesinde kullanılır.
- Pazarlamacı kitleden içerik adımına geçmeden önce üretilecek dilleri seçer. Seçilmeyen, bilinen dil grubu varsa açıkça **Gönderme** veya **Yedek dilde gönder** seçer. Yedek metin ayrı bir gönderim değildir. Seçilen dillerden biri kullanılabilir veya yalnız yedek olarak yeni bir dil üretilebilir. Dili bilinmeyenler varsayılan olarak kapsam dışıdır; pazarlamacı onları ayrıca dahil ederse aynı yedek dili alırlar. Yedek dil seçilmeden bilinmeyenleri dahil etme.
- Örnek: Türkçe ve Fransızca üretilip **Gönderme** seçilirse İtalyanca tercihli alıcıya iş oluşturulmaz. İngilizce açıkça yedek seçilirse bu alıcı onaylı İngilizce metni alır. İngilizce tercihli alıcı bulunması gerekmez. Dili bilinmeyenler için ayrı dahil etme kararı geçerlidir. Alıcının tercihine uygun seçilmiş dil varsa yedekten önceliklidir.
- Claude her gereken dil için aynı brief’ten SMS, konu ve gövde üretir; yedek dil zaten seçiliyse bir kez üretilir. Her taslağı mevcut akış gibi parça parça göster ve sunucuda doğrula. Claude’a yalnız brief ve hedef dil ile üretim yönergesi gider; alıcı bilgileri ve kanal sayıları gitmez. Anahtarsız mod aynı yolları sahte metinlerle çalıştırır. Başarısız veya iptal edilmiş taslak onaya girmez. Aynı brief, kitle ve seçimle tekrar denemede tamamlanmış diller korunur; bağlam değişirse önceki sonuç yeni onaya kullanılamaz.
- Onay ekranı düzenlenebilir metinleri, hangi grubun hangi dilde alacağını ve kapsam dışında kalan kanal sayılarını gösterir. Tek açık onay, gösterilen metinlerin tamamını ve yönlendirme seçimini sabitler. Metin veya yönlendirme değişirse yeniden onay gerekir. Sunucu bilinmeyen dil kodunu, eksik taslağı ve açık seçim gerektiren eksik yönlendirmeyi reddeder. SMS ve e-posta konusu sınırlarını, doğrudan ve yedek dil alan izinli alıcılar için kişiselleştirme sonrası uygula. Sıfır uygun alıcıda iş oluşturma.
- Hemen gönderimde ve zamanlama anında onaylı kural ve referans zamanıyla alıcıları yeniden bul, izinleri, güncel dil tercihlerini ve onaylı yönlendirmeyi uygula. Başlangıçta yeni bir bilinen dil grubu ortaya çıkarsa ve onayda kalan diller için karar yoksa yeni önizleme ve onay iste; iş oluşturma. Kapsam dışı dil gruplarına iş oluşturma ve bunları işçinin **Atlandı** sayacına katma. Oluşan işte son metni sabitle; plan saati veya yeniden deneme geldiğinde yeniden çeviri veya dil seçimi yapma. İşçi her denemeden önce güncel kanal uygunluğunu kontrol etmeye devam eder.

**Kapsam dışı:** Alıcı başına dil tahmini, dil grubu başına ayrı yedek, otomatik çeviri, gerçek sağlayıcı ve ayrı onaysız canlı Claude çağrısı. [A/B varyantları](#bonus-ab-varyantları) ayrı dilimde ele alınır.

## Bonus: A/B varyantları

**Durum:** Kabul edildi ve uygulandı. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-ab-varyantları).

- A/B isteğe bağlıdır. Kapalıyken mevcut tek taslak, dil yönlendirme, onay ve gönderim akışı değişmez. Açıkken Claude, onaylanacak her hedef dil için **A** ve **B** SMS, e-posta konusu ve gövdesini aynı brief’ten üretir. Buna yalnız yedek olarak kullanılan dil de dahildir. B farklı bir ifade veya çağrı kullanabilir; teklif, koşullar ve gerçek bilgiler iki varyantta aynı kalır. Model alıcı verisini veya kanal sayılarını almaz. Anahtarsız mod ayırt edilebilir sahte metinler üretir.
- Akış her parçanın dilini ve varyantını ayırt eder. Tüm gereken taslaklar doğrulanmadan onaya geçilmez. Bir taslak başarısız olursa tamamlanmış dil/varyant çiftleri korunur; yeniden deneme eksik olanları üretir. **Geri** etkin akışı iptal eder. Brief, kitle, seçilen diller veya A/B seçimi değişirse eski sonuç ve onay yeni bağlamda kullanılamaz.
- Pazarlamacı iki varyantın metinlerini ve ortak dil yönlendirmesini klavyeyle inceleyip düzenler. Tek onay bunların tamamını değişmez olarak kaydeder. Eksik, yinelenmiş veya fazladan dil/varyant çiftini ve aynı dilde üç alanı da birebir aynı olan A ve B’yi reddet. Mevcut yer tutucu kuralları geçerlidir. Onayda her uygun alıcı ve kanal için iki olası nihai metni kontrol et; sınır aşan metni kısaltma. Geçersiz onay kayıt bırakmaz. Düzenleme yeniden onay gerektirir.
- Hemen gönderim veya zamanlama anında onaylı dile yönlendirilen ve en az bir kanala uygun alıcıları kişi bazında böl. **A ve B’nin kişi sayısı toplamda ve her hedef dilde en fazla bir farklı olsun.** Yedek dile yönlendirilenler o hedef dilin grubundadır. Tek kişili grupta yalnız bir varyant gider. Sıfır alıcıda iki grup da boştur. Aynı kişi iki kanala uygunsa ikisinde de aynı varyantı alır. Kampanya dışındaki dil grupları bölüme dahil olmaz.
- Her işte atanan varyant ve kişiselleştirilmiş son metin, gönderimle aynı işlemde saklanır. Atanan metni iş oluştururken tekrar doğrula; hata varsa hiçbir iş açma. Aynı onayla eşzamanlı veya tekrarlanan başlatma yeni atama yapmaz. Zamanı gelen iş ve yeniden deneme kayıtlı metni kullanır. Güncel kanal uygunluğu, hız sınırı, yeniden deneme ve **nihai içeriğe göre** tekilleştirme kuralları değişmez; A/B etiketi tekilleştirmeyi geçersiz kılmaz.
- Canlı gönderim ekranı mevcut toplamları ve A/B için ayrı iş sayaçlarını gösterir. **Kuyrukta**, **İşleniyor**, **Yeniden deneme bekliyor**, **Gönderildi**, **Başarısız**, **Sonucu belirsiz** ve **Atlandı** birbirinden ayrılır. Gönderim toplamları A ve B toplamıyla eşleşir. Sayaçlar kişi sayısı veya etkileşim ölçüsü değildir. Zamanlanmış ve hemen gönderimli klavye provalarında, yeniden başlatma, aynı alıcıya iki kanal, tek/sıfır alıcı ve yeniden deneme davranışlarını gerçek PostgreSQL ve sahte sağlayıcıyla doğrula.

**Kapsam dışı:** Özel bölüşüm oranı, ikiden fazla varyant, dil veya kanal başına ayrı varyant ataması, açılma/tıklama/dönüşüm takibi, kazanan seçimi, gerçek mesaj ve ayrı onaysız canlı Claude çağrısı.
