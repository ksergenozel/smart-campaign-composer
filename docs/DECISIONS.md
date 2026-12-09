# Mimari kararlar

Bu belge case’in ana karar kaydıdır. Özet, seçimin nedenini ve alternatifinin bedelini gösterir. Ayrıntılar aşağıdaki alan kayıtlarında; uygulama ve test kanıtları [inceleme rehberinde](README.md).

- [Altyapı](infra/DECISIONS.md)
- [Kitle](audience/DECISIONS.md)
- [İçerik](content/DECISIONS.md)
- [Onay](approval/DECISIONS.md)
- [Gönderim](delivery/DECISIONS.md)
- [Takip](tracking/DECISIONS.md)
- [Teslim](handoff/DECISIONS.md)

## Mimari kararların özeti

| Karar | Neden bu yaklaşım? | Alternatif ve bedeli |
| --- | --- | --- |
| **PostgreSQL’de kalıcı kuyruk** | Onay, iş ve sağlayıcı kabul kaydını tek veritabanında tutar. Kuyruğa ekleme tek işlemde tamamlanır; iş ve deneme durumu yeniden başlatmada korunur. | Bellek sıfırlanır. Ayrı kuyruk servisi ek kurulum ve veritabanı ile kuyruk arasında tutarlılık mekanizması gerektirir. [Ayrıntı](delivery/DECISIONS.md) |
| **Claude için resmî Go SDK’sı** | SDK, Messages API ve SSE olaylarını işler. Go, nihai yapılandırılmış çıktıyı ayrıca doğrular ve sadece desteklenen segment koşullarını parametreli SQL’e çevirir. | Doğrudan HTTP, bağımlılığı azaltır; SSE ayrıştırması ve taşımaya özgü hata yönetimi bize kalır. [Ayrıntı](content/DECISIONS.md) |
| **Tek gönderim sahibi, iki kanal dispatcher’ı** | Aynı PostgreSQL’de yalnız advisory lock sahibi süreç toparlanma ve gönderim başlatır. Kanal başına 32 devam eden çağrı ve kayan saniyede en fazla 100 başlangıç hedefi korunur. | Normal devirde çağrılar bitirilir. Kilit oturumu koparsa başlamış çağrılar yeni sahip devralırken bitmeye devam edebilir. [Ayrıntı](delivery/DECISIONS.md#işçi-sahipliğini-postgresql-oturumuna-bağla) |
| **Teslimat anahtarı ve kabul kaydıyla tekilleştirme** | Tek işin denemeleri aynı anahtarı kullanır. Daha önce kabul edilmiş aynı alıcı, kanal ve nihai içerik tekrar gönderilmez. Kabul edilmemiş bir gönderim (geçici veya kalıcı ret) sonraki gönderimi engellemez. Seed’de her telefonlu alıcının ayrı sahte hedefi vardır. | Sadece onaya göre tekilleştirme, yeni onayla aynı içeriğin tekrar gitmesini önlemez. Tüm benzer iletileri engellemek meşru yeni kampanyaları da durdurur. [Ayrıntı](delivery/DECISIONS.md) |
| **Son metni ve varyantı işe yaz** | Onay ve başlatmada uygun alıcıya göre uzunluğu doğrula. Kuyrukta son metni, dili ve varyantı sakla; denemelerde aynı metni kullan. Her çağrıdan önce güncel izin ve iletişim uygunluğunu kontrol et. | Her denemede yeniden oluşturmak daha az veri saklar ama aynı teslimat anahtarıyla farklı metin gönderebilir. [Ayrıntı](content/DECISIONS.md) |
| **Sağlayıcı kabulü ve uygulama makbuzu ayrı** | `JobID` sağlayıcının idempotency anahtarıdır. Mock kabulü ayrı tabloda tutar; işçi `Status` ile belirsiz sonucu denetler ve uygulama makbuzunu yazar. | Gerçek sağlayıcının aynı anahtarı ve kabul sorgusunu desteklemesi gerekir. İşçi `Retry-After` yazmadan süreç zorla ölürse yanıttaki süre kaybolabilir. [Ayrıntı](delivery/DECISIONS.md#sağlayıcı-kabulünü-uygulama-makbuzundan-ayır) |
| **Süreç içi mock ve tekrarlanabilir hata modu** | Varsayılan demo deterministik olarak yaklaşık %3 `503` ve %1 `429` üretir; `none` hatasızdır. `retry-and-reject` gerçek PostgreSQL kuyruğunda `429` sonrası bekleme, başarı ve kalıcı ret gösterir. `random` modu iş ve deneme kimliğine bağlı geçici hatalar ile değişken gecikme üretir. İşçi, sağlayıcı yanıtındaki `429` beklemesini iş ve kanal için kaydeder. | Ayrı HTTP servisi ağ ve başlık sözleşmesini de sınar. Bu case’te ek servis ve yeni hata pencereleri getirir. [Ayrıntı](delivery/DECISIONS.md) |
| **Kalıcı kampanya çalışma alanı** | Adım, taslak ve onay bağlantısı PostgreSQL’de kalır. Sürüm kontrolü eski sekmenin yeni kaydın üzerine yazmasını engeller. | Yalnız tarayıcıda saklama daha basittir; başka sekme veya tarayıcıdan aynı kampanyaya erişim ve sunucu tutarlılığı sağlanmaz. [Ayrıntı](infra/CAMPAIGN-WORKSPACE.md) |

## Kayıt biçimi

Her karar için açıklayıcı bir başlık, **Durum** (öneri / kabul edildi / yerini başka karar aldı), **Seçim ve gerekçe** ve **Alternatif ve bedeli** yaz. Bir karar değişirse önceki kaydı koru ve yeni karara bağlantı ver.

## Ortak kararlar

### Uçtan uca küçük dilimler teslim et

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Önce API anahtarı olmadan çalışan bir uçtan uca demo çıkar. Ardından aynı akışı güçlendir. Yedi alan, dokümanları düzenlemek için kullanılır.

**Alternatif ve bedeli:** Birleştirmeden önce her alanı ayrı ayrı tamamlamak. Bu yaklaşım kullanıcı akışıyla ilgili geri bildirimi geciktirir ve bileşenlerin birlikte çalışmasındaki eksikleri geç ortaya çıkarır.

### Ana veritabanı olarak PostgreSQL kullan

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** Onayları ve kalıcı gönderim kuyruğunu PostgreSQL’de tut. Sahte kullanıcıları, alışveriş olaylarını ve kanal izinlerini de aynı veritabanında tut. Böylece Go API ve gönderim işçisi tek veritabanına dayanır. Ayrı kuyruk servisi ekleme. Kurulum `docker compose up` ile, testler API anahtarı olmadan Docker’da çalışmaya devam etmeli.

**Alternatif ve bedeli:** SQLite ayrı servis gerektirmez ve vaka ölçeğindeki sahte veri için yeterlidir; aynı veritabanı dosyasına yazan işlemleri sıraya alır. PostgreSQL eşzamanlı yazan işlemleri yönetmek için daha fazla seçenek sunar. Karşılığında Compose’a bir veritabanı servisi, Go sürücüsü ve veritabanı hazırlık kontrolü gerekir.

Veri modeli kararları için bkz. [onay ve gönderim kayıtları](delivery/DECISIONS.md#onay-gönderim-ve-işi-ayrı-kaydet) ve [sahte kullanıcılar ve olaylar](audience/DECISIONS.md#sahte-kullanıcıları-ve-olayları-ayrı-sakla).

### Claude’u kitle ve taslak üretimine bağla

**Durum:** Kabul edildi. [Davranış](content/SPEC.md#claude-dilimi-kitle-kuralı-ve-akan-taslak), SDK `v2.19.0` ve başlangıç modeli `claude-haiku-5-5` (`low`) onaylandı.

**Seçim ve gerekçe:** [Resmî Go SDK](https://github.com/anthropics/anthropic-sdk-go), HTTP ve SSE olaylarını işler. [Yapılandırılmış JSON](https://platform.claude.com/docs/en/build-with-claude/structured-outputs) çıktı biçimini sınırlar. Go, normal bitişi, alanları ve iş kurallarını ayrıca doğrular. SDK otomatik yeniden deneme yapmaz; uygulama yalnız tamamlanmış ve geçersiz çıktıyı en fazla iki kez düzeltir.

**Model kararı:** `claude-haiku-5-5` / `low` varsayılan kalır. [İlk eval’de](../eval/results/2026-12-09-catalog.md) üç ayar da 23/23 işlemi geçti. [26 brief’lik eval’de](../eval/results/2026-12-09-complex-catalog.md) iki Haiku ayarı aynı desteklenen brief için gereksiz açıklama istedi (43/44); Sonnet low doğru kuralı çıkardı (44/44). Ölçülen token maliyeti Haiku low için 0,013854 USD, Sonnet low için 0,153554 USD. Bu tek koşu genel kalite veya gecikme garantisi değildir.

**Alternatif ve bedeli:** Doğrudan `net/http` SDK bağımlılığını kaldırır, ancak SSE ayrıştırma ve sağlayıcı hata yönetimi bize kalır. Haiku medium bu koşuda ek doğruluk sağlamadı. Sonnet low, `ANTHROPIC_MODEL` ve `ANTHROPIC_EFFORT` ile seçilebilir; otomatik geçiş yok. [Canlı API provaları](VERIFICATION.md#canlı-claude-provaları) model karşılaştırmasından ayrı kanıttır.

### Kişiselleştirilmiş metni iş başlamadan sabitle

**Durum:** Kabul edildi. Bkz. [kişiselleştirme kabul ölçütleri](content/SPEC.md#kişiselleştirme-dilimi-ad-ve-soyadla-son-metni-doğrula).

**Seçim ve gerekçe:** `{{first_name}}` ve `{{last_name}}` ile her uygun alıcının son metnini ayrı hesapla. Kanal başına maksimum uzunluğu onayda göster. Gönderim başlatılırken güncel verilerle yeniden doğrula ve son metni işlerle birlikte tek işlemde sakla. Eksik kullanılan değer veya taşma, onayı ya da gönderimin tamamını durdurur. Denemelerde metin ve tekilleştirme karşılaştırması sabit kalır.

**Alternatif ve bedeli:** Ad ve soyadın en uzun değerlerini ayrı ayrı toplamak iki farklı kişiyi birleştirebilir ve geçerli mesajı engeller. İşçide her denemede adı okumak daha az veri saklar, ancak alıcı kaydı değişirse aynı teslimat anahtarıyla farklı metin oluşabilir. Hatalı alıcıları atlamak kısmi gönderim başlatır. Uzun metni kesmek veya varsayılan bir hitap eklemek onaylanan içeriği sessizce değiştirir.

### Git geçmişini okunabilir tut

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** `master` dalından başla, kapsamı dar ve kısa ömürlü dallar kullan. Doğrulanan commit’leri `git merge --ff-only` ile birleştir. Gerektiğinde geri dönüşleri yeni commit’lerle kaydet.

**Alternatif ve bedeli:** Birleştirmeden önce commit’leri tek commit’te toplamak veya geçmişi yeniden yazmak. Bu, geçmişi kısaltır ama faydalı adımları ve seçimlerin gerekçelerini gizler. Hızlı ileri birleştirme, dalları sırayla birleştirmeyi gerektirir. Dal geçmişleri ayrışırsa nasıl ilerleyeceğimize birlikte karar verelim.
