# Geliştirme ortamı: Pi + Herdr

Bu case’te kendi **Pi + Herdr** kurulumumuzu kullandık. Pi oturumlarında gereksinimleri tartıştık, kodu ve testleri düzenledik, sonuçları kontrol ettik. Herdr, ajan oturumu ile uygulama ve test terminallerini ayrı tutmamızı sağladı. Claude Code, Codex ve Cursor ile de deneyimimiz var. Bu çalışmada görev bazında model ve beceri seçebildiğimiz mevcut Pi akışımızı tercih ettik.

[Uygulamanın Claude API entegrasyonu](README.md#gerçek-claude-ile-dene) kampanya içeriği ve kitle kuralı üretir. Pi ve Herdr geliştirme araçlarımızdır; uygulamayı çalıştırmak veya test etmek için gerekmez.

## Case iş akışı

[Projenin `AGENTS.md` dosyası](AGENTS.md) kapsamı, dil tercihlerini ve doğrulama kurallarını belirledi. İlk anahtarsız demodan sonra işi küçük, uçtan uca dilimlerle ilerlettik. Kabul ölçütlerini ve doğrulama sonuçlarını [ilgili alan belgelerinde](docs/WORKFLOW.md) tuttuk. İnsan kapsamı ve teknik kararları belirledi, demoyu inceledi ve yayına karar verdi.

## Kullandığımız beceriler

| Beceri | Case’te nasıl kullandık? |
| --- | --- |
| **Superpowers** | Kabul ölçütlerini ve küçük iş dilimlerini planladık. Düzeltmeye başarısız test ve kök neden ile başladık; sonucu yeni komut çıktısıyla doğruladık. |
| **Karpathy Guidelines** | Varsayımları görünür kıldık, değişiklikleri ilgili dosyalarla sınırladık ve başarı ölçütlerini test edilebilir yazdık. |
| **Context7** | Kütüphane ve SDK davranışlarını ilgili belgelerden kontrol ettik. |
| **Playwright CLI** | Kampanya akışını tarayıcıda inceledik. Depodaki tekrar çalıştırılabilir uçtan uca prova `make test-browser` ile ayrı çalışır. |
| **Ponytail** | Çekirdek akışı önce tamamladık; gereksiz bağımlılık ve soyutlamalardan kaçındık. |
| **Commit** | İlgili dosyaları küçük commit’lerde bir araya getirdik ve değişikliğin nedenini mesajda kaydettik. |

[Oturum arşivi](ai-sessions/README.md) ham Pi kayıtlarını ve okunabilir Markdown çıktılarını içerir. [Retrospektif](docs/RETROSPECTIVE.md), hangi bulguların nasıl yakalandığını ve tamamlanamayan bağımsız inceleme denemesini kaydeder. [Doğrulama rehberi](docs/VERIFICATION.md) ürün testlerinin kanıtlarını gösterir.
