# İçerik kararları

Bkz. [Karar haritası ve kayıt biçimi](../DECISIONS.md).

## Yalnız geçersiz model çıktısını sınırlı sayıda düzelttir

**Durum:** Kabul edildi. [İlk dilim](SPEC.md#etkin-dilim-geçersiz-claude-kitle-çıktısını-düzelt) yalnız kitle üretimini kapsar ve anahtarsız doğrulandı.

**Seçim ve gerekçe:** Aynı brief ve şemayla, doğrulayıcının belirlediği son nedene göre en fazla iki yeni aday iste. İlk geçerli sonucu kullan. Farklı bir model, daha gevşek kurallar veya demo segmenti ile hatayı gizleme. Kural ve içerik geçerliliği bağımsız olarak kontrol edilir; JSON’un geçmesi brief’in anlamını koruduğunu tek başına kanıtlamaz.

**Alternatif ve bedeli:** İlk hatada durmak çağrı ve gecikmeyi azaltır, ancak yapısal hatayı kullanıcıya yükler. Aynı prompt’u körlemesine yeniden göndermek bilinen hata nedenini kullanmaz. Sunucuda koşul silmek veya değerleri otomatik değiştirmek hedef kitleyi sessizce genişletebilir. SDK yeniden denemeleri taşıma hatalarına yöneliktir ve bu bütçenin yerine geçmez.

## Taslak parçalarını tek HTTP yanıtında taşı

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Mevcut `POST /api/drafts` isteğine satırlarla ayrılmış JSON (NDJSON) akışı döndür. Aynı bağlantı brief’i alır ve metin parçalarını iletir. Go ve tarayıcının yerleşik araçları yeterli; Nginx yalnızca bu rotada akışı tamponlamaz. Sunucu doğrulamadan `done` olayı göndermez.

**Alternatif ve bedeli:** `EventSource` kullanmak bir oluşturma isteğiyle ayrı bir dinleme isteği gerektirir. Tek bir POST akışı için bu, ek durum ve uç nokta getirir. SSE çerçevelerini POST yanıtında `fetch` ile okumak da mümkün; bu dilimde satır başına bir JSON nesnesi daha az ayrıştırma gerektirir.

## Düzeltmede yalnız geçici hedef metnini sıfırla

**Durum:** [Akan taslak dilimi](SPEC.md#etkin-dilim-geçersiz-akan-claude-taslağını-düzelt) için kabul edildi ve anahtarsız doğrulandı.

**Seçim ve gerekçe:** Mevcut NDJSON akışında düzeltmeden önce `reset` gönder. İstemci yalnız aktif dil/varyantın geçici alanlarını temizler. Bu, kısmi akışı korur ve sonraki adayın parçalarının önceki adaya eklenmesini önler.

**Alternatif ve bedeli:** Her adayı sunucuda sonuna kadar bekletmek daha az istemci durumu gerektirir, ancak üretim sırasında akışı kaybettirir. Bir hedefi düzeltmek için yeni tarayıcı isteği açmak, aynı üretimin çağrı/süre bütçesini istemciye dağıtır ve iptal yönetimini zorlaştırır.

## Uygulama doğrulamasını model kalitesinden ayrı ölç

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#claude-dilimi-kitle-koşullarının-korunduğunu-doğrula).

**Seçim ve gerekçe:** Mevcut katalogdan bir geçerli, bir belirsiz ve bir desteklenmeyen örnek seç. Anahtarsız test bağdaştırıcıyı ve PostgreSQL davranışını ölçer. Ayrı onaylı canlı deneme, sabit modelin gerçek brief koşullarını koruyup korumadığını gösterir. İki sonuç ayrı kaydedilir.

**Alternatif ve bedeli:** Yalnız anahtarsız test tekrarlanabilir ama modelin anlamı koruduğunu göstermez. Birden çok model, ayar ve tekrar daha geniş bir kalite ölçümü verir; daha fazla çağrı gerektirir ve teslimdeki bu üç örneği doğrulamak için şart değildir.

## Kalan dil grupları için açık karar iste

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#bonus-alıcının-diline-göre-içerik).

**Seçim ve gerekçe:** Kitledeki kayıtlı dil gruplarını kanal uygunluklarıyla göster. Claude, pazarlamacının seçtiği dilleri ve gerekiyorsa tek yedek dili üretir. Bir dil eşleşmiyorsa yalnız onaylı kurala göre işlem yap: gönderme veya onaylı yedek metni kullan. Dili bilinmeyenleri ayrı bir seçim olmadan dahil etme. Tek onay hem metinleri hem yönlendirmeyi kapsar; kuyruk işinin metni daha sonra değişmez.

**Alternatif ve bedeli:** Kitledeki her dile otomatik üretim, daha çok grubu kapsar ama model çağrısı ve pazarlamacının inceleme işini artırır. Yabancı dil metnini elle girmek uygulamayı sadeleştirir ama mevcut Claude üretim akışını bu alıcılara sunmaz. Grup başına ayrı eşleme daha esnektir; tek yedek dil ilk dilimde aynı ihtiyacı daha az kararla karşılar.

## A/B varyantını alıcıya bir kez ata

**Durum:** Kabul edildi. [Kabul ölçütleri](SPEC.md#bonus-ab-varyantları).

**Seçim ve gerekçe:** A/B açıkken her hedef dil için iki taslak üret ve ortak dil yönlendirmesiyle birlikte onayla. A ve B aynı brief’i kullanır; teklif ve koşulları değiştirme. Gönderim anında kişiye tek varyant ata, iki kanalda aynı varyantı kullan ve nihai içeriği iş üzerinde koru. Hedef dil içinde denge, özellikle küçük demoda varyant ile alıcı dilinin gereksiz yere birlikte değişmesini azaltır. İş durumunu varyanta göre göster; sağlayıcının kabulü içerik performansı değildir.

**Alternatif ve bedeli:** Her kanal için bağımsız atama kanal deneylerini ayırabilir, ama aynı kişiye tutarsız kampanya metinleri gönderebilir. Yalnız tek alanı varyantlamak daha az taslak gerektirir, ama seçilen iki kanallı kapsamı karşılamaz. Alıcı başına bağımsız yazı tura büyük kitlede yaklaşık dengelidir; küçük kitlede bir varyant boş kalabilir. Kazanan seçimi için bu demoda olmayan etkileşim verisi gerekir.
