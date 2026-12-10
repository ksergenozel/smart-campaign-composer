# Kitle görevleri

## Kural sözleşmesi ve brief kataloğu

**Durum:** İlk sözlük ve katalog yaklaşımı seçildi. Bu bölüm kapsamın gerekçesini ve ertelenen seçenekleri not eder; davranış için [spec’i](SPEC.md#kitle-dilimi-brief-kataloğu-kural-sözleşmesi-ve-seed) kullan.

- Pazarlamacı kısa bir doğal dil brief’i yazar. Kampanya amacı, teklif ve ton içerik üretimine; şehir ve olay koşulları kitleye aittir. Brief’te açıkça istenmeyen bir filtre uydurma. Belirsiz veya desteklenmeyen kural varsa tüm segmenti durdur ve açıklama iste; kuralı düşürüp kitleyi genişletme. Kanal izinleri modelden bağımsız uygulanır.
- Küçük bir örnek ve test kataloğuyla başla: `id`, `brief`, `expected_outcome` ve kabul edilen örneklerde `expected_segment` ile sabit seed üzerindeki beklenen alıcılar veya eşleşme sayısı. Amaç, davranış kategorisi ve karmaşıklık yalnızca örnekleri gruplayacaksa test etiketi olsun. Bu dilime katalog ekranı, veritabanı tablosu veya zorunlu brief formu ekleme.
- `not_in` için eksik değer davranışını; `gte`, `gt`, `lte`, `lt` için sayısal alanı ve birimi önce tanımla. `before_days`, `this_month`, `last_month`, `this_week`, `last_week`, `x month` ve `all_time` örnek ihtiyacı doğdukça değerlendirilir. Kural sözleşmesinde referans anı, saat dilimi, kayan ve takvim penceresi farkı ile başlangıç/bitiş sınırları açık olmalı; ortak filtreyi sabit saatle doğrula.
- Örnek brief: `city = İstanbul` VE son 30 günde `cart_add` var VE aynı pencerede `purchase` yok. Model yalnızca yapılandırılmış aday kural üretir; sunucu alan, operatör ve değerleri doğrular, parametreli sorguyu kendisi kurar. Katalog, [canlı Claude karşılaştırmasına](../content/TASKS.md#canlı-claude-karşılaştırması) da girdi olur.

## Tamamlananlar

- [x] Seçilmeyen dil gruplarında Gönderme seçeneğini varsayılan yap. [Ölçütler](SPEC.md#seçilmeyen-dil-gruplarında-varsayılan) · [Doğrulama](PLAN.md#seçilmeyen-dil-gruplarında-varsayılan).

- [x] Seed’i 5.000 kişiye çıkar ve ayrı Samsun demosunu 350 kişi, 250 SMS ve 300 e-posta ile doğrula. [Ölçütler](SPEC.md#geniş-demo-kitlesi) · [Doğrulama](PLAN.md#geniş-demo-kitlesi).

- [x] Segment değerlerinin SQL metnine karışmadığını PostgreSQL, sorgu kaydı ve Claude önizleme testleriyle doğrula. [Ölçütler](SPEC.md#segment-değerlerini-sql-parametresi-olarak-koru) · [Sonuç](PLAN.md#segment-değerlerinin-sql-parametreleri).

- [x] Dil dağılımını, gönderim seçimini ve canlı sayaçları tek akışta göster. [Doğrulama](PLAN.md#dil-dağılımını-ve-gönderim-kararını-birleştir).

- [x] Önizlemeye göre büyüyen kanal kitlesini onayda ve başlatmada engelle. [Doğrulama](PLAN.md#kanal-kitlesi-büyürse-yeniden-önizle).

- [x] Kitle önizlemesinde geçen süreyi göster ve iptal etmeye izin ver. [Doğrulama](PLAN.md#kitle-önizlemesini-iptal-et).
- [x] Taze kurulumda İstanbul örneğinin ilk önizlemesini testle aynı sayıya getir. [Doğrulama](PLAN.md#istanbul-örneğinin-ilk-önizlemesi).
- [x] Anahtarsız modda tanınan katalog brief’i için kayıtlı segmenti çalıştır. [Doğrulama](PLAN.md#anahtarsız-demoda-katalog-örnekleri).

- [x] Taze seed’de İstanbul örneğini genişlet, mevcut kitlenin şehirlerini koru. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-istanbul-örneğini-zenginleştir).
- [x] Sahte telefon çakışmasını gider. [Kabul ölçütleri](SPEC.md#teslim-dilimi-sahte-sms-hedeflerini-benzersiz-yap) · [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-sahte-sms-hedeflerini-benzersiz-yap).

- [x] Toplam eşleşmeyi ve kanal bazında uygun kişi sayılarını ayrı göster. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-kanal-bazında-uygun-alıcı-sayıları).
- [x] Kural sözleşmesini, brief kataloğunu ve PostgreSQL seed’ini bağla; önizleme ve gönderimi aynı kuralla doğrula. [Doğrulama kaydı](PLAN.md#tamamlanan-dilim-brief-kataloğu-kural-sözleşmesi-ve-seed).
- [x] Kampanya isteğinden kitle önizlemesine klavyeyle geç. [Doğrulama kaydı](PLAN.md#doğrulama).
