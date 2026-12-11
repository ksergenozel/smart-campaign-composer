# Teslim görevleri

## Etkin görev

- [x] README görsellerini ortak kadraj ve üç kampanyayla yenile. [Ölçütler](SPEC.md#üç-kampanyalı-çekim) · [Plan](PLAN.md#üç-kampanyalı-çekim).

- [x] Gönderim ekran görüntüsünü segment görseliyle aynı hizada çek. [Ölçütler](SPEC.md#etkin-dilim-readme-vitrini) · [Plan](PLAN.md#gönderim-görselinin-kadrajı).

- [x] README’nin başına Claude açıkken çekilmiş bir GIF ve altı ekran görüntüsünden oluşan vitrin ekle. [Ölçütler](SPEC.md#etkin-dilim-readme-vitrini) · [Plan](PLAN.md#readme-vitrini).

## Son yayın notu

Teslim listesi kapatıldı. Son yayında [AI oturum arşivinin](../../ai-sessions/README.md) kapsamı ve gizliliği, temiz klonda anahtarsız kurulum ve test, ayrıca uzak `master` commit’inin CI sonucu ve anonim erişimi kontrol edilir. Aşağıdaki kanıtlar, belirtilen sürümlere aittir.

## Tamamlananlar

- [x] Kampanya listesini dikey kartlara dönüştür ve planlanan saati yerel saatle göster. [Ölçütler](SPEC.md#kampanya-kartları-ve-planlanan-saat) · [Doğrulama](PLAN.md#kampanya-kartları-ve-planlanan-saat).

- [x] Belge yapısı onaylandı ve [çalışma rehberine](../WORKFLOW.md#belge-rolleri) işlendi. [Ana README](../../README.md) güncel ürünü anlatır; [inceleme rehberi](../README.md) gereksinimleri kanıta bağlar.
- [x] [GitHub deposu](https://github.com/ksergenozel/smart-campaign-composer) public ve anonim erişime açık. Depo bağlantısı teslim e-postasına iletildi; [uzak `make check` koşusu](https://github.com/ksergenozel/smart-campaign-composer/actions/runs/48365572669) `a99e1f1` için başarılı.
- [x] Üç ham Pi kaydı ve okunabilir Markdown kopyaları yayımlandı. İlk arşivdeki yerel kullanıcı bilgileri ve bir bağlantının kimlik bilgileri maskelendi; 198 mesaj çifti ham kayıtlarla yeniden karşılaştırıldı. Arşiv commit’i `821c66a` uzak `master`’da oturum açmadan doğrulandı; [GitHub Actions `make check` koşusu](https://github.com/ksergenozel/smart-campaign-composer/actions/runs/48415047338) başarılı.
- [x] Teslim belgelerinin konumu net: [README](../../README.md), [ana karar kaydı](../DECISIONS.md), [kanıt haritası](../README.md) ve kökteki `ai-sessions/`.

- [x] Kalıcı, anahtarsız tarayıcı provası ekle. [Doğrulama kaydı](PLAN.md#kalıcı-tarayıcı-provası).

- [x] [Teknik denetim açıklarını](PLAN.md#teslim-öncesi-açıkları-kapatma-sırası) kapat ve bonuslar sonrasında ürünü temiz klonda doğrula. [Son sürüm provası](PLAN.md#son-sürümün-temiz-kopya-provası).
- [x] Ana README’yi değerlendirici rehberine dönüştür ve temiz kopyada doğrula. [Doğrulama kaydı](PLAN.md#değerlendirici-rehberi).
- [x] Temiz kurulumda sağlayıcı hatasını ve yeniden denemeyi göster. [Doğrulama kaydı](PLAN.md#son-ürün-kontrolü).
- [x] Temiz kopyada anahtarsız kurulum, test ve klavye demosunu prova et; kayıtlı dosyaları ön taramadan geçir. [Prova kaydı](PLAN.md#temiz-kopya-provası).
