# Çalışma dokümanları

Her dilimin tek bir sahibi vardır. Diğer alanları etkiliyorsa ilgili dosyaya bağlantı ver. Aynı içeriği iki yerde yazma.

## Belge rolleri

| Belge | Ne içerir? |
|---|---|
| [Ana README](../README.md) | Güncel kurulum, demo, mimari, model ayarları ve sınırlar. |
| [Case inceleme rehberi](README.md) | Gereksinimleri ilgili karar ve doğrulama kanıtına bağlayan harita. |
| [Karar haritası](DECISIONS.md) ve alan belgeleri | Teknik seçimler, alternatifler, kabul ölçütleri ve çalışma geçmişi. Eski prova sonuçları kendi sürümüne ait kanıttır. |

Yeni bilgi için önce mevcut belgeyi güncelle. Özgün [case metnini](CASE.md) ve [teslim e-postasını](EMAIL.md) kaynak olarak koru; bugünkü davranışın açıklamasını ürün rehberine yaz.

## Alan belgelerinin biçimi

| Dosya | Biçim |
|---|---|
| `TASKS.md` | **Etkin görev** altında en fazla bir açık sonuç; **Sıradaki** altında diğer sonuçlar; **Tamamlananlar** altında işaretli sonuç ve kanıt bağlantısı. |
| `SPEC.md` | **Çekirdek gereksinimler**; etkin iş varsa **Etkin dilim** altında hedef, gözlemlenebilir kabul ölçütleri, hata davranışı ve kapsam dışı. Varsa **Ertelenen bonus**. |
| `PLAN.md` | [Görev ve gereksinimlere bağlantı](infra/PLAN.md). Etkin iş için **Değişecek dosyalar**, **Kırmızı**, **Yeşil** ve **Doğrulama**. Testin beklenen ilk hatasını ve son kontrol komutunu yaz. Etkin iş yoksa ilk dilimi bir cümleyle belirt. |
| `DECISIONS.md` | [Karar haritasındaki kayıt biçimi](DECISIONS.md) kullanılır. |
