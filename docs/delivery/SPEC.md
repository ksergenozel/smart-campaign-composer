# Gönderim gereksinimleri

## Çekirdek gereksinimler

- Onaylı mesajları bir kuyruk üzerinden asenkron olarak sahte sağlayıcıya gönder. Yalnızca ilgili kanalda izni olan kullanıcıları dahil et.
- Kanal başına saniyede en fazla 100 mesaj gönder. Yeniden deneme davranışını tanımla ve yinelenen gönderimleri önle. Sahte sağlayıcı hata, gecikme ve `429` üretebilmeli.

## Etkin dilim: Gönderim işçisi sahipliği

- Aynı PostgreSQL veritabanında yalnız advisory lock sahibi süreç kuyruk toparlanması ve yeni sağlayıcı çağrısı başlatır. Diğer süreçler yaklaşık saniyede bir dener ve API isteklerini işlemeye devam eder. Normal kapanmada sahip yeni iş almayı bırakır, devam eden çağrıları ve sonuç yazımlarını bekler, sonra kilidi bırakır.
- Kilit özel PostgreSQL oturumunda tutulur. Ping bağlantı kaybını tespit edince eski süreç yeni iş almayı durdurur ve tekrar kilit arar. Zorunlu bağlantı kaybında daha önce başlamış çağrı geri alınamaz; yeni sahip devralırken bu çağrı hâlâ bitebilir. Aynı iş için sağlayıcı idempotency anahtarı korunur. Geç sonuç, yeni sahibin tamamladığı işi geri açmamalıdır.
- Kilit bekleyen sağlıklı süreç kendi bekleme döngüsünü canlı bildirir; bu, uzaktaki sahibin gönderimleri ilerlettiğinin kanıtı değildir. Süreçler arası heartbeat ve harici sağlayıcıya uzanan fencing kapsam dışıdır.

## Etkin dilim: Sağlayıcı idempotency sınırı

- Sağlayıcı aynı `JobID` için yalnız bir kabul kaydeder. Mock’un kabul tablosu kalıcıdır ve uygulama kuyruk tablolarından ayrıdır. Sağlayıcı uygulama makbuzu veya kuyruk durumu yazmaz. `Status(ctx, jobID)` kabulü, kabul bulunmamasını ve sorgu hatasını ayırır.
- Worker başarılı cevap veya doğrulanmış kabul için uygulama makbuzu yazar ve işi `sent` yapar. Belirsiz çağrı veya yeniden başlatma sonrası tekrar göndermeden önce sağlayıcıya sorar. Sorgu başarısızsa kabul yokmuş gibi davranmaz; son denemede sonuç öğrenilemiyorsa `uncertain` yazar. İzin, aynı içerik tekilleştirmesi ve üç çağrı bütçesi korunur.
- Worker `429` cevabından sonra iş ve kanal tarihlerini aynı işlemde kaydeder. Yazım hatasında etkilenen kanalda yeni çağrı başlamaz; diğer kanal devam edebilir. Worker kaydı oluşturmadan süreç zorla ölürse, cevaptaki bekleme süresi kaybolabilir. Kaydedilmiş bekleme yeniden başlatmada korunur.

## Etkin dilim: Varsayılan mock’ta düşük oranlı hata

- Boş `MOCK_DELIVERY_SCENARIO`: iş ve deneme kimliğine göre yaklaşık %3 `503`, %1 `429`, kalanında başarı ve 50–300 ms gecikme. `none` aynı gecikmeyle hatasız çalışır. `random` ve `retry-and-reject` değişmez. Küçük kampanyada hata garantisi yoktur.
- Sabit sonuç bekleyen tarayıcı, zamanlanmış yeniden başlatma ve hız provaları `none` kullanır. Yeni ortam değişkeni, sağlayıcı ayrımı veya yeniden deneme değişikliği yoktur.

## Etkin dilim: Kanal başına sınırlı paralel gönderim

- Tek API sürecinde SMS ve e-posta ayrı dispatch edilir. Kanal başına en fazla 32 sağlayıcı çağrısı aynı anda çalışır; yeniden denemeler dahil, kayan hiçbir bir saniyede 100’den fazla çağrı başlamaz. Boşta kalan hız hakkı birikmez. Bir saniyelik açılış beklemesi korunur.
- Varsayılan başarılı mock çağrısı iş/deneme kimliğine göre deterministik 50–300 ms sürer. Hata senaryolarının sonuçları korunur. Temiz Compose’da sürekli hazır 1.000’er SMS ve e-posta işiyle, hata olmadan kanal başına 90–100 başarılı mesaj/s hedeflenir. Minimum hız yalnız ayrı Compose ölçümünde değerlendirilir. Normal Go testinde 2.000 işin tamamlanması, tek deneme, kanal başına 32 eşzamanlı çağrı ve kayan bir saniyede 100 başlangıç üst sınırı doğrulanır; genel takılma sınırı performans hedefi değildir.
- Aynı alıcı, kanal ve nihai içerik için iki iş eşzamanlı sağlayıcıya gitmez. Kabul varsa sonraki iş atlanır. Güncel izin, iş başına üç deneme, kalıcı kabul ve kanal bazlı `Retry-After` korunur. Bekleme kaydedildikten sonra yeni çağrı başlamaz; başlamış çağrılar geri alınmaz.
- Depolama hatasından toparlanmadan önce dispatcher’lar durur ve devam eden çağrılar biter. Gerçek sağlayıcı, çoklu API süreci ve üretim kapasitesi garantisi kapsam dışı.

## Etkin dilim: 429 beklemesini kanal genelinde uygula

- Sahte sağlayıcı pozitif `Retry-After` içeren `429` döndürdüğünde, o kanalda hiçbir kampanya yeni sağlayıcı çağrısı başlatmaz. Diğer kanal bekleme sürerken hazır işlerini normal hız sınırıyla işler. Süre dolduğunda bekleyen işler normal akışa döner.
- Kanalın bekleme bitişi PostgreSQL’de yanıt verilmeden önce işin bekleme bitişiyle aynı işlemde saklanır. Daha geç bir bitiş kısaltılmaz. API/işçi yeniden başlatıldığında bekleme korunur. Son denemede alınan `429` da kanalı bekletir; o iş için dördüncü deneme açılmaz.
- Yazma başarısızsa işlem iki kaydı da değiştirmeden geri alınır ve mevcut geçici `503` yolu kullanılır. Henüz çağrılmayan işler beklerken deneme hakkı tüketmez. `Retry-After` içermeyen hatalar kanal beklemesi oluşturmaz.
- Kapsam dışı: gerçek sağlayıcı, çoklu işçi, arayüz ve API değişikliği. Mevcut izin, tekilleştirme ve iş bazlı geri çekilme kuralları korunur.

## Belge ölçütü: Tekilleştirme ve ret

Kök karar özeti, yalnız kabul edilmiş aynı alıcı, kanal ve nihai içeriğin sonraki gönderimi engellediğini belirtir. Geçici veya kalıcı ret tek başına kabul sayılmaz. Kod, yeniden deneme politikası ve arayüz değişmez.

## Gönderim dilimi: Tekrarlanabilir karma hata senaryosu

`MOCK_DELIVERY_SCENARIO=random` yalnız isteğe bağlı demoda çalışır. İş kimliği ve deneme numarası sabitken sonuç ve 200–900 ms gecikme sabittir; çağrı sırası ve yeniden başlatma sonucu değiştirmez. Yaklaşık %5 geçici 503, %5 429, kalanında başarı vardır. 429 beklemesi, üç deneme sınırı ve kabul kaydı korunur. `retry-and-reject` değişmez; boş ayarın güncel davranışı [varsayılan mock diliminde](#etkin-dilim-varsayılan-mockta-düşük-oranlı-hata) tanımlanır. Küçük kampanyada hata görülmesi garanti edilmez; ağ sağlayıcısı veya paralel işçi eklenmez.

## İlk dilim: Onaylı kampanyayı sahte sağlayıcıya gönder

**Hedef:** [Önizleme ve onaydan](../approval/SPEC.md) sonra klavyeyle **Gönderim** adımına geç ve sahte teslimatı izle.

### Kabul ölçütleri

- **Gönderimi başlat**, yalnızca ekrandaki sürüm onaylıysa kullanılabilir. `Tab` ve `Enter` ile açıkça etkinleştirilir. İstemci yalnızca onay kimliğini gönderir; sunucu metni ve segmenti kendi değişmez onay kaydından alır.
- Sunucu, onaylı segmente uyan sahte alıcıları belirler ve her kanal için izni ayrı kontrol eder. Örnek kampanyada SMS ve e-posta teslimatı gösterilebilir; izinsiz kanala ve segment dışındaki alıcıya iş açılmaz. İzinli alıcı yoksa sıfır iş ve açıklayıcı durum gösterilir.
- İstek sağlayıcı sonucunu beklemeden döner. İşçi, kuyruktaki işleri arka planda sahte sağlayıcıya iletir; gerçek mesaj gönderilmez. Arayüz, **Gönderim** başlığına odaklanır ve sunucudan gelen **Kuyrukta**, **Gönderildi** ve varsa **Başarısız** sayılarını sayfa yenilemeden gösterir.
- Aynı onay kimliğiyle tekrar başlatma mevcut gönderimi döndürür ve ikinci kez iş oluşturmaz. Gönderim başladıktan sonra geri gezinmek gönderimi geri almaz.

### Hata davranışı

- Eksik veya bilinmeyen onayla iş oluşturulmaz. Başlatma isteği başarısız olursa önizleme ve onay bilgisi korunur, hata gösterilir ve klavyeyle yeniden denenebilir. Sağlayıcı hatası **Gönderildi** olarak gösterilmez.

### Kapsam dışı

Bu ilk dilimde yalnızca sahte sağlayıcı ve mevcut örnek veri ile uçtan uca gönderim gösterilir. Kalıcı kuyruk, kanal başına 100 mesaj/s sınırı, sınırlı yeniden deneme, denemeler arası teslimat tekilleştirmesi ve sağlayıcının `429` senaryoları sonraki çekirdek güvenilirlik dilimine aittir. Ölçümler ve sağlık kontrolü [takip diliminde](../tracking/SPEC.md) tamamlanır.

**Bonus:** [Zamanlanmış gönderim](#bonus-tek-seferlik-zamanlanmış-gönderim) ayrı dilimde ele alınır.

## Kalıcılık dilimi: Onaylar ve gönderim

**Hedef:** İlk demodaki beş adımı koru. Onayları, gönderim işlerini ve durumlarını [ana PostgreSQL veritabanında](../DECISIONS.md#ana-veritabanı-olarak-postgresql-kullan) sakla.

### Kalıcılık kabul ölçütleri

- Go servisi yeniden başlatılınca kaydedilmiş onay, aynı kimlikle gönderim başlatmak için kullanılabilir. Bekleyen işler işlenmeye devam eder; gönderim kimliği ve tamamlanmış işlerin durumu korunur.
- Yeniden başlatmada sağlayıcıya iletilmiş olabilecek ve sonucu kaydedilmemiş iş belirsiz olarak işaretlenir; otomatik gönderilmez ve gönderildi sayılmaz. Mevcut durum yanıtında bu iş `failed` toplamına girer.
- Aynı onayla eşzamanlı başlatma istekleri aynı gönderim kimliğini döndürür. İstekleri servis yeniden başladıktan sonra tekrarlamak yeni iş oluşturmaz.
- `docker compose up` ek kurulum veya API anahtarı istemeden demoyu başlatır. `make test`, geçici gerçek PostgreSQL üzerinde kalıcılık ve eşzamanlı başlatma davranışını Docker içinde doğrular.

### Kalıcılık hata davranışı

- Bir gönderim ve ona ait işler eksik kaydedilirse başlatma başarılı sayılmaz. Veritabanına ulaşılamadığında sunucu güvenli bir hata döndürür; arayüz düzenlenen metni korur.

### Kalıcılık kapsamı dışında

Mevcut sahte kitle ve arayüz akışı korunur. Davranışsal hız sınırı, sağlayıcı hataları ve `429`, sınırlı yeniden deneme, sağlayıcı kabul edip sonuç kaydedilemediğinde yeniden denemeler arası tekilleştirme bir sonraki gönderim dilimine aittir. Onaylanan tablo sınırları için bkz. [kalıcı gönderim modeli](DECISIONS.md#onay-gönderim-ve-işi-ayrı-kaydet).

## Güvenilirlik dilimi: Hız sınırı ve güvenli yeniden deneme

**Durum:** Kabul edildi.

- SMS ve e-posta için ayrı ayrı, herhangi bir kayan bir saniyelik aralıkta en fazla 100 sağlayıcı çağrısı başlar. İlk çağrılar ve yeniden denemeler aynı kanal sınırına tabidir. Sınır, gönderim başına değil kanal başına uygulanır; uygulama yeniden başlayınca aşılmaz. Bu bir üst sınırdır, asgari hız taahhüdü değildir.
- Sahte sağlayıcı, başarı, gecikme, geçici hata, kalıcı ret, `429` ve mesaj kabul edildikten sonra yanıtın kaybolduğu senaryoları belirlenebilir biçimde üretir. Varsayılan demo gerçek mesaj göndermez ve API anahtarı istemez.
- İş başına en fazla üç gönderim çağrısı yapılır (ilk çağrı ve iki yeniden deneme). Geçici hata ve zaman aşımında sonraki deneme sırasıyla en az 1 ve 2 saniye bekler; `429` geçerli bir `Retry-After` ile daha uzun bekleme istiyorsa ona uyulur. Kalıcı ret tekrar denenmez. Deneme sayısı ve bekleme süresi yeniden başlatmada sıfırlanmaz. Bekleyen denemeler kuyrukta görünür.
- Aynı işin her çağrısında aynı teslimat anahtarı kullanılır. Sahte sağlayıcı kabulü kalıcı kaydeder; yanıt kaybı veya yeniden başlatma sonrası aynı anahtar ikinci bir teslimat üretmez. Son denemenin sonucu belirsizse var olan kabul kaydı okunarak sonuç belirlenebilir; yeni gönderim çağrısı yapılmaz.
- **Onaylar arası kural:** Aynı alıcıya aynı kanaldan, gönderilecek son içerik birebir aynıysa ve sağlayıcı bu içeriği daha önce kabul ettiyse ikinci işi **Atlandı** olarak göster. E-postada konu ve gövde birlikte karşılaştırılır. İçerik veya kanal farklıysa ya da önceki iş kabul edilmediyse bu kural yeni işi engellemez. Atlanan iş yeni teslimat, başarısız iş veya uygun alıcısı olmayan gönderim sayılmaz.
- `make test`, gerçek PostgreSQL ve sahte sağlayıcıyla hız sınırını, bekleme kurallarını, deneme sınırını ve kaybolan yanıt sonrası tek kabulü doğrular. Mevcut **İlk dilim** bölümündeki onay ve kanal izni kuralları korunur.

**Kapsam dışı:** Bilinçli tekrar gönderim işlemi, gerçek sağlayıcılar, birden çok işçi, kampanya geçmişi, yeni kitle verisi ve bonuslar. Bu dilimde süreye bağlı otomatik istisna, arayüz düğmesi veya API ile tekrar gönderim seçeneği yoktur. Ölçümler ve uygulama sağlık kontrolü [takip dilimine](../tracking/SPEC.md) aittir.

## Gönderim dilimi: Denemeden önce kanal iznini denetle

**Durum:** Kabul edildi.

- Kuyruğa iş yazarken yapılan izin ve iletişim bilgisi denetimini koru. İlk sağlayıcı çağrısından ve her yeniden denemeden önce ilgili alıcının mevcut kanal iznini ve boş olmayan iletişim bilgisini tekrar denetle. Kayıt silinmişse veya koşullar sağlanmıyorsa sağlayıcıyı çağırma, yeni deneme hakkı tüketme.
- Uygunluğunu kaybetmiş işi mevcut **Atlandı** durumuyla sonlandır. Canlı ekran ve kanal başına ölçümler onu başarısız ya da gönderildi saymasın. Diğer uygun kanal ilerlesin. İzin geri gelirse atlanan iş kendiliğinden yeniden açılmasın.
- Aynı iş için sağlayıcının daha önce kabul ettiği mesaj, yanıt kaybı veya yeniden başlatma sonrasında da **Gönderildi** sayılır. Yeni çağrı yapılmaz. Depolama okunamıyorsa izin var kabul etme; mevcut toparlanma yolunu kullan.
- Karar noktası deneme hakkının ayrıldığı andır. O noktadan önce veritabanına kaydedilen değişiklik yeni çağrıyı engeller. Başlamış bir sağlayıcı çağrısını geri alma, alıcıları yeniden segmentleme ve onaylı metni yeniden oluşturma kapsam dışıdır.
- `make test`, gerçek PostgreSQL’de ilk deneme öncesi ve yeniden deneme beklerken izin kaybını, iletişim bilgisi yokluğunu, diğer kanalın ve mevcut kabulün korunmasını doğrular. Anahtarsız tarayıcı provası atlanan ve gönderilen işi aynı gönderimde ayırt eder.

**Kapsam dışı:** Yeni durum veya izin yönetimi ekranı, yeni sağlayıcı, çoklu işçi, `429` sonrasında kaybolan bekleme süresi. Bu son konu ayrı [gönderim dilimidir](#gönderim-dilimi-kapanmada-429-beklemesini-koru).

## Gönderim dilimi: Kapanmada 429 beklemesini koru

**Durum:** Tarihsel. Sağlayıcı tarafındaki yazımın yerini [işçi tarafındaki yazım](#etkin-dilim-sağlayıcı-idempotency-sınırı) aldı.

- Sahte sağlayıcı bir işe `429` döndürmeden önce sağlayıcının istediği en erken yeniden deneme zamanını kalıcı olarak kaydeder. İşçi sonucu henüz kaydetmeden kapanırsa veya sonuç yazımı başarısız olursa, toparlanma sonrasında bir sonraki çağrı kaydedilen zamandan önce başlamaz.
- Bekleme, sağlayıcı süresiyle mevcut uygulama geri çekilmesi arasındaki daha geç tarihten önce bitmez. Normal sonuç yazımı veya toparlanma, daha geç kayıtlı bir zamanı kısaltmaz. Bekleme yalnız ilgili işi etkiler; kuyruğun hazır diğer işleri çalışabilir.
- `429` bir kabul değildir. Deneme bütçesi, sabit iş kimliği, kanal hızı, izin denetimi ve mevcut kabulün korunması değişmez. Üçüncü başarısız çağrıdan sonra dördüncü çağrı yapılmaz.
- Bekleme yazımı başarısızsa sahte sağlayıcı kaydedilmiş bir `429` bildirmez; hata mevcut geçici depolama davranışına gider. Bekleme yazımı bir kabul kaydı oluşturmaz; varsa önceki kabul normal toparlanma kuralıyla korunur. Garanti, sahte sağlayıcının döndürdüğü `429` yanıtları için geçerlidir; harici sağlayıcı desteği kapsam dışıdır.
- `make test` gerçek PostgreSQL’de `429` döndükten ve işçi sonucu yazmadan önce işçiyi durdurur. Yeni işçi aynı işi erken çağırmaz; doğru zamanda ve kalan bütçeyle aynı iş kimliğini kullanır. Normal `429` senaryosu ve kayıp kabul yanıtı testleri geçmeye devam eder.

**Bu tarihsel dilimin kapsamı dışında:** Kanala yayılan `429` geri çekilmesi (bkz. [kanal beklemesi](#etkin-dilim-429-beklemesini-kanal-genelinde-uygula)), gerçek sağlayıcı, çoklu işçi, yeni kullanıcı ayarı, arayüz veya API sözleşmesi değişikliği.

## Bonus: Tek seferlik zamanlanmış gönderim

**Durum:** Kabul edildi.

- Yalnız geçerli onayla, mevcut **Gönderimi başlat** akışı veya tek seferlik **Gönderimi zamanla** seçilebilir. Gelecek tarih ve saat klavyeyle girilir. Güncel arayüz tarayıcının yerel saat dilimini gösterir ve bir sonraki tam dakikayla açılır. API’ye UTC gönderilir; sunucu gelen zamanın saat dilimi içermesini ve gelecekte olmasını doğrular. Durum ekranı planı önce tarayıcının yerel saati ve saat dilimiyle, ardından `UTC` olarak gösterir.
- Zaman verilmezse mevcut hemen gönderim davranışı değişmez. Yeni bir gönderim için hatalı, saat dilimi eksik veya sunucuya göre gelecekte olmayan zaman reddedilir; gönderim ve işler oluşmaz. Kullanıcı seçtiği zamanı düzeltebilir, onay ve metin korunur.
- **Zamanlama anında** onaylı kitle kuralını kayıtlı referans zamanı ile çalıştır; uygun alıcıları ve kişiselleştirilmiş nihai metni mevcut kurallarla seç. Gönderim zamanı ve işler tek işlemde saklanır. Daha sonra kitleye katılan alıcı eklenmez, metin yeniden üretilmez. İlk ve sonraki her çağrıdan önce [güncel kanal uygunluğu](#gönderim-dilimi-denemeden-önce-kanal-iznini-denetle) yine kontrol edilir.
- İşçi planlanan andan önce sağlayıcı çağırmaz veya deneme hakkı ayırmaz. Hazır başka işler ilerler. Tarih, API ve işçi yeniden başladığında korunur; süreç planlanan anda kapalıysa geri geldiğinde iş işlenebilir. Planlanan zaman en erken başlama anıdır; tam o anda teslim garantisi değildir.
- Bir onaydan yalnız bir gönderim oluşur. Tekrarlanan veya eşzamanlı başlatma istekleri ilk kaydın kimliğini ve zamanını döndürür, yeni iş açmaz ve zamanı değiştirmez. Aynı zamanla yapılan tekrar, o saat artık geçmiş olsa da mevcut gönderimi açar. Bekleme sırasında **Zamanlandı** ve kayıtlı saat görünür; durum ekranından geri dönmek planı iptal etmez. Sıfır uygun alıcıda mevcut açıklama korunur ve çağrı yapılmaz.
- Gerçek PostgreSQL ile erken çağrı olmadığını, yeniden başlatmayı, hazır işlerin ilerlemesini, izin değişikliğini ve aynı onayla tek plan oluştuğunu doğrula. Anahtarsız klavye provasında zamanlanmış akışı ve mevcut hemen gönderim akışını çalıştır.
- Ayrı anahtarsız Compose testinde API kapalıyken planlanan saat doğal olarak geçsin. Aynı veritabanını kullanarak API’yi başlat; yeni başlatma isteği veya kuyruk kaydında SQL değişikliği olmadan aynı gönderim tamamlanmalı. Erken kabul, ikinci deneme veya ikinci iş olmamalı.

**Kapsam dışı:** Tekrarlayan takvim, yeniden zamanlama, iptal, yeni işçi veya zamanlayıcı servisi, gerçek gönderim ve diğer bonuslar.
