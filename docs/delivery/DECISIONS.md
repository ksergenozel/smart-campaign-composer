# Gönderim kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## İşçi sahipliğini PostgreSQL oturumuna bağla

**Durum:** Uygulandı. [Ölçütler](SPEC.md#etkin-dilim-gönderim-işçisi-sahipliği).

**Seçim ve gerekçe:** Aynı veritabanında sabit advisory lock anahtarı, özel `sql.Conn` üzerinde tutulur. Toparlanma ve dispatch bu kilidin arkasındadır. Normal kapanmada devam eden çağrılar sonuçlarını yazdıktan sonra aynı oturum kilidi bırakır. Bağlantı kaybında ping dispatch’i durdurur; geç sonuç yazımı önceki iş durumu ve denemesiyle koşulludur.

**Sınır:** Normal devir tek sahip sağlar. Zorunlu oturum kaybı, başlamış sağlayıcı çağrılarını geri almaz; idempotency aynı işin tekrar kabul edilmesini önler. Bu, harici sağlayıcı fencing mekanizması değildir. Bekleyen süreçte heartbeat yerel döngüyü ölçer.

## Varsayılan mock’ta ara sıra geçici hata göster

**Durum:** Uygulandı. İlk demonun hatasız varsayılanının yerini aldı.

**Seçim ve gerekçe:** Boş ayar, mevcut iş/deneme karmasına göre yaklaşık %3 `503`, %1 `429` ve 50–300 ms gecikme üretir. Böylece ayrıca ayar yapmadan yeniden deneme görülebilir. `none` sabit sonuç gerektiren provaları korur; `random` ve `retry-and-reject` profilleri değişmez.

## İlk sahte gönderimi süreç içi kuyrukla çalıştır

**Durum:** İlk demoda uygulandı. Kalıcılık diliminde [yerini yeni karar aldı](#onay-gönderim-ve-işi-ayrı-kaydet).

**Seçim ve gerekçe:** Mevcut Go servisinde bir işçi ve bellekte kuyruk kullan. Onay, alıcı seçimi ve iş oluşturma sunucuda kalır. Vue başlatma sırasında yalnızca onay kimliğini gönderir, ardından gönderim durumunu sorgular. Örnek kampanya yeni servis, paket veya anahtar gerektirmeden baştan sona çalışır. Yeniden başlatma bekleyen işleri ve durumu siler.

**Alternatif ve bedeli:** Bu dilimde kalıcı veritabanı kuyruğu kurmak yeniden başlatmaya dayanıklılık sağlar, ancak şema ve işçi kurtarma kurallarını ilk demoya ekler. Sonraki dilim için bkz. [kalıcı gönderim modeli](#onay-gönderim-ve-işi-ayrı-kaydet).

## Onay, gönderim ve işi ayrı kaydet

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** `approvals` doğrulanmış segmenti ve onaylı metni değişmez olarak saklar. `deliveries` bir onayla başlatılan gönderimi temsil eder (`approval_id` benzersiz). `delivery_jobs` alıcı ve kanal başına bir iş saklar (`delivery_id`, `recipient_id`, `channel` birleşimi benzersiz). Gönderimi ve tüm işlerini tek işlemde yaz. Sıfır alıcılı gönderimin de kimliği kalır. Canlı sayaçları işlerden hesapla. [Kişiselleştirme kararıyla](../DECISIONS.md#kişiselleştirilmiş-metni-iş-başlamadan-sabitle) işçi, iş kaydında sabitlenen alıcıya özel metni kullanır.

**Alternatif ve bedeli:** Onay ile gönderimi aynı kayıtta tutmak bir tabloyu azaltır, ancak açık başlatma adımını ve sıfır alıcılı gönderimleri onay kaydının değişken durumuna bağlar. Ayrı `campaigns` tablosunu, taslağı yeniden açma veya onayları tek kampanya altında gruplama ihtiyacı oluşana kadar ertele. Bu dilim aynı onay altında çift iş açılmasını önler. Farklı onaylar için bkz. [mesaj tekrarını önleme kararı](#yeniden-deneme-ve-mesaj-tekrarını-ayrı-ele-al).

## Sonucu belirsiz işi otomatik gönderme

**Durum:** İlk kalıcılık diliminde uygulandı. Yeni işler için yerini [kalıcı deneme bütçesi](#deneme-bütçesini-kalıcı-tut) aldı; eski belirsiz işler otomatik gönderilmez.

**Seçim ve gerekçe:** İşçide hiç başlamamış işler yeniden başlatma sonrası devam eder. Sağlayıcıya iletilmiş olabilecek ve sonucu kaydedilmemiş işi `uncertain` olarak sakla. Mevcut API bu işi `failed` toplamında gösterir.

**Alternatif ve bedeli:** Yarım kalan işi otomatik kuyruğa almak iş kaybını azaltır, fakat önceki çağrı kabul edildiyse çift teslimat oluşturabilir. Bu riski sonraki dilimde aynı iş kimliğiyle sağlayıcı tekilleştirmesi ve sınırlı yeniden denemeyle ele al.

## PostgreSQL erişimini tek sürücüyle kur

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** `postgres:18-alpine` ve Go `database/sql` ile `pgx/v5/stdlib` v5.13.0 kullan. Şemayı Go servisi açılışta tek işlemde kurar. Demo ayrı bir kalıcı volume, test ise geçici bir PostgreSQL kullanır. Veritabanı geçici olarak kesilirse işçi depolama geri gelene kadar bekler ve devam etmeden önce belirsiz işleri ayırır.

**Alternatif ve bedeli:** Ayrı migration aracı veya ORM daha kapsamlı şema yönetimi sağlayabilir. İlk şema ve mevcut sorgular için ek bağımlılık ve çalışma adımı getirir. Bu dilim ilk şemayı tekrar çalıştırabilir; sonraki şema değişikliklerinde sürümlü migration ihtiyacını yeniden değerlendir.

## Yeniden deneme ve mesaj tekrarını ayrı ele al

**Durum:** Kabul edildi. Bkz. [güvenilirlik ölçütleri](SPEC.md#güvenilirlik-dilimi-hız-sınırı-ve-güvenli-yeniden-deneme).

**Seçim ve gerekçe:** Sağlayıcı kabul kaydında teslimat anahtarı benzersizdir ve aynı işin yeniden denemelerinde değişmez. Farklı onaylar için aynı alıcıya, aynı kanaldan, birebir aynı son içeriğin daha önce kabul edilmesini varsayılan gönderim politikasıyla kontrol et. Kabul geçmişinde içerik için benzersizlik kısıtı koyma. Önceki kalıcı ret bir kabul sayılmaz. Atlanan işi ayrı göster.

**Alternatif ve bedeli:** Yalnızca iş anahtarına bakmak yeni onayla aynı mesajın tekrar gitmesine izin verir. İçeriğe kalıcı benzersizlik kısıtı koymak ise ileride bilinçli gönderimi engeller. Süre dolunca otomatik izin verme, gönderim niyetini kanıtlamaz. İhtiyaç doğduğunda ayrı bir açık işlem, yeni onay ve yeni teslimat anahtarıyla tekrar gönderim eklenebilir; kendi yeniden denemeleri, izin kontrolü ve hız sınırı geçerli kalır. Bu dilimde bu istisna için arayüz, API veya şema alanı ekleme.

## Deneme bütçesini kalıcı tut

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Sağlayıcı çağrısından önce ayrılan denemeyi ve en erken tekrar zamanını tek iş kaydına yaz. Geçici hatada 1 ve 2 saniye bekle; `429` daha uzun bekleme istiyorsa bu süreyi kaydet. Yeniden başlatmada önce kabul kaydına bak, sonra kalan bütçeyi kullan. Tek API süreci, kanal başına ayrı dispatcher ve en fazla 32 devam eden çağrı kullanır. Son 100 çağrı başlangıcını kanal içinde tut ve kayan bir saniyelik üst sınırı aşma. Başlangıçları yay; 10 ms sabit aralık üzerine PostgreSQL sorgu süresi eklemek yerine halka pencereyi sınırın kaynağı olarak kullan. İşçi açılışta ve toparlanma sonrasında bir saniye bekler. Toparlanmadan önce devam eden çağrılar biter.

**Alternatif ve bedeli:** Sayacı yalnızca çağrıdan sonra artırmak, belirsiz bir kapanmada üç çağrı sınırını aşabilir. Önceden ayırmak, çağrı başlamadan kapanırsa bir hakkı tüketebilir. Süreçler arası hız sayacı ve iş sahipliği, birden fazla API süreci için gerekir; mevcut yapıda ayrı kanal dispatcher’ları yalnız tek süreçte çalışır.

## Kanal uygunluğunu her denemede yeniden denetle

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#gönderim-dilimi-denemeden-önce-kanal-iznini-denetle).

**Seçim ve gerekçe:** İlk çağrı ve yeniden deneme öncesinde izin ve iletişim bilgisini işçi denetlesin. Uygun olmayan işi mevcut **Atlandı** durumuyla kapat; sağlayıcı çağrısı veya yeni deneme hakkı oluşmasın. Aynı işin kalıcı kabul kaydı varsa önce onu işle, çünkü izin değişikliği önceki teslimatı geri almaz.

**Alternatif ve bedeli:** Yalnız kuyruğa eklerken denetlemek daha az sorgu gerektirir ama beklerken geri çekilen izni kaçırır. İzni sahte sağlayıcı içinde denetlemek uygulamanın deneme sayısını gereksiz artırır ve kuralı sağlayıcıya taşır. Ayrı atlama nedeni veya sayaç daha ayrıntılı rapor verir; bu dilimde mevcut **Atlandı** durumu yeterli.

## Sahte sağlayıcı beklemeyi yanıttan önce kaydetsin

**Durum:** [Sağlayıcı kabul sınırı](#sağlayıcı-kabulünü-uygulama-makbuzundan-ayır) bu yazım modelinin yerini aldı. [Tarihsel ölçütler](SPEC.md#gönderim-dilimi-kapanmada-429-beklemesini-koru).

**Seçim ve gerekçe:** Aynı PostgreSQL’i kullanan sahte sağlayıcı, `429` dönmeden önce ilgili işin mevcut `next_attempt_at` alanını yalnız ileri alır. Mevcut alan işi zaten bekletir; yeni tablo, kabul kaydı veya sayaç gerekmez. İşçi normal gecikme hesabını sürdürür ve daha geç kalıcı tarihi kısaltmaz. Sağlayıcı ile işçinin aynı depoyu kullanması bu demo için bilinçli bir sınırdır.

**Alternatif ve bedeli:** Sonucu yalnız işçide kaydetmek kapanma aralığını bırakır. Kurtarma sırasında her işe sabit bir süre eklemek gerçek `Retry-After` değerini korumaz ve gereksiz bekleme yaratır. Sağlayıcıya ayrı olay tablosu açmak farklı sağlayıcılar veya bağımsız günlük gerektiğinde işe yarar; tek sahte sağlayıcı için ek şema ve uzlaştırma yükü getirir.

## Sağlayıcının 429 beklemesini kanal başına sakla

**Durum:** Kabul edildi ve uygulandı. [Ölçütler](SPEC.md#etkin-dilim-429-beklemesini-kanal-genelinde-uygula).

**Seçim ve gerekçe:** İşin kendi yeniden deneme tarihini koru; tüm kampanyaların paylaştığı sağlayıcı beklemesini ayrıca kanal başına PostgreSQL’de tut. İşçi, `429` yanıtından sonra iki süreyi aynı işlemde yazar. Kaydedilen süre yeniden başlatmada korunur.

**Alternatif ve bedeli:** İşçiyi uyutmak diğer kanalı da durdurur. Yalnız bellekte kanal süresi tutmak yeniden başlatmada kaybolur. Tüm hazır işleri yeniden zamanlamak yeni eklenen işleri ayrıca ele almayı gerektirir ve işin kendi tarihini kanal beklemesiyle karıştırır.

## Sağlayıcı kabulünü uygulama makbuzundan ayır

**Durum:** Uygulandı. [Ölçütler](SPEC.md#etkin-dilim-sağlayıcı-idempotency-sınırı).

**Seçim ve gerekçe:** İş kimliği sağlayıcı anahtarıdır. Mock yalnız kendi kabul tablosunu yazar; işçi doğrulanmış kabulü uygulama makbuzuyla birlikte `sent` yapar. Eski makbuzlar şema yükseltmesinde mock kabul tablosuna aktarılır. Kayıp cevap ve yeniden başlatma sonrası `Status` sorgulanır. Sorgu hatası kabul yok anlamına gelmez.

**Bedel:** `429` süresini işçi yanıttan sonra kaydeder. Kaydedilmiş süre kalıcıdır; yazımdan önce zorla kapanmada yanıt süresi kaybolabilir. Gerçek sağlayıcı için idempotency anahtarı ve durum sorgusu sözleşmesi gerekir.

## Kapanırken devam eden gönderimleri tamamla

**Durum:** Uygulandı. [Altyapı ölçütleri](../infra/SPEC.md#etkin-dilim-kontrollü-api-kapanması).

**Seçim ve gerekçe:** Sinyal yeni iş seçimini durdurur. Ayrılmış çağrılar beş saniyelik sağlayıcı süresini ve üç saniyelik sonuç yazma bütçesini kullanır. HTTP en fazla on saniye bekler; Compose API’ye on beş saniye verir. Zorla öldürme veya sonuç yazma hatası mevcut toparlanma yoluna kalır.

## Alıcıları zamanlama anında belirle

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#bonus-tek-seferlik-zamanlanmış-gönderim).

**Seçim ve gerekçe:** Planlama sırasında mevcut onaylı kural ve referans zamanı ile alıcıları seç, nihai metinleri sabitle. Gönderimin planlanan zamanını sakla ve işlerin ilk `next_attempt_at` değerinde aynı zamanı kullan. Mevcut işçi zamanı gelen işleri seçmeye ve her denemede güncel kanal uygunluğunu denetlemeye devam eder. Yeniden deneme saati değişse de ilk plan kaybolmaz.

**Alternatif ve bedeli:** Alıcıları planlanan saatte seçmek o anki kitleyi yansıtır, ancak onay ve planlama sırasında gösterilenden farklı alıcılar ekleyebilir. Ayrıca iş oluşturmayı zamanlayan ayrı bir adım gerektirir. Mevcut kuyrukla ilk dilimi tamamla; dinamik segment ve yeniden planlamayı bu bonusa ekleme.
