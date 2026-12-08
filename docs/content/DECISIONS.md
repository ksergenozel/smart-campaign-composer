# İçerik kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Taslak parçalarını tek HTTP yanıtında taşı

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Mevcut `POST /api/drafts` isteğine satırlarla ayrılmış JSON (NDJSON) akışı döndür. Aynı bağlantı brief’i alır ve metin parçalarını iletir. Go ve tarayıcının yerleşik araçları yeterli; Nginx yalnızca bu rotada akışı tamponlamaz. Sunucu doğrulamadan `done` olayı göndermez.

**Alternatif ve bedeli:** `EventSource` kullanmak bir oluşturma isteğiyle ayrı bir dinleme isteği gerektirir. Tek bir POST akışı için bu, ek durum ve uç nokta getirir. SSE çerçevelerini POST yanıtında `fetch` ile okumak da mümkün; bu dilimde satır başına bir JSON nesnesi daha az ayrıştırma gerektirir.

## Uygulama doğrulamasını model kalitesinden ayrı ölç

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#claude-dilimi-kitle-koşullarının-korunduğunu-doğrula).

**Seçim ve gerekçe:** Mevcut katalogdan bir geçerli, bir belirsiz ve bir desteklenmeyen örnek seç. Anahtarsız test bağdaştırıcıyı ve PostgreSQL davranışını ölçer. Ayrı onaylı canlı deneme, sabit modelin gerçek brief koşullarını koruyup korumadığını gösterir. İki sonuç ayrı kaydedilir.

**Alternatif ve bedeli:** Yalnız anahtarsız test tekrarlanabilir ama modelin anlamı koruduğunu göstermez. Birden çok model, ayar ve tekrar daha geniş bir kalite ölçümü verir; daha fazla çağrı gerektirir ve teslimdeki bu üç örneği doğrulamak için şart değildir.

## Kalan dil grupları için açık karar iste

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#bonus-alıcının-diline-göre-içerik).

**Seçim ve gerekçe:** Kitledeki kayıtlı dil gruplarını kanal uygunluklarıyla göster. Claude, pazarlamacının seçtiği dilleri ve gerekiyorsa tek yedek dili üretir. Bir dil eşleşmiyorsa yalnız onaylı kurala göre işlem yap: gönderme veya onaylı yedek metni kullan. Dili bilinmeyenleri ayrı bir seçim olmadan dahil etme. Tek onay hem metinleri hem yönlendirmeyi kapsar; kuyruk işinin metni daha sonra değişmez.

**Alternatif ve bedeli:** Kitledeki her dile otomatik üretim, daha çok grubu kapsar ama model çağrısı ve pazarlamacının inceleme işini artırır. Yabancı dil metnini elle girmek uygulamayı sadeleştirir ama mevcut Claude üretim akışını bu alıcılara sunmaz. Grup başına ayrı eşleme daha esnektir; tek yedek dil ilk dilimde aynı ihtiyacı daha az kararla karşılar.

## A/B varyantını alıcıya bir kez ata

**Durum:** İki kanal ve seçilen dillerde A/B yaklaşımı onaylandı. Bölüşüm ve takip ayrıntıları [kabul ölçütlerinde](SPEC.md#bonus-ab-varyantları) incelemeye açıktır.

**Seçim ve gerekçe:** A/B açıkken her hedef dil için iki taslak üret ve ortak dil yönlendirmesiyle birlikte onayla. A ve B aynı brief’i kullanır; teklif ve koşulları değiştirme. Gönderim anında kişiye tek varyant ata, iki kanalda aynı varyantı kullan ve nihai içeriği iş üzerinde koru. Hedef dil içinde denge, özellikle küçük demoda varyant ile alıcı dilinin gereksiz yere birlikte değişmesini azaltır. İş durumunu varyanta göre göster; sağlayıcının kabulü içerik performansı değildir.

**Alternatif ve bedeli:** Her kanal için bağımsız atama kanal deneylerini ayırabilir, ama aynı kişiye tutarsız kampanya metinleri gönderebilir. Yalnız tek alanı varyantlamak daha az taslak gerektirir, ama seçilen iki kanallı kapsamı karşılamaz. Alıcı başına bağımsız yazı tura büyük kitlede yaklaşık dengelidir; küçük kitlede bir varyant boş kalabilir. Kazanan seçimi için bu demoda olmayan etkileşim verisi gerekir.
