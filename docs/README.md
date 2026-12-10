# Case inceleme rehberi

Projeyi çalıştırmak için [ana README’den](../README.md) başla. Bu sayfa, değerlendiricinin gereksinimden ilgili karara ve test kanıtına gitmesini sağlar.

[Case metni](CASE.md) · [Teslim e-postası](EMAIL.md) · [Mimari kararlar](DECISIONS.md) · [Doğrulama kanıtları](VERIFICATION.md) · [Teslim kontrol listesi](handoff/TASKS.md)

Ana README, güncel kurulum, demo, mimari, LLM seçimi ve ölçüm özetinin giriş noktasıdır. Karar ve kanıt belgeleri ayrıntıya iner. Alanlardaki çalışma kayıtları, geliştirme sırasını ve o sırada elde edilen sonuçları korur.

## Gereksinimden kanıta

| Gereksinim | Ne doğrulandı? | Kanıt |
| --- | --- | --- |
| **01 · Kitle:** Claude çıktısı doğrulansın ve eşleşme sayısı gösterilsin. | SQL benzeri şehir değerleri sıfır eşleşme verir; `users` tablosu korunur. Şehir, olay türü ve pencerenin zaman sınırları SQL argümanı olarak bağlanır. Claude önizleme yolu pgx sınırında ayrıca doğrulandı. Claude kanal önerebilir; kitle ve kanal uygunluğu değişmez. Son seçim onaylı içerikte saklanır. | [Kanal seçimi](approval/PLAN.md#kampanya-kanallarını-seç) · [Parametre ve olumsuz prova](audience/PLAN.md#segment-değerlerinin-sql-parametreleri) · [Claude kitle testleri](../backend/internal/claude/audience_test.go) · [Kural ve katalog](../backend/internal/audience/catalog_test.go) · [Önizleme testleri](../backend/internal/audience/preview_db_test.go) |
| **İçerik ve onay:** SMS ve e-posta aksın, insan düzenleyip onaylasın. | Kesik veya geçersiz taslak tamamlanmış sayılmaz. Yalnız seçilen kanallar üretilir ve doğrulanır. Onay tek başına gönderim başlatmaz. | [Akış testleri](../backend/internal/claude/draft_test.go) · [Şablon testleri](../backend/internal/draft/template_test.go) · [Onay testleri](../backend/internal/approval/handler_test.go) · [Tarayıcı provası](../tests/browser/smoke.cjs) |
| **Teslimat:** Kuyruk, izin, hız sınırı ve yeniden deneme. | İşler kalıcıdır. Her denemeden önce kanal uygunluğu kontrol edilir. Tekilleştirme, belirsiz kabul, kanal başına 100 çağrı/sn üst sınırı ve `429` beklemesi ayrı test edilir. | [Hata senaryoları](VERIFICATION.md#hata-senaryoları) · [Gönderim kararları](delivery/DECISIONS.md) |
| **Takip:** Canlı durum, health ve metrics. | Durum ve metrikler kayıtlı işlerden hesaplanır. Veritabanına erişilemediğinde API uygun hata döndürür; duraklayan işçi sağlık ve teslimat uyarısına yansır. | [Takip testleri](../backend/internal/delivery/tracking_test.go) · [Takip kararları](tracking/DECISIONS.md) |
| **Teslim:** Tek komutla kurulum, anahtarsız testler ve incelenebilir geçmiş. | Compose sentetik veri ve mock sağlayıcıyla açılır. `make test` Vitest ve Go/PostgreSQL süitlerini çalıştırır. | [Kurulum](../README.md#hızlı-başlangıç) · [Testler](../README.md#testler) · [CI kanıtı](handoff/TASKS.md#tamamlananlar) |

## İsteğe bağlı çalışmalar

- **Zamanlama:** [API kapalıyken saati geçen gönderimin toparlanma testi](../tests/compose/scheduled-restart.sh).
- **Alıcı dili ve A/B:** [Tarayıcıda dil yönlendirmesi](../README.md#bir-de-şunları-dene) ve [A/B atama ve yeniden deneme testleri](../backend/internal/delivery/ab_test.go).
- **Gerçek Claude:** [Canlı API provaları](VERIFICATION.md#canlı-claude-provaları). [Brief kataloğu, model karşılaştırması ve ölçüm özetleri](../README.md#eval-ve-ölçümler) anahtarsız test süitinden ayrı kanıtlardır.

## Geliştirme kayıtları

[Retrospektif](RETROSPECTIVE.md), bulguları nasıl yakaladığımızı ve süreçte neyi değiştirdiğimizi gösterir. [Çalışma dokümanları rehberi](WORKFLOW.md#belge-rolleri), güncel ürün anlatımının, kanıtların ve tarihsel alan kayıtlarının nerede tutulduğunu açıklar.

[Geliştirme ortamı](../HARNESS.md) bu case’te kullandığımız Pi iş akışını anlatır. [AI oturum arşivi](../ai-sessions/README.md), tarih bazında ham kayıtları ve okunabilir Markdown kopyalarını sunar. Son teslim durumu [kontrol listesinde](handoff/TASKS.md).
