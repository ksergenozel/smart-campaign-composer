# Geliştirme ortamı: Pi + Herdr

Bu çalışmada kendi **Pi + Herdr** kurulumumu kullandım. Pi oturumları gereksinim tartışmalarını, kod ve test değişikliklerini ve doğrulama sonuçlarını kaydeder. Herdr, ajan oturumu ile uygulama ve test terminallerini ayırır. Claude Code, Codex ve Cursor deneyimim de var. Göreve göre model ve beceri seçebildiğim için bu çalışmada Pi’yi tercih ettim.

[Uygulamanın Claude API entegrasyonu](README.md#gerçek-claude-ile-dene) kampanya içeriği ve kitle kuralı üretir. Pi ve Herdr geliştirme araçlarıdır; uygulamayı çalıştırmak veya test etmek için gerekmez.

## Case iş akışı

[Projenin `AGENTS.md` dosyası](AGENTS.md) kapsamı, dil tercihlerini ve doğrulama kurallarını tanımlar. İlk anahtarsız demoyu küçük, uçtan uca geliştirme dilimleri izledi. [İlgili alan belgeleri](docs/WORKFLOW.md) kabul ölçütlerini ve doğrulama sonuçlarını kaydeder. Kapsam, teknik kararlar ve yayın onayı geliştiriciye aitti.

## Geliştirmede kullanılan beceriler

| Beceri | Bu çalışmadaki rolü |
| --- | --- |
| **Superpowers** | Kabul ölçütlerini ve iş dilimlerini planlama; hatayı testle gösterme, kök nedeni bulma ve sonucu yeni komut çıktısıyla doğrulama. |
| **Karpathy Guidelines** | Varsayımları açık yazma, değişiklikleri ilgili dosyalarla sınırlama ve ölçütleri test edilebilir kılma. |
| **Context7** | Kütüphane ve SDK davranışını ilgili belgelerden doğrulama. |
| **Playwright CLI** | Kampanya akışını tarayıcıda inceleme. Tekrar çalıştırılabilir uçtan uca prova `make test-browser` ile ayrı çalışır. |
| **Ponytail** | Çekirdek akışa öncelik verme; gereksiz bağımlılık ve soyutlamaları eleme. |
| **Commit** | İlgili değişiklikleri küçük commit’lerde toplama ve gerekçeyi commit mesajına yazma. |

[Oturum arşivi](ai-sessions/README.md) ham Pi kayıtlarını ve okunabilir Markdown çıktılarını içerir. [Retrospektif](docs/RETROSPECTIVE.md), hangi bulguların nasıl yakalandığını ve tamamlanamayan bağımsız inceleme denemesini kaydeder. [Doğrulama rehberi](docs/VERIFICATION.md) ürün testlerinin kanıtlarını gösterir.
