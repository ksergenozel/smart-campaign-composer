# Case inceleme rehberi

Çalıştırmak ve tarayıcıda denemek için [ana README’den](../README.md) başla. Bu sayfa, [case gereksinimlerini](CASE.md) uygulama ve doğrulama kanıtıyla eşler. [Teslim e-postası](EMAIL.md) özgün kaynak olarak saklanır.

## Gereksinim ve kanıt

| Case ne istiyor? | Nereden doğrulanır? |
| --- | --- |
| **Claude, doğrulanmış segment ve gerçek eşleşme sayısı.** Model çıktısı SQL olarak çalışmamalı. | [Claude HTTP testleri](../backend/internal/claude/audience_test.go), [kural ayrıştırma ve katalog testleri](../backend/internal/audience/catalog_test.go), [kanal sayıları ve kaydedilen önizleme](../backend/internal/audience/preview_db_test.go). [Kitle doğrulama kaydı](audience/PLAN.md). |
| **Akan SMS/e-posta, düzenleme, insan onayı ve kişiselleştirme.** Son metin kanal limitlerine uymalı. | [Akış ve iptal testleri](../backend/internal/claude/draft_test.go), [şablon testleri](../backend/internal/draft/template_test.go), [onay testleri](../backend/internal/approval/handler_test.go). [İçerik](content/PLAN.md) ve [onay](approval/PLAN.md) doğrulama kayıtları. |
| **Asenkron, izinli ve tekilleştirilmiş sahte gönderim.** Kanal başına en fazla 100 çağrı/s, sınırlı yeniden deneme ve `429`. | [Onaya bağlı işlemler, izin ve atomiklik](../backend/internal/delivery/handler_test.go), [hız, yeniden başlatma ve tekilleştirme](../backend/internal/delivery/reliability_test.go), [Sahte sağlayıcı hata senaryosu testi](../backend/internal/delivery/mock_test.go). [Gönderim doğrulama kaydı](delivery/PLAN.md). |
| **Canlı durum, sağlık ve ölçüm.** | [Sağlık, kalıcı sayaç ve canlı yeniden deneme testleri](../backend/internal/delivery/tracking_test.go). [PostgreSQL kesintisi ve toparlanma kaydı](tracking/PLAN.md). |
| **Tek komut kurulum ve anahtarsız test.** | [Compose](../compose.yaml), [test Compose projesi](../compose.test.yaml), [Makefile](../Makefile) ve [temiz kopya provası](handoff/PLAN.md#temiz-kopya-provası). |

## Tasarım ve teslim

- [Karar haritası](DECISIONS.md), uygulanan seçimleri, alternatifleri ve bedellerini açıklar. Alanların `SPEC.md` dosyaları kabul ölçütlerini, `PLAN.md` dosyaları test ve doğrulama kayıtlarını, `TASKS.md` dosyaları iş durumunu gösterir. İlk dilimlerin geçmiş kararları ve sınırları korunur; bugünkü davranış için ana README’yi kullan.
- [Teslim kontrol listesi](handoff/TASKS.md), yayın öncesi açık adımları gösterir. [AI oturum dizini](../ai-sessions/README.md), ham dışa aktarımlar için ayrılmıştır. İnceleme ve maskeleme bitmeden bu kayıtlar yayımlanmaz.
