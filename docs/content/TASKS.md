# İçerik görevleri

## Canlı Claude karşılaştırması

**Durum:** İki canlı koşu tamamlandı. [İlk 14 brief](../../eval/results/2026-12-09-catalog.md) · [Genişletilmiş 26 brief](../../eval/results/2026-12-09-complex-catalog.md) · [Model kararı](../DECISIONS.md#claudeu-kitle-ve-taslak-üretimine-bağla).

- `make test` anahtarsız kalır. Gerçek Claude denemesi ayrı ve açıkça başlatılan bir komutla, yalnızca sahte brief’lerle ve `ANTHROPIC_API_KEY` ile çalışır. Çağrı ve token bütçesini önceden sınırla; anahtarı veya alıcı verisini kayda yazma.
- Eval aynı sentetik brief’lerde beklenen segmenti veya açıklama sonucunu ve taslak kontrollerini kıyaslar. Alıcı eşleşmesi ve onay akışı ayrı PostgreSQL testlerinin kapsamındadır. [Yöntem ve vakalar](PLAN.md#karmaşık-brief-katalog-evali).

## Tamamlananlar

- [x] Bütçe kontrollü [Claude katalog eval’ini](PLAN.md#claude-katalog-evali) doğrula ve üç model/effort çiftiyle çalıştır.

- [x] Claude modelini ve effort değerini ortam değişkeninden seç; varsayılanlar `claude-haiku-5-5` ve `low` kalır. [Doğrulama](PLAN.md#etkin-dilim-claude-model-ve-effort-ayarı).

- [x] Claude sağlayıcı hatalarını ret ve erişilememe olarak göster. [Doğrulama](PLAN.md#claude-sağlayıcı-hata-sınıfları).

- [x] Ad yer tutucularını bağımsız kullan. [Doğrulama](PLAN.md#bağımsız-ad-yer-tutucuları).

- [x] Brief dışı yüzde veya tutar içeren üretimi reddet; pazarlamacının düzenlemesini koru. [Doğrulama](PLAN.md#üretilen-taslakta-teklif-doğruluğu).

- [x] Akan taslakları dil/varyant başına sınırlı düzelt. [Doğrulama](PLAN.md#tamamlanan-dilim-geçersiz-akan-claude-taslağını-düzelt).
- [x] Geçersiz Claude kitle çıktısını en fazla iki düzeltmeyle kurtar. [Doğrulama](PLAN.md#tamamlanan-dilim-geçersiz-claude-kitle-çıktısını-düzelt).

- [x] İki onaylı A/B varyantını dengeli ve kalıcı biçimde ata, sonuçları ayrı izle. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-ab-varyantları).
- [x] Claude ile seçilen dillerde taslak üret ve onaylı dil yönlendirmesini doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-alıcının-diline-göre-içerik).
- [x] Sabit modelle üç katalog örneğinin canlı sonucunu doğrula ve yayımlanabilir kanıtı kaydet. [Canlı sonuçlar](PLAN.md#canlı-claude-kitle-doğrulaması).
- [x] Üç katalog örneğinde bağdaştırıcı ve PostgreSQL davranışını anahtarsız doğrula. [Test ve olumsuz prova kaydı](PLAN.md#tamamlanan-adım-claude-kitle-koşullarını-anahtarsız-doğrula).
- [x] `{{first_name}}` ve `{{last_name}}` ile oluşan son metni onayda ve gönderimde doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-ad-ve-soyadla-kişiselleştirme).
- [x] Claude bağdaştırıcısını kitle ve akan taslak üretimine bağla. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-claude-bağdaştırıcısı).
- [x] Kitleden içeriğe klavyeyle geç; akan taslağı, son doğrulamayı, geri dönüşü ve hata sonrası yeniden denemeyi doğrula. [Doğrulama kaydı](PLAN.md#doğrulama).
