# Teslim görevleri

## Kalan teslim kontrolleri

1. [ ] [AI oturum arşivinin](../../ai-sessions/README.md) kapsamını tamamla: kullanılan diğer araçların kayıtlarını ve son dışa aktarmadan sonraki çalışmanın kaydını ekle. Paylaşılamayan kayıtların nedenini arşiv rehberinde belirt.
2. [ ] Yayımlanacak dosyaları ve erişilebilir geçmişi gizlilik açısından incele. Oturum kayıtlarındaki anahtarları, parolaları ve kişisel bilgileri konuşmayı özetlemeden maskele. Teslim commit’ini temiz klonda, API anahtarı olmadan kur ve test et.
3. [ ] Son teslim commit’inin uzak `master`’da olduğunu, CI sonucunu ve oturum açmadan erişilebildiğini doğrula.

## Tamamlananlar

- [x] [GitHub deposu](https://github.com/ksergenozel/smart-campaign-composer) public ve anonim erişime açık. Depo bağlantısı teslim e-postasına iletildi; [uzak `make check` koşusu](https://github.com/ksergenozel/smart-campaign-composer/actions/runs/48365572669) `a99e1f1` için başarılı.
- [x] Üç ham Pi kaydı ve okunabilir Markdown kopyaları yerelde hazır. 198 mesaj çifti ham kayıtlarla karşılaştırıldı ve arşiv rehberinde bağlantılandı.
- [x] Teslim belgelerinin konumu net: [README](../../README.md), [ana karar kaydı](../DECISIONS.md), [kanıt haritası](../README.md) ve kökteki `ai-sessions/`.

- [x] Kalıcı, anahtarsız tarayıcı provası ekle. [Doğrulama kaydı](PLAN.md#kalıcı-tarayıcı-provası).

- [x] [Teknik denetim açıklarını](PLAN.md#teslim-öncesi-açıkları-kapatma-sırası) kapat ve bonuslar sonrasında ürünü temiz klonda doğrula. [Son sürüm provası](PLAN.md#son-sürümün-temiz-kopya-provası).
- [x] Ana README’yi değerlendirici rehberine dönüştür ve temiz kopyada doğrula. [Doğrulama kaydı](PLAN.md#değerlendirici-rehberi).
- [x] Temiz kurulumda sağlayıcı hatasını ve yeniden denemeyi göster. [Doğrulama kaydı](PLAN.md#son-ürün-kontrolü).
- [x] Temiz kopyada anahtarsız kurulum, test ve klavye demosunu prova et; kayıtlı dosyaları ön taramadan geçir. [Prova kaydı](PLAN.md#temiz-kopya-provası).
