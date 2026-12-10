# Kitle gereksinimleri

## Seçilmeyen dil gruplarında varsayılan

- Yeni kitle önizlemesinde **Gönderme** varsayılandır. Dil grubunun seçimi kaldırıldığında o grup açıkça yedek dile yönlendirilmedikçe kapsam dışında kalır. Bölüm görünür hale geldiğinde varsayılan işaretli görünür. Kullanıcı **Yedek dilde gönder** seçebilir; bu tercih sayfa yenilendiğinde korunur. Onay ve teslimat kuralları değişmez.

## Geniş demo kitlesi

- Taze kurulum 5.000 sentetik kullanıcı içerir. Yeni seed kimlikleri eski kullanıcıları ve olayları değiştirmez; açılış tekrarı veri çoğaltmaz. Küçük İstanbul ve Kocaeli örnekleri aynı kalır.
- `Samsun’daki müşterilere yeni koleksiyonu duyur.` anahtarsız modda şehir filtresini seçer. PostgreSQL 350 eşleşme, 250 SMS ve 300 e-posta uygunluğu hesaplar. İki kanalı ve Türkçeyi seçen kampanya 550 sahte iş üretir. Bu örnek eval kataloğu ve ayrı 2.000 işlik performans provasını değiştirmez.

## Çekirdek gereksinimler

- Kampanya isteğinden doğrulanmış bir segment üretilir. Arayüz, segmente uyan kişi sayısını gösterir.
- Desteklenmeyen kuralları reddet. Sorguyu sunucu oluşturur; modelin ürettiği SQL çalıştırılmaz. Eşleşen herkesi gönderime uygun sayma; uygunluğu kanal bazında belirle.

## Segment değerlerini SQL parametresi olarak koru

- Geçerli şehir koşuluna verilen SQL benzeri test dizeleri, yalıtılmış PostgreSQL’de hata vermeden sıfır eşleşme döndürür ve `users` tablosundaki test kaydını değiştirmez.
- `MatchingUsers`, şehir ve olay türünü ayrı sorgu argümanları olarak iletir. Pencere gününden hesaplanan UTC başlangıç ve bitiş anları da ayrı argümanlardır. Şehir, olay ve gün değeri SQL metnine yazılmaz; `$n` yer tutucuları veri değeri sayılmaz.
- Claude HTTP yanıtından gelen şehir, normal önizleme yolunda doğrulanır ve PostgreSQL sürücüsüne ayrı argüman olarak ulaşır. Testler gerçek Claude çağrısı veya ürün davranışı değişikliği gerektirmez.

## Etkin dilim: Dil dağılımını ve gönderim kararını birleştir

- Kitle tablosu eşleşen her kişiyi dil grubunda bir kez sayar. Dil bilinmeyenler ayrı grup; SMS ve e-posta uygunluğu ayrı sütunlardır. Uygun kanalı olmayan grup görünür, ancak üretim zorunluluğu doğurmaz.
- Kendi dilinde üretim aynı tabloda seçilir. Diğer uygun gruplar için gönderme veya yedek dilde gönder kararı açıkça gösterilir. Bilinmeyenler, yedek dil seçilip ayrıca dahil edilmedikçe kapsam dışı kalır.
- Üretilecek diller ve dahil/hariç kanal sayaçları canlı güncellenir. Onay ve gönderim kuralları korunur.

## Etkin dilim: Kanal kitlesi büyürse yeniden önizle

- Önizlemede gösterilen SMS ve e-posta uygunluk sayılarını sunucuda sakla. Onay ve yeni gönderim başlatma aynı kural ve referansla yeniden hesaplar; herhangi bir kanal büyürse `409 audience_growth` döner. Eşit veya daha küçük sayı geçer. İzin kontrolü değişmez.
- Sayı kaydı bulunmayan eski önizleme yeni onay veya gönderim için yeniden oluşturulur. Daha önce başlatılan gönderim aynı kimlikle açılabilir. Bu kontrol kişi kimliği değil, kanal sayısı karşılaştırır.

## Teslim dilimi: Kitle önizlemesini iptal et

- Kitle isteği sürerken geçen saniyeyi ve klavyeyle erişilebilen `İptal et` düğmesini göster. 45 saniye dolduğunda isteği iptal et ve yeniden deneme seçeneği ver.
- İptal ve zaman aşımında brief korunur, geç yanıt gösterilmez, odak brief’e döner. Adımdan ayrılmak veya editörü kapatmak bekleyen isteği ve sayacı durdurur.
- API bağlantısı kapandığında Claude çağrısı ve varsa düzeltme döngüsü durur; iptal edilen istek önizleme yazmaz. Claude ayarları ve puanlama bu dilimin dışındadır.

## Teslim dilimi: Anahtarsız demoda katalog örneklerini eşleştir

- Anahtarsız mod, kabul edilen katalog brief’i tanındığında kayıtlı segmenti çalıştırır. Case’in İstanbul örneği taze kurulumda seed referansında ve ilk gün içindeki önizlemede `23/9/16` verir ([İlk önizleme dilimi](#teslim-dilimi-istanbul-örneği-ilk-önizlemede-aynı-sayıyı-göstersin)). Serbest veya katalogda açıklama gerektiren brief, Kocaeli örneğine döner; taze seed’de 144 kişi eşleşir.
- Her iki yol aynı PostgreSQL eşleştiricisini ve önizleme kaydını kullanır; yanıt `source: "demo"` taşır. Boş brief reddedilir. Demo, geçerli bir brief için açıklama isteyen `422` döndürmez; veri ve kural hataları gizlenmez.
- Kitle seçim ekranı, serbest metin yorumu, seed değişikliği ve canlı Claude çağrısı kapsam dışıdır. Claude modu değişmez.

## Teslim dilimi: İstanbul örneği ilk önizlemede aynı sayıyı göstersin

- Taze kurulumda case brief’inin ilk önizlemesi, seed referansından sonraki 24 saat içinde testle aynı `23/9/16` sonucunu verir. Hiçbir taze seed sepet olayı tam 30 günlük pencere başlangıcına düşmez.
- Pencere kuralı değişmez: başlangıç dahil, referans anı hariç. Tam sınırdaki sepet ve satın alma davranışı ayrı PostgreSQL testinde korunur.
- Mevcut volume’lardaki olay tarihleri yeniden yazılmaz; migration eklenmez. Gönderim testleri ve tarayıcı provası değişmez.

## Teslim dilimi: Sahte SMS hedeflerini benzersiz yap

**Hedef:** Her telefonlu seed kullanıcısının ayrı bir sahte SMS hedefi olsun. Aynı metni alan iki alıcı, seed verisindeki çakışma yüzünden aynı hedefe gitmesin.

- Taze kurulumda telefon kaydı olan 2.994 seed kullanıcısının 2.994 benzersiz, yönlendirilemez hedefi vardır. Telefonu olmayan kayıtlar boş kalır. Kanal ve dil sayaçları değişmez.
- Mevcut yerel demo verisi de bir kez düzeltilir. Yalnız programın ürettiği eski numaralar güncellenir; kullanıcı kimlikleri, izinler, olaylar, onaylar, işler ve sağlayıcı kabul kayıtları korunur. Yeniden başlatma sonucu değiştirmez.
- Gönderim tekilleştirmesi alıcı kimliği, kanal ve kabul edilen içerikle çalışmaya devam eder. Gerçek telefon doğrulaması veya birden çok üyelikte ortak iletişim adresi politikası bu dilimin dışındadır. Sahte hedefler gerçek sağlayıcıya bağlanamaz.

## Teslim dilimi: İstanbul örneğini zenginleştir

- Taze seed’de mevcut alışveriş olaylarıyla 60 sahte kullanıcı İstanbul’a atanır. Case’in sepet koşulu seed referansında toplam/SMS/e-posta olarak `23/9/16` verir. Zaman sınırı ve satın alma dışlama testleri korunur.
- Yalnız taze seed ataması değişir. Mevcut veritabanında şehir veya olay geçmişi güncellenmez; kayıtlı kuralların hedef kitlesi yükseltmeyle genişlemez.
- Taze seed’de Kocaeli örneğinin 144 kişisi ve mevcut dil dağılımı korunur. Anahtarsız brief davranışı [katalog diliminde](#teslim-dilimi-anahtarsız-demoda-katalog-örneklerini-eşleştir) tanımlanır. Eski canlı Claude ölçümleri önceki veri kümesine ait olarak belgelenir; yeni canlı çağrı yapılmaz.

## İlk dilim: Kampanya isteğinden kitle önizlemesine

**Hedef:** Kampanya isteği → Kitle → İçerik → Önizleme ve onay → Gönderim akışının ilk geçişini kur. Bu dilimde yalnızca ilk iki adımı bağla.

### Kabul ölçütleri

- [Örnek kampanya isteğini](../CASE.md) klavyeyle yazıp **Kitleyi bul** düğmesini etkinleştirince, sunucunun doğruladığı segment ve bilinen sahte veri kümesindeki eşleşme sayısı **Kitle** adımında görünür. Sıfır eşleşme, hata yerine `0` olarak gösterilir.
- `Tab` ve `Shift+Tab` ile kontrollere erişilir, odak görünür kalır. Odaktaki düğme `Enter` ile etkinleşir; metin alanındaki `Enter` yeni satır açar. Kitle adımına geçince odak adım başlığına gider.
- Klavyeyle **Geri** düğmesini etkinleştirince kampanya isteği korunur ve odak metin alanına döner. İstek değişirse önceki kitle sonucu artık kullanılamaz.

### Hata davranışı

- Boş istek, desteklenmeyen segment kuralı veya API hatasında kullanıcı kampanya isteği adımında kalır. Girdi korunur, anlaşılır bir hata gösterilir ve klavyeyle yeniden deneme yapılabilir. Başarısız istek kitle sonucu göstermez.

### Kapsam dışı

İçerik adımına geçiş, onay, gönderim ve takip sonraki çekirdek dilimlere aittir. Bu dilim için yeni teknoloji veya paket seçimi yapılmadı.

**Bonus:** Yok.

## Kitle dilimi: Brief kataloğu, kural sözleşmesi ve seed

**Durum:** Kabul edildi.

**Hedef:** Doğal dil brief’inden doğrulanmış bir segment al. Gerçek PostgreSQL verisi üzerinde önizleme yap ve aynı kuralı onaylı gönderim yolunda kullan. Katalog ve anahtarsız testler, [sonraki canlı Claude karşılaştırmasına](../content/TASKS.md#canlı-claude-karşılaştırması) dayanak olur.

### Kabul ölçütleri

- `docker compose up`, aynı PostgreSQL’de `users` ve `events` tablolarını kurar ve 5.000 sahte kullanıcıyı yükler. Veri; birden çok şehir, kanal izinlerinin farklı birleşimleri, birden çok olay, hiç olay olmaması ve zaman sınırı örnekleri içerir. Tekrar başlatma kullanıcı veya olay çoğaltmaz, kayıtlı gönderim geçmişini silmez. Gerçek iletişim bilgisi kullanılmaz; eski gönderimlerdeki alıcı kimlikleri başka kişilere atanmaz.
- Pazarlamacı mevcut doğal dil alanını kullanır. Kampanya amacı, teklif ve ton içerik girdisidir. İlk kural sözlüğü: `city` için `eq` veya `in`; `cart_add` ve `purchase` için `exists` veya `not_exists`. Koşullar **VE** ile birleşir. `in` aynı alan içindeki alternatifleri ifade eder; gruplar arası **VEYA** kabul edilmez. Boş veya koşulsuz segment herkese gönderim anlamına gelmez.
- Olay zaman penceresi `last_days` ile sınırlıdır: 1–365 tam gün, UTC ve referans anından geriye kayan aralık. Başlangıç dahil, bitiş hariç. Referans anını sunucu seçer; model üretmez. Önizleme, onay ve gönderim aynı referans anını ve doğrulanmış kuralı kullanır. Kişi sayısı, uyan olay sayısı değildir: bir alıcı bir kez sayılır. Gönderim, kitle eşleşmesine ek olarak güncel kanal iznini ve iletişim bilgisini kontrol eder.
- En az sekiz katalog örneği; tek şehir, şehir listesi, olumlu ve olumsuz olay koşulları, sıfır eşleşme, zaman sınırı, belirsiz brief ve desteklenmeyen gruplar arası **VEYA** yollarını kapsar. Kabul edilen örneklerde kural ve sabit seed üzerindeki beklenen eşleşmeler; diğer örneklerde beklenen açıklama veya ret kayıtlıdır. `make test`, gerçek PostgreSQL üzerinde katalog sonuçlarını API anahtarı olmadan doğrular.
- Mevcut klavye akışı korunur. Önizleme, doğrulanmış koşulları ve eşleşen kişi sayısını okunur biçimde gösterir. Sahte modelin desteği örneklerle sınırlıysa bu sınır açıkça belirtilir; bilinmeyen brief’e örnek kitle otomatik uygulanmaz.

### Hata davranışı

- Belirsiz veya desteklenmeyen istek için düzeltme iste ve brief’i koru. Geçersiz model çıktısında segment döndürme. Alan, operatör veya koşul atarak kapsamı genişletme. SQL’i sunucu oluşturur; değerler parametre olarak geçer.
- **Geçiş kuralı:** Kuyruğa daha önce yazılmış işler ve gönderim geçmişi korunur. Eski veri kümesine göre onaylanmış ama henüz başlatılmamış gönderim için yeni önizleme ve onay gerekir. Daha büyük seed üzerinde eski onayla sessizce yeni işler oluşturulmaz.

### Kapsam dışı

Katalog ekranı veya tablosu, zorunlu brief alanları, `not_in` ve sayısal operatörler, diğer zaman pencereleri, gruplar arası **VEYA**, kişiselleştirme, ayrı kanal önizleme sayaçları, gerçek Claude bağlantısı ve ücretli model karşılaştırması. Mevcut teslimat güvenilirliği kuralları değişmez.

## Kitle dilimi: Kanal bazında uygun alıcı sayıları

**Durum:** Kabul edildi.

**Hedef:** Pazarlamacı, segmente uyan toplam kişi sayısını ve her kanaldan ulaşılabilecek kişi sayısını ayrı görsün.

### Kabul ölçütleri

- `POST /api/audience/preview`, mevcut segment ve toplam eşleşme sayısına SMS ve e-posta için iki ayrı uygun kişi sayısı ekler. Sunucu üçünü de aynı eşleşme sonucundan hesaplar. SMS için izin ve boş olmayan telefon, e-posta için izin ve boş olmayan e-posta adresi gerekir. Önizleme ve gönderim aynı uygunluk kurallarını kullanır.
- Bir kişi toplam eşleşmede bir kez sayılır. İki kanala da uygunsa her kanalın sayısına birer kez girer; kanal sayıları birbirine eklenerek benzersiz kişi sayısı bulunmaz. İzni olmayan veya iletişim bilgisi eksik kişi toplam eşleşmede kalır, ilgili kanal sayısına girmez. Uygun kişi yoksa ilgili kanal `0` gösterir.
- **Kitle** adımı toplam eşleşmeyi ve iki kanal sayısını ayrı etiketlerle gösterir. **Önizleme ve onay** aynı önizleme sayılarını kullanır. Sayılar önizleme anına aittir; gönderim başlatılırken güncel izin ve iletişim bilgisi yeniden kontrol edilir. Sayılar, kişiselleştirme doğrulamasının geçtiğini veya iletinin teslim edileceğini garanti etmez. Yanıtta kişi adı, kimliği veya iletişim bilgisi yer almaz.
- Mevcut klavye akışı ve odak korunur. İstek değişince eski sayılar kullanılmaz. Yeni önizleme başarısız olursa brief korunur; hata `0` eşleşme gibi gösterilmez. Sıfır uygun alıcı içerik ve onay akışını değiştirmez.

### Kapsam dışı

Alıcı listesi, iletişim bilgisi biçim doğrulaması, önizleme sayılarının otomatik yenilenmesi, kanal seçimi ve gönderim politikası değişiklikleri.
