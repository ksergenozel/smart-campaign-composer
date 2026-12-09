# İçerik görevleri

## Canlı Claude karşılaştırması

**Durum:** Haiku 5.5 low/medium ve Sonnet 5.5 low seçildi. İlk canlı koşu tamamlandı. [Sonuç tablosu](../../eval/results/2026-12-09-catalog.md).

- `make test` anahtarsız kalır. Gerçek Claude denemesi ayrı ve açıkça başlatılan bir komutla, yalnızca sahte brief’lerle ve `ANTHROPIC_API_KEY` ile çalışır. Çağrı ve token bütçesini önceden sınırla; anahtarı veya alıcı verisini kayda yazma.
- Mevcut dar sözleşmeyle erken bir canlı duman testi yapılabilir. Anlamlı model karşılaştırmasını [katalog ve seed](../audience/TASKS.md#kural-sözleşmesi-ve-brief-kataloğu) hazırken yap. Hesabın erişebildiği kesin Haiku ve Sonnet model kimlikleri ile `low`/`medium` desteğini [Anthropic model yeteneklerinden](https://platform.claude.com/docs/en/api/http/beta/models) doğrula; desteklenmeyen kombinasyonu çalıştırma.
- Aynı brief, prompt/şema sürümü, seed ve referans saatiyle kıyasla. Beklenen kabul/açıklama/red sonucunu, kanonik segment ve hedef alıcıları, uydurulan/düşürülen filtreleri, SMS/e-posta ve kişiselleştirme kontrolünü ayrı ölç. İçerik metnini birebir karşılaştırma. Gecikme, içerik için ilk parça süresi ve token/maliyet verisini kaydet; örnek sayısını belirt.
- Önce doğruluk ve güvenlik eşiğini kullan, eşik üstündeki adaylar arasında maliyet ve gecikmeyi karşılaştır. Seçilen modeli ve alternatifleri karar kaydına, canlı çalışma yapıldıysa temizlenmiş kanıtı README’ye ekle.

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
