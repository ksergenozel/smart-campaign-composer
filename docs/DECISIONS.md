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

**Seçim ve gerekçe:** Onayları ve kalıcı gönderim kuyruğunu PostgreSQL’de tut. Sahte kullanıcıları, alışveriş olaylarını ve kanal izinlerini sonraki kitle diliminde aynı veritabanına ekle. Böylece Go API ve gönderim işçisi tek veritabanına dayanır. Ayrı kuyruk servisi ekleme. Kurulum `docker compose up` ile, testler API anahtarı olmadan Docker’da çalışmaya devam etmeli.

**Alternatif ve bedeli:** SQLite ayrı servis gerektirmez ve vaka ölçeğindeki sahte veri için yeterlidir; aynı veritabanı dosyasına yazan işlemleri sıraya alır. PostgreSQL eşzamanlı yazan işlemleri yönetmek için daha fazla seçenek sunar. Karşılığında Compose’a bir veritabanı servisi, Go sürücüsü ve veritabanı hazırlık kontrolü gerekir.

Veri modeli kararları için bkz. [onay ve gönderim kayıtları](delivery/DECISIONS.md#onay-gönderim-ve-işi-ayrı-kaydet) ve [sahte kullanıcılar ve olaylar](audience/DECISIONS.md#sahte-kullanıcıları-ve-olayları-ayrı-sakla).

### Claude’u kitle ve taslak üretimine bağla

**Durum:** Kabul edildi. [Davranış](content/SPEC.md#claude-dilimi-kitle-kuralı-ve-akan-taslak), SDK `v2.19.0` ve başlangıç modeli `claude-haiku-5-5` (`low`) onaylandı.

**Seçim ve gerekçe:** [Anthropic’in resmî Go SDK’sını](https://github.com/anthropics/anthropic-sdk-go) kullan. SDK, HTTP ve SSE olaylarının ayrıştırılmasını üstlenir. [Yapılandırılmış JSON](https://platform.claude.com/docs/en/build-with-claude/structured-outputs) kitle ve taslak çıktısını sınırlar. Uygulama geçerli bitişi, nihai JSON yapısını ve iş kurallarını ayrıca doğrular. Otomatik SDK yeniden denemelerini kapat; kullanıcı açıkça tekrar deneyebilsin. [Claude Haiku 5.5](https://platform.claude.com/docs/en/models/haiku-5-5/overview) (`claude-haiku-5-5`, `low` effort) dar sözlük ve kısa metinler için başlangıç modelidir. Katalog performansı ve hesabın erişimi doğrulanmadı.

**Alternatif ve bedeli:** İlk `net/http` önerisi yeni bağımlılık getirmiyordu. Buna karşılık SSE çerçeveleri, sağlayıcı hataları ve akış yönetimi için bize daha fazla kod bırakıyordu. SDK yeni bir bağımlılık getirir ve uygulamaya özgü JSON parçalarını veya iş kurallarını doğrulamaz. Daha yüksek effort veya Sonnet, [canlı karşılaştırmada](content/TASKS.md#canlı-claude-karşılaştırması) kalite için değerlendirilebilir; bu dilimde otomatik yedek ekleme.

### Kişiselleştirilmiş metni iş başlamadan sabitle

**Durum:** Öneri. [Kişiselleştirme kabul ölçütleri](content/SPEC.md#kişiselleştirme-dilimi-adı-yerleştir-ve-son-metni-doğrula) incelemede.

**Seçim ve gerekçe:** Onayda yalnız `{{first_name}}` içeren şablonu sakla. Gönderim başlatılırken uygun alıcıların son metnini üret, doğrula ve işlerle birlikte tek işlemde sakla. Bir alıcı veya kanal doğrulanamazsa hiçbir iş açma. Böylece kullanıcı açıkça düzeltip yeniden onaylayabilir. Denemeler boyunca metin ve tekilleştirme karşılaştırması sabit kalır.

**Alternatif ve bedeli:** İşçide her denemede adı okumak daha az iş verisi saklar ancak ad değişirse aynı teslimat anahtarıyla farklı metin gönderilebilir. Yalnız hatalı alıcıyı atlamak geçerli işleri ilerletir, fakat onaylanan kitlenin bir bölümüne gönderim başlamış olur. Metni kesmek veya varsayılan bir hitap eklemek onaylanmış içeriği sessizce değiştirir. İlk dilimde bu davranışlar kapsam dışı.

### Git geçmişini okunabilir tut

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** `master` dalından başla, kapsamı dar ve kısa ömürlü dallar kullan. Doğrulanan commit’leri `git merge --ff-only` ile birleştir. Gerektiğinde geri dönüşleri yeni commit’lerle kaydet.

**Alternatif ve bedeli:** Birleştirmeden önce commit’leri tek commit’te toplamak veya geçmişi yeniden yazmak. Bu, geçmişi kısaltır ama faydalı adımları ve seçimlerin gerekçelerini gizler. Hızlı ileri birleştirme, dalları sırayla birleştirmeyi gerektirir. Dal geçmişleri ayrışırsa nasıl ilerleyeceğimize birlikte karar verelim.
