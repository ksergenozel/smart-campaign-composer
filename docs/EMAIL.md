# Case Hakkında

Senden, bir pazarlamacının doğal dille yazdığı kampanya isteğini Claude kullanarak hedef kitle segmentine ve SMS/e-posta içeriklerine dönüştüren, bu içerikleri kullanıcı onayına sunan, gönderim sürecini yöneten ve sonuçları canlı olarak takip etmeyi sağlayan uçtan uca bir sistem geliştirmeni bekliyoruz.

Bağlam, fonksiyonel gereksinimler, teknoloji tercihleri ve teknik değerlendirme kriterlerinin tamamını case içerisinde bulabilirsin.

## Teslim etmeni beklediğimiz çıktılar:

- GitHub veya GitLab repository linki
- `docker compose up` ile tek komutla kurulum (seed verisi ve mock provider dahil)
- `make test` ile çalıştırılabilir testler. Testler, bilgisayarda Docker dışında hiçbir şey kurulu değilken (Go, Node, PHP vb. olmadan) ve API key olmadan çalışmalı.
- `README.md`: kurulum adımları, kısa bir mimari özeti ve yetiştiremediğin noktalar
- `DECISIONS.md`: önemli teknik kararların, alternatiflerin ve tercih nedenlerini
- `ai-sessions/`: AI ile yaptığın çalışma oturumlarının export’ları (ayrıntılar aşağıda)

Çalışmanı tamamladığında repository linkini bu maile reply all yaparak iletebilirsin.

Repoyu süreç sonuçlanana kadar public tut, değerlendirme sırasında repoya erişemezsek tesliminizi inceleyemiyoruz.

# Değerlendirmede Nelere Dikkat Ediyoruz?

Bu case ile yalnızca çalışan bir ürün ortaya çıkarıp çıkaramadığını değil, bir mühendis olarak problemi nasıl ele aldığını, AI ile nasıl çalıştığını ve geliştirdiğin çözümün teknik sorumluluğunu nasıl üstlendiğini de anlamak istiyoruz.

Bu nedenle aşağıdaki konulara özellikle dikkat etmeni öneriyoruz:

## 1. AI Kullanımı ve Problem Çözme Yaklaşımın

Claude Code, Cursor ve benzeri AI araçlarını kullanmanı serbest bırakıyor, hatta teşvik ediyoruz.

Ancak bizim için önemli olan yalnızca AI yardımıyla ne kadar kod ürettiğin değil:

- Problemi AI’a nasıl aktardığın ve nasıl yapılandırdığın,
- AI’ı hangi aşamalarda ve nasıl yönlendirdiğin,
- Önerilen çözümleri sorgulayıp alternatifleri değerlendirmen,
- AI tarafından üretilen kodu anlayıp doğrulaman,
- Gerektiğinde hataları tespit ederek kendi teknik kararlarınla süreci ilerletmen.

AI’ı yalnızca kod üreten bir araç olarak değil, birlikte çalıştığın ancak teknik kararlarını senin yönettiğin bir geliştirme aracı olarak kullanmanı bekliyoruz.

## 2. Teknik Mimari ve Kararların

Yalnızca hangi teknolojileri kullandığına değil, neden tercih ettiğine de bakıyoruz.

- Mimari tercihlerinin problemin ihtiyaçlarıyla uyumlu olması,
- Bileşenler arasındaki sorumlulukların net ayrılması,
- Güvenlik, ölçeklenebilirlik ve sürdürülebilirliğin düşünülmesi,
- Gereksiz karmaşıklık yaratmadan doğru teknik çözümlerin tercih edilmesi,
- Alternatif yaklaşımların ve trade-off’ların değerlendirilmesi bizim için önemli.

Özellikle `DECISIONS.md` dosyasında yalnızca ne yaptığını değil, neden o şekilde yaptığını da görmek istiyoruz. Daha büyük bir mimari, tek başına daha iyi bir değerlendirme anlamına gelmiyor.

## 3. Fonksiyonel Gereksinimler ve Güvenilirlik

Uygulamanın yalnızca ideal senaryoda (happy path) çalışmasını yeterli görmüyoruz.

Özellikle şunlara dikkat etmeni öneriyoruz:

- AI çıktılarının doğruluğu ve güvenli şekilde işlenmesi,
- Veri doğrulama ve kullanıcı izinleri,
- Eşzamanlı işlemler ve tekrar eden isteklerin yönetimi,
- Hata durumları, retry mekanizmaları ve sistemin dayanıklılığı,
- Mesaj gönderim sürecinin güvenilirliği,
- Temel kullanıcı akışının uçtan uca çalışması.

Burada önemli olan, yalnızca gereksinimleri karşılayan değil, beklenmeyen durumlarda da kontrollü ve öngörülebilir davranan bir sistem geliştirebilmen.

## 4. Test, Doğrulama ve Çalışan Ürün

Geliştirdiğin çözümün gerçekten çalıştığını gösterebilmen değerlendirmemizin önemli bir parçası.

- Temel akışların ve kritik senaryoların test edilmesi,
- Olumlu ve olumsuz senaryoların değerlendirilmesi,
- Testlerin çalıştırılabilir ve sonuçlarının doğrulanabilir olması,
- Uygulamanın `README`’deki adımlar izlenerek ek müdahale olmadan kurulabilmesi,
- Mock servislerle API key gerektirmeden test edilebilmesi,
- Frontend ve backend arasındaki akışın bütünlüklü çalışması bizim için önemli.

Çözümün çalıştığını varsaymak yerine, bunu nasıl doğruladığını görmek istiyoruz.

Uygulamayı gerçek Claude API’siyle denemek isteğe bağlı. Denediysen bunu `README`’de belirt ve kanıtını ekle (ör. çıktılar, loglar, session kaydındaki ilgili bölüm). Kanıtı olmayan bir iddiayı doğrulayamıyoruz.

## 5. AI ile Geliştirmeye Uygun Proje Yapısı ve Dokümantasyon

Projenin yalnızca bugün çalışması değil, yarın başka bir geliştirici veya AI coding agent tarafından kolayca anlaşılabilir ve geliştirilebilir olması da bizim için değerli.

Bu kapsamda şunlara dikkat etmeni öneriyoruz:

- Proje yapısının anlaşılır ve modüler olması,
- `README` ve teknik dokümantasyonun güncel ve doğru olması,
- AI araçları için oluşturduğun yönergelerin projeye özgü ve uygulanabilir olması,
- Kullanıyorsan `CLAUDE.md`, rules, skills ve hooks gibi yapılandırmaların gerçekten projeyi desteklemesi ve teslim anında güncel olması,
- Dokümantasyonda belirttiğin komutların ve süreçlerin çalışıyor olması.

Bu araçları yalnızca kullanmış olmak için eklemeni beklemiyoruz. Önemli olan, geliştirme sürecine gerçekten değer katmaları.

## 6. Kapsam ve Önceliklendirme

Her şeyi yetiştirmeni beklemiyoruz. Bonus özelliklerin tamamını geliştirmek yerine, temel gereksinimleri doğru ve güvenilir şekilde tamamlamanı tercih ediyoruz.

Zamanını yönetirken şunları öneriyoruz:

- Öncelikle core akışa odaklan,
- Geliştirdiğin özellikleri uçtan uca tamamla,
- Yetiştiremediğin veya bilinçli olarak kapsam dışında bıraktığın noktaları `README`’de açıkça belirt,
- Bilinen sınırlamaları ve geliştirme fırsatlarını şeffaf şekilde paylaş.

Eksiklerini yazmak sana puan kaybettirmez; bilinen bir eksiği gizlemek ise kaybettirir. Bu yüzden teslimden önce `README`’deki sınırlamalar bölümünü silmemeni, güncel tutmanı rica ediyoruz.

Case içerisinde yer alan bonus maddeler tamamen isteğe bağlı.

# AI Session Kayıtları, Commit Geçmişi ve Araçlara Erişim

Case boyunca AI ile yaptığın tüm çalışma oturumlarının export’larını `ai-sessions/` klasörüne eklemeni istiyoruz:

- Claude Code için `/export` çıktısını, claude.ai için paylaşım linklerini kullanabilirsin.
- Ham export istiyoruz. Özetlenmiş, yeniden yazılmış ya da sonradan düzenlenmiş metinler yerine oturumun kendisini görmek istiyoruz.
- Göndermeden önce API key’leri, şifreleri ve kişisel bilgileri maskele; ama konuşmanın kendisini silme ya da özetleme. Bir oturumu paylaşamıyorsan, nedenini `ai-sessions/README.md`’de belirt.
- Claude dışında kullandığın her aracı da (ChatGPT, Gemini, Cursor, Codex vb.) belirt ve kayıtlarını ekle. Prompt’larını başka bir AI aracına yazdırdıysan bunu da açıkça yaz; bu kendi başına bir sorun değil, gizlenmesi bir sorun.

Commit geçmişiyle ilgili rica ettiğimiz birkaç şey var:

- Çalışmanı küçük ve anlamlı adımlarla commit’le; tek seferde büyük bir commit atma.
- Geçmişi yeniden yazma (squash, rebase ile geçmişi silme, force push yapma).
- Son session export’undan sonra yaptığın değişikliklerin de bir session kaydı olsun.

Bu kayıtları ne kadar AI kullandığını ölçmek için değil; problemleri nasıl ele aldığını, AI’ın önerilerine nasıl yaklaştığını, hangi kararları aldığını ve çıktıları nasıl doğruladığını anlamak için inceliyoruz.

AI kullanımı konusunda herhangi bir sınırlamamız bulunmuyor; ancak ortaya çıkan çözümü anlamanı, açıklayabilmeni ve teknik olarak sahiplenebilmeni bekliyoruz.
