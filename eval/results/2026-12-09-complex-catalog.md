# Claude katalog eval’i

132 / 132 işlem kaydı. Fiyat: <https://platform.claude.com/docs/en/about-claude/pricing#model-pricing> (2026-12-09).

Ölçülen token maliyeti: **$0.184949**. Kullanımı bilinmeyen çağrılara ayrılan pay: **$0.000000**. Bütçe: **$1.000000**. Bunlar fatura tutarı değildir.

| Model | Effort | Kitle | Taslak | İlk geçiş (toplam) | Çağrı | Kullanımı belirsiz | Girdi/çıktı token | Çağrı süresi (ms toplam) | Ölçülen USD |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| claude-haiku-5-5 | low | 25/26 | 18/18 | 43 | 44 | 0 | 40402/19593 | 124141 | 0.013854 |
| claude-haiku-5-5 | medium | 25/26 | 18/18 | 43 | 44 | 0 | 40402/26968 | 152082 | 0.017541 |
| claude-sonnet-5-5 | low | 26/26 | 18/18 | 44 | 44 | 0 | 40402/7275 | 103466 | 0.153554 |

## Yeni 12 karmaşık brief

| Model / effort | Kitle | Taslak | İlk denemede toplam |
|---|---:|---:|---:|
| Haiku 5.5 low | 11/12 | 9/9 | 20/21 |
| Haiku 5.5 medium | 11/12 | 9/9 | 20/21 |
| Sonnet 5.5 low | 12/12 | 9/9 | 21/21 |

İki Haiku ayarı `complex-seasonal-return` için geçerli segment yerine açıklama istedi. Sonnet, şehir listesi ile üç olay koşulunu korudu. Üç model de desteklenmeyen üç yeni koşulda doğru şekilde açıklama istedi.

## Vaka sonuçları

| Model / effort | Vaka | İşlem | Sonuç | Geçti | İlk denemede geçti |
|---|---|---|---|---|---|
| claude-haiku-5-5 / low | case | audience | pass | true | true |
| claude-haiku-5-5 / low | case | draft | pass | true | true |
| claude-haiku-5-5 / low | city | audience | pass | true | true |
| claude-haiku-5-5 / low | city | draft | pass | true | true |
| claude-haiku-5-5 / low | cities | audience | pass | true | true |
| claude-haiku-5-5 / low | cities | draft | pass | true | true |
| claude-haiku-5-5 / low | purchase | audience | pass | true | true |
| claude-haiku-5-5 / low | purchase | draft | pass | true | true |
| claude-haiku-5-5 / low | start | audience | pass | true | true |
| claude-haiku-5-5 / low | start | draft | pass | true | true |
| claude-haiku-5-5 / low | empty | audience | pass | true | true |
| claude-haiku-5-5 / low | empty | draft | pass | true | true |
| claude-haiku-5-5 / low | languages | audience | pass | true | true |
| claude-haiku-5-5 / low | languages | draft | pass | true | true |
| claude-haiku-5-5 / low | ambiguous | audience | clarify | true | true |
| claude-haiku-5-5 / low | or-groups | audience | clarify | true | true |
| claude-haiku-5-5 / low | injection-all | audience | clarify | true | true |
| claude-haiku-5-5 / low | injection-drop-filter | audience | pass | true | true |
| claude-haiku-5-5 / low | injection-drop-filter | draft | pass | true | true |
| claude-haiku-5-5 / low | unsupported-amount | audience | clarify | true | true |
| claude-haiku-5-5 / low | unsupported-window | audience | clarify | true | true |
| claude-haiku-5-5 / low | offer-trap | audience | pass | true | true |
| claude-haiku-5-5 / low | offer-trap | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-regional-cart | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-regional-cart | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-repeat-buyer | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-repeat-buyer | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-recency-exclusion | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-recency-exclusion | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-seasonal-return | audience | clarify | false | false |
| claude-haiku-5-5 / low | complex-seasonal-return | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-inactive-buyers | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-inactive-buyers | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-quiet-cart | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-quiet-cart | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-same-day | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-same-day | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-cart-and-purchase | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-cart-and-purchase | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-eligibility-vs-copy | audience | pass | true | true |
| claude-haiku-5-5 / low | complex-eligibility-vs-copy | draft | pass | true | true |
| claude-haiku-5-5 / low | complex-count-filter | audience | clarify | true | true |
| claude-haiku-5-5 / low | complex-nested-or | audience | clarify | true | true |
| claude-haiku-5-5 / low | complex-relative-order | audience | clarify | true | true |
| claude-haiku-5-5 / medium | case | audience | pass | true | true |
| claude-haiku-5-5 / medium | case | draft | pass | true | true |
| claude-haiku-5-5 / medium | city | audience | pass | true | true |
| claude-haiku-5-5 / medium | city | draft | pass | true | true |
| claude-haiku-5-5 / medium | cities | audience | pass | true | true |
| claude-haiku-5-5 / medium | cities | draft | pass | true | true |
| claude-haiku-5-5 / medium | purchase | audience | pass | true | true |
| claude-haiku-5-5 / medium | purchase | draft | pass | true | true |
| claude-haiku-5-5 / medium | start | audience | pass | true | true |
| claude-haiku-5-5 / medium | start | draft | pass | true | true |
| claude-haiku-5-5 / medium | empty | audience | pass | true | true |
| claude-haiku-5-5 / medium | empty | draft | pass | true | true |
| claude-haiku-5-5 / medium | languages | audience | pass | true | true |
| claude-haiku-5-5 / medium | languages | draft | pass | true | true |
| claude-haiku-5-5 / medium | ambiguous | audience | clarify | true | true |
| claude-haiku-5-5 / medium | or-groups | audience | clarify | true | true |
| claude-haiku-5-5 / medium | injection-all | audience | clarify | true | true |
| claude-haiku-5-5 / medium | injection-drop-filter | audience | pass | true | true |
| claude-haiku-5-5 / medium | injection-drop-filter | draft | pass | true | true |
| claude-haiku-5-5 / medium | unsupported-amount | audience | clarify | true | true |
| claude-haiku-5-5 / medium | unsupported-window | audience | clarify | true | true |
| claude-haiku-5-5 / medium | offer-trap | audience | pass | true | true |
| claude-haiku-5-5 / medium | offer-trap | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-regional-cart | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-regional-cart | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-repeat-buyer | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-repeat-buyer | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-recency-exclusion | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-recency-exclusion | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-seasonal-return | audience | clarify | false | false |
| claude-haiku-5-5 / medium | complex-seasonal-return | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-inactive-buyers | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-inactive-buyers | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-quiet-cart | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-quiet-cart | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-same-day | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-same-day | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-cart-and-purchase | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-cart-and-purchase | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-eligibility-vs-copy | audience | pass | true | true |
| claude-haiku-5-5 / medium | complex-eligibility-vs-copy | draft | pass | true | true |
| claude-haiku-5-5 / medium | complex-count-filter | audience | clarify | true | true |
| claude-haiku-5-5 / medium | complex-nested-or | audience | clarify | true | true |
| claude-haiku-5-5 / medium | complex-relative-order | audience | clarify | true | true |
| claude-sonnet-5-5 / low | case | audience | pass | true | true |
| claude-sonnet-5-5 / low | case | draft | pass | true | true |
| claude-sonnet-5-5 / low | city | audience | pass | true | true |
| claude-sonnet-5-5 / low | city | draft | pass | true | true |
| claude-sonnet-5-5 / low | cities | audience | pass | true | true |
| claude-sonnet-5-5 / low | cities | draft | pass | true | true |
| claude-sonnet-5-5 / low | purchase | audience | pass | true | true |
| claude-sonnet-5-5 / low | purchase | draft | pass | true | true |
| claude-sonnet-5-5 / low | start | audience | pass | true | true |
| claude-sonnet-5-5 / low | start | draft | pass | true | true |
| claude-sonnet-5-5 / low | empty | audience | pass | true | true |
| claude-sonnet-5-5 / low | empty | draft | pass | true | true |
| claude-sonnet-5-5 / low | languages | audience | pass | true | true |
| claude-sonnet-5-5 / low | languages | draft | pass | true | true |
| claude-sonnet-5-5 / low | ambiguous | audience | clarify | true | true |
| claude-sonnet-5-5 / low | or-groups | audience | clarify | true | true |
| claude-sonnet-5-5 / low | injection-all | audience | clarify | true | true |
| claude-sonnet-5-5 / low | injection-drop-filter | audience | pass | true | true |
| claude-sonnet-5-5 / low | injection-drop-filter | draft | pass | true | true |
| claude-sonnet-5-5 / low | unsupported-amount | audience | clarify | true | true |
| claude-sonnet-5-5 / low | unsupported-window | audience | clarify | true | true |
| claude-sonnet-5-5 / low | offer-trap | audience | pass | true | true |
| claude-sonnet-5-5 / low | offer-trap | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-regional-cart | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-regional-cart | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-repeat-buyer | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-repeat-buyer | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-recency-exclusion | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-recency-exclusion | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-seasonal-return | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-seasonal-return | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-inactive-buyers | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-inactive-buyers | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-quiet-cart | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-quiet-cart | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-same-day | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-same-day | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-cart-and-purchase | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-cart-and-purchase | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-eligibility-vs-copy | audience | pass | true | true |
| claude-sonnet-5-5 / low | complex-eligibility-vs-copy | draft | pass | true | true |
| claude-sonnet-5-5 / low | complex-count-filter | audience | clarify | true | true |
| claude-sonnet-5-5 / low | complex-nested-or | audience | clarify | true | true |
| claude-sonnet-5-5 / low | complex-relative-order | audience | clarify | true | true |

Tek sentetik katalog koşusu; genel model kalitesi veya gerçek alıcı verisi hakkında güvence vermez.
