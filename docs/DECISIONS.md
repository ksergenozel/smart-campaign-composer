# Karar haritası

Alan kararlarını ilgili dosyada tut; burada ayrıntıları tekrarlama. Birden çok alanı kapsayan kararları bu dosyada kaydet.

- [Altyapı](infra/DECISIONS.md)
- [Kitle](audience/DECISIONS.md)
- [İçerik](content/DECISIONS.md)
- [Onay](approval/DECISIONS.md)
- [Gönderim](delivery/DECISIONS.md)
- [Takip](tracking/DECISIONS.md)
- [Teslim](handoff/DECISIONS.md)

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

**Seçim ve gerekçe:** [Anthropic’in resmî Go SDK’sını](https://github.com/anthropics/anthropic-sdk-go) kullan. SDK, HTTP ve SSE olaylarının ayrıştırılmasını üstlenir. [Yapılandırılmış JSON](https://platform.claude.com/docs/en/build-with-claude/structured-outputs) kitle ve taslak çıktısını sınırlar. Uygulama geçerli bitişi, nihai JSON yapısını ve iş kurallarını ayrıca doğrular. Otomatik SDK yeniden denemelerini kapat; kullanıcı açıkça tekrar deneyebilsin. [Claude Haiku 5.5](https://platform.claude.com/docs/en/models/haiku-5-5/overview) (`claude-haiku-5-5`, `low` effort) dar sözlük ve kısa metinler için başlangıç modelidir. Model ve effort `ANTHROPIC_MODEL` ve `ANTHROPIC_EFFORT` ile ayarlanabilir; boş değerler bu varsayılanlara düşer. Bir örnek brief ile erişim, kitle çıktısı ve taslak akışı [canlı denemede](../README.md#gerçek-claude-ile-dene) doğrulandı. [14 sentetik brief ile yapılan ilk katalog eval’inde](../eval/results/2026-12-09-catalog.md) Haiku low, Haiku medium ve Sonnet low 23/23 işlemi ilk denemede geçti. Haiku low en düşük ölçülen token maliyetine sahipti (0,006120 USD); Sonnet low bu koşuda en kısa toplam çağrı süresini verdi (47,450 saniye), fakat 0,073548 USD maliyetle. Ek doğruluk gözlenmediği için varsayılan `claude-haiku-5-5/low` kalır. Tek koşu genel kalite veya gecikme garantisi vermez.

**Alternatif ve bedeli:** İlk `net/http` önerisi yeni bağımlılık getirmiyordu. Buna karşılık SSE çerçeveleri, sağlayıcı hataları ve akış yönetimi için bize daha fazla kod bırakıyordu. SDK yeni bir bağımlılık getirir ve uygulamaya özgü JSON parçalarını veya iş kurallarını doğrulamaz. Daha yüksek effort veya Sonnet yapılandırılabilir; otomatik yedek ekleme.

### Kişiselleştirilmiş metni iş başlamadan sabitle

**Durum:** Kabul edildi. Bkz. [kişiselleştirme kabul ölçütleri](content/SPEC.md#kişiselleştirme-dilimi-ad-ve-soyadla-son-metni-doğrula).

**Seçim ve gerekçe:** `{{first_name}}` ve `{{last_name}}` ile her uygun alıcının son metnini ayrı hesapla. Kanal başına maksimum uzunluğu onayda göster. Gönderim başlatılırken güncel verilerle yeniden doğrula ve son metni işlerle birlikte tek işlemde sakla. Eksik kullanılan değer veya taşma, onayı ya da gönderimin tamamını durdurur. Denemelerde metin ve tekilleştirme karşılaştırması sabit kalır.

**Alternatif ve bedeli:** Ad ve soyadın en uzun değerlerini ayrı ayrı toplamak iki farklı kişiyi birleştirebilir ve geçerli mesajı engeller. İşçide her denemede adı okumak daha az veri saklar, ancak alıcı kaydı değişirse aynı teslimat anahtarıyla farklı metin oluşabilir. Hatalı alıcıları atlamak kısmi gönderim başlatır. Uzun metni kesmek veya varsayılan bir hitap eklemek onaylanan içeriği sessizce değiştirir.

### Git geçmişini okunabilir tut

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** `master` dalından başla, kapsamı dar ve kısa ömürlü dallar kullan. Doğrulanan commit’leri `git merge --ff-only` ile birleştir. Gerektiğinde geri dönüşleri yeni commit’lerle kaydet.

**Alternatif ve bedeli:** Birleştirmeden önce commit’leri tek commit’te toplamak veya geçmişi yeniden yazmak. Bu, geçmişi kısaltır ama faydalı adımları ve seçimlerin gerekçelerini gizler. Hızlı ileri birleştirme, dalları sırayla birleştirmeyi gerektirir. Dal geçmişleri ayrışırsa nasıl ilerleyeceğimize birlikte karar verelim.
