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

**Durum:** Öneri. Davranış [içerik spec’inde](content/SPEC.md#claude-dilimi-kitle-kuralı-ve-akan-taslak) onaylandı. İstemci ve model seçimi onay bekliyor.

**Seçim ve gerekçe:** Go `net/http` ile [Claude Messages API](https://platform.claude.com/docs/en/api/messages/create) kullan. [JSON çıktısını](https://platform.claude.com/docs/en/build-with-claude/structured-outputs) hem kitle hem taslak için şemayla iste. Go’nun kural ve içerik doğrulaması son sözü söyler. İlk model olarak [Claude Haiku 5.5](https://platform.claude.com/docs/en/models/haiku-5-5/overview) (`claude-haiku-5-5`, `low` effort) önerilir. Dar sözlük ve kısa metinlerde düşük maliyetli bir başlangıçtır; katalogdaki gerçek performansı ve hesabın erişimi doğrulanmadı.

**Alternatif ve bedeli:** Resmî Go SDK, SSE olaylarını ve HTTP protokolünü üstlenir; yeni bağımlılık getirir ve uygulamaya özgü parça ayrıştırmasını çözmez. Doğrudan HTTP seçimi, sınırlı olay kümesini ve eksik akışı test etme yükünü bize bırakır. Daha yüksek effort veya Sonnet, kalite için değerlendirilebilir; [canlı karşılaştırma](content/TASKS.md#canlı-claude-karşılaştırması) ölçüm yapana kadar bunları varsayılan veya otomatik yedek olarak ekleme.

### Git geçmişini okunabilir tut

**Durum:** Kabul edildi.

**Seçim ve gerekçe:** `master` dalından başla, kapsamı dar ve kısa ömürlü dallar kullan. Doğrulanan commit’leri `git merge --ff-only` ile birleştir. Gerektiğinde geri dönüşleri yeni commit’lerle kaydet.

**Alternatif ve bedeli:** Birleştirmeden önce commit’leri tek commit’te toplamak veya geçmişi yeniden yazmak. Bu, geçmişi kısaltır ama faydalı adımları ve seçimlerin gerekçelerini gizler. Hızlı ileri birleştirme, dalları sırayla birleştirmeyi gerektirir. Dal geçmişleri ayrışırsa nasıl ilerleyeceğimize birlikte karar verelim.
