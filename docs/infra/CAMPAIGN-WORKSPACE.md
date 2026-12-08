# Kampanya çalışma alanı

**Kapsam:** Onaylanan ve uygulanan ürün revizyonu. Yerel tek kullanıcı demosu; hesaplar, çok kiracılı erişim, gerçek gönderim ve canlı Claude denemesi kapsam dışı. Mevcut onay, kuyruk, yeniden deneme, tekilleştirme, A/B ve UTC zamanlama kuralları korunur.

## Kampanyalar ve beş adım

Kampanyalar ana sayfası yeni taslak açar ve mevcut taslağı veya gönderimi yeniden açar. Ayrı URL’leri olan **Brief → Kitle → İçerik → Önizleme ve onay → Gönderim** adımlarının üstte durumu görünür. Klavye odağı yeni adıma taşınır. Tamamlanan erişilebilir adımlar açılabilir; eksik adım ileri URL ile atlanamaz. PostgreSQL son kaydedilen adımı, başlığı, brief’i, seçimleri ve tamamlanmış/düzenlenmiş metinleri saklar. Kısmi akış kaydedilmez; yarıda kalan üretim açık eylemle devam eder. Kaydetme durumu ve çatışma ekranda görünür; eski bir sekme yeni kayıt üzerine yazamaz.

Brief değişirse kitle ve devamındaki sonuçlar geçersiz olur. Dil/A/B ve içerik değişiklikleri yeniden onay gerektirir. Onay ve kampanya bağlantısı sunucuda birlikte kaydedilir. Gönderim mevcut onaydan açılır ve tekrar açıldığında aynı gönderim okunur; başlamış kampanya düzenlenemez. Geri gitmek veya yenilemek Claude çağırmaz. Onay ve gönderim güncel alıcı koşullarını denetler. Yeni canlı API isteği veya eski teslimatları yeni kampanya gibi aktarma yok.

**Kırmızı → yeşil:** Yeni `internal/workspace` PostgreSQL HTTP testleriyle oluştur/listele/oku/kaydet, sürüm çatışması, geçersiz ileri adım, onay bağlantısı ve gönderim kilidini kanıtla. `009_campaign_workspace.sql`, onay ve teslim API’leri ile Vue adımlarını bağla. Yenileme, geri dönüş ve bağlı teslimatı izole Chromium’da doğrula.

## Anahtarsız demo ve kitle

Üst çubuk gerçek sunucu yapılandırmasını gösterir. Anahtarsız mod boş olmayan her brief’i kabul eder. Anahtarsız modda kullanıcı kitle seçmez. Tanınan katalog örnekleri kayıtlı segmenti, diğer brief’ler karma dilli Kocaeli örneğini kullanır. [Kitle ölçütleri](../audience/SPEC.md#teslim-dilimi-anahtarsız-demoda-katalog-örneklerini-eşleştir). Toplam, kanal ve dil sayaçları PostgreSQL’den hesaplanır; sonuç demo olarak etiketlenir. Farklı kanal izinleri ve ad uzunlukları korunur. Küçük kenar durumları testte korunur. Segment koşulları ayrı rozetlerdir. Doğrudan dil seçenekleri yalnız kitlede bulunan desteklenen dillerdir. Yedek dil seçiminde desteklenen diğer diller de kullanılabilir; bilinmeyen alıcılar varsayılan dışarıdadır.

**Kırmızı → yeşil:** Anahtarsız serbest brief, sabit sınırlı demo kuralı, seed dağılımı ve tekrar başlatma testleri. `audience` sayımı ve Vue dil alanını güncelle; tek/karma kitleyi Chromium’da doğrula.

## Editör ve son doğrulama

SMS, konu ve gövdede Ad/Soyad eylemleri imleçte yer tutucu ekler. Onay öncesi kontrol, sunucuda aynı render yolunu kullanarak dil/varyant başına en uzun uygun metni ve hata durumunu gösterir. Kişisel bilgi veya yeni onay kaydı üretmez. Düzenleme eski kontrolü geçersiz kılar. Worker kuralları değişmez.

**Kırmızı → yeşil:** Gerçek PostgreSQL ile farklı alıcı ad uzunlukları, yedek dil, A/B, taşma ve onaysız kontrolü test et. Klavyeyle imlece ekleme ve yenileme sonrası düzenlemeyi prova et. `ANTHROPIC_API_KEY= make check`, izole Compose/Chromium ve eski şema yükseltmesi sonrası README’yi güncelle. Son ürünü yerel demo olarak başlat; `master`, push, yayın ve oturumlar ayrı kalır.

## Doğrulama kaydı

- Anahtarsız `make check` geçti. PostgreSQL testleri taslak kaydını, eski sürümün reddini, geçersiz ileri adımı, eski onayın gönderilememesini, tek teslimatı ve teslim sonrası kilidi doğruladı. Ayrı kontrol isteği A/B ve yedek dil için kişiselleştirilmiş maksimumları hesapladı; onay veya gönderim kaydı yazmadı.
- İzole Chromium akışları özgün brief ile 120 kişilik Türkçe ve 144 kişilik karma demo kitlelerini, İngilizce yedeği, klavyeyle imleçten değişken eklemeyi ve 160 üzeri sonucu gösterdi. Taslak ve düzenleme yenilemeden sonra korundu; geçersiz doğrudan gönderim adresi engellendi. Onaydan sonra yeniden açma aynı onayı, teslimat sonrası yenileme aynı gönderimi gösterdi.
- Dördüncü adımda önce seçili dil ve kanalın mesajları, A/B varsa iki karşılaştırma kartı görünür. Sadece seçilen varyant ve kanal düzenlemeye açılır; uzunluk uyarıları önizlemeye taşınır. Chromium karşılaştırmayı, klavyeyle düzenlemeyi, örnek ad/soyad görünümünü, dar ekranda yatay taşma olmamasını ve onayın ayrı kalmasını doğruladı.
- 008 → 010 yükseltmesinde eski plan, iş metni ve kabul geçmişi korundu. Hazır demo kullanıcıları dışında örnek dışı kayıt korunarak 120 ve 144 kişilik gruplar oluşturuldu. Bağımsız inceleme Pi oturum dizini izni nedeniyle başlatılamadı. Canlı Claude çağrısı yapılmadı.
