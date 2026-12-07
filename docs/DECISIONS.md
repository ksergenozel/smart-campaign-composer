# Kararlar

## Uçtan uca küçük dilimler teslim et

**Seçim:** Önce API anahtarı olmadan çalışan bir uçtan uca demo çıkar. Ardından aynı akışı güçlendir. Yedi alan, dokümanları düzenlemek için kullanılır.

**Alternatif:** Birleştirmeden önce her alanı ayrı ayrı tamamlamak. Bu yaklaşım kullanıcı akışıyla ilgili geri bildirimi geciktirir ve bileşenlerin birlikte çalışmasındaki eksikleri geç ortaya çıkarır.

## Git geçmişini okunabilir tut

**Seçim:** `master` dalından başla, kapsamı dar ve kısa ömürlü dallar kullan. Doğrulanan commit’leri `git merge --ff-only` ile birleştir. Gerektiğinde geri dönüşleri yeni commit’lerle kaydet.

**Alternatif:** Birleştirmeden önce commit’leri tek commit’te toplamak veya geçmişi yeniden yazmak. Bu, geçmişi kısaltır ama faydalı adımları ve seçimlerin gerekçelerini gizler. Hızlı ileri birleştirme, dalları sırayla birleştirmeyi gerektirir. Dal geçmişleri ayrışırsa nasıl ilerleyeceğimize birlikte karar verelim.

## İlk Vue dilimini Go üzerinden sun

**Seçim:** Vue uygulamasını Docker içinde derle. Derlenmiş sayfayı ve API’yi tek Go servisiyle sun. Değerlendiren kişi tek port kullanır; sayfa API’ye aynı kaynaktan erişir. Sağlayıcı sınırında sahte dil modeli kullan. Sağlayıcılar aynı sunucu tarafı doğrulamasından geçsin.

**Alternatif:** Go ve Vue’yu ayrı servislerde çalıştırmak. Ayrı bir ön yüz geliştirme servisi değişiklikleri anında gösterir ancak ilk dilime ikinci bir servis ve API yönlendirme ayarı ekler. Yalnızca ön yüz geliştirme akışı bunu gerektirirse yeniden değerlendir.
