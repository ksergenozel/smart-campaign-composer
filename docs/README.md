# Case inceleme rehberi

Projeyi çalıştırmak için [ana README’den](../README.md) başla. Bu sayfa, değerlendiricinin gereksinimden ilgili karara ve test kanıtına gitmesini sağlar.

[Case metni](CASE.md) · [Teslim e-postası](EMAIL.md) · [Mimari kararlar](DECISIONS.md) · [Doğrulama kanıtları](VERIFICATION.md) · [Teslim kontrol listesi](handoff/TASKS.md)

## Gereksinimden kanıta

| Gereksinim | Ne doğrulandı? | Kanıt |
| --- | --- | --- |
| **Kitle:** Claude çıktısı doğrulansın ve eşleşme sayısı gösterilsin. | Desteklenen kural PostgreSQL’de parametreli sorguya çevrilir. Kitle ve kanal uygunluğu ayrı sayılır. Kural, referans zamanı ve kanal sayıları saklanır. | [Claude kitle testleri](../backend/internal/claude/audience_test.go) · [Kural ve katalog](../backend/internal/audience/catalog_test.go) · [Önizleme testleri](../backend/internal/audience/preview_db_test.go) |
| **İçerik ve onay:** SMS ve e-posta aksın, insan düzenleyip onaylasın. | Kesik veya geçersiz taslak tamamlanmış sayılmaz. Kişiselleştirilmiş SMS ve konu sınırları sunucuda doğrulanır. Onay tek başına gönderim başlatmaz. | [Akış testleri](../backend/internal/claude/draft_test.go) · [Şablon testleri](../backend/internal/draft/template_test.go) · [Onay testleri](../backend/internal/approval/handler_test.go) · [Tarayıcı provası](../tests/browser/smoke.cjs) |
| **Teslimat:** Kuyruk, izin, hız sınırı ve yeniden deneme. | İşler kalıcıdır. Her denemeden önce kanal uygunluğu kontrol edilir. Tekilleştirme, belirsiz kabul, kanal başına 100 çağrı/sn üst sınırı ve `429` beklemesi ayrı test edilir. | [Hata senaryoları](VERIFICATION.md#hata-senaryoları) · [Gönderim kararları](delivery/DECISIONS.md) |
| **Takip:** Canlı durum, health ve metrics. | Durum ve metrikler kayıtlı işlerden hesaplanır. Veritabanına erişilemediğinde API uygun hata döndürür; duraklayan işçi sağlık ve teslimat uyarısına yansır. | [Takip testleri](../backend/internal/delivery/tracking_test.go) · [Takip kararları](tracking/DECISIONS.md) |
| **Teslim:** Tek komutla kurulum, anahtarsız testler ve incelenebilir geçmiş. | Compose sentetik veri ve mock sağlayıcıyla açılır. `make test` Vitest ve Go/PostgreSQL süitlerini çalıştırır. | [Kurulum](../README.md#hızlı-başlangıç) · [Testler](../README.md#testler) · [GitHub Actions](https://github.com/ksergenozel/smart-campaign-composer/actions/runs/48365572669) |

## İsteğe bağlı çalışmalar

- **Zamanlama:** [API kapalıyken saati geçen gönderimin toparlanma testi](../tests/compose/scheduled-restart.sh).
- **Alıcı dili ve A/B:** [Tarayıcıda dil yönlendirmesi](../README.md#bir-de-şunları-dene) ve [A/B atama ve yeniden deneme testleri](../backend/internal/delivery/ab_test.go).
- **Gerçek Claude:** [Canlı API provaları](VERIFICATION.md#canlı-claude-provaları) ve [26 brief’lik model karşılaştırması](../eval/results/2026-12-09-complex-catalog.md). Bu kanıtlar, anahtarsız test süitinden ayrıdır.

## Geliştirme kayıtları

[Retrospektif](RETROSPECTIVE.md), önemli bulguları nasıl yakaladığımızı ve süreçte neyi değiştirdiğimizi gösterir. Alanların `SPEC.md`, `PLAN.md` ve `TASKS.md` dosyaları kabul ölçütlerini, test adımlarını ve iş durumunu kaydeder. Eski dilimlerdeki planlar tarihsel kayıttır; güncel kullanım için ana README’yi izle.

[AI oturum arşivi](../ai-sessions/README.md), tarih bazında ham Pi kayıtlarına ve okunabilir Markdown kopyalarına bağlantı verir. Yayımlama öncesi kalan kontroller [teslim listesinde](handoff/TASKS.md).
