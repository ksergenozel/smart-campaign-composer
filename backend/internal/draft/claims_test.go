package draft

import "testing"

func TestGroundedClaimsRejectUnsupportedNumbers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		brief string
		draft Draft
		valid bool
	}{
		{
			name:  "brief percentage is preserved",
			brief: "Sepetteki ürünlerde %30 indirim hatırlatması",
			draft: Draft{SMS: "Sepetinde %30 indirim seni bekliyor.", EmailSubject: "%30 indirim", EmailBody: "Sepetini tamamla, %30 indirim sende."},
			valid: true,
		},
		{
			name:  "invented percentage is rejected",
			brief: "Sepetteki ürünlerde %30 indirim hatırlatması",
			draft: Draft{SMS: "Sepetinde %35 indirim seni bekliyor.", EmailSubject: "%30 indirim", EmailBody: "Sepetini tamamla."},
			valid: false,
		},
		{
			name:  "invented amount is rejected",
			brief: "Yeni koleksiyonu tanıt",
			draft: Draft{SMS: "500 TL indirim fırsatı!", EmailSubject: "Yeni koleksiyon", EmailBody: "Koleksiyonu keşfet."},
			valid: false,
		},
		{
			name:  "localized notation preserves the value",
			brief: "Yüzde 30 ve 500 TL teklifini duyur",
			draft: Draft{SMS: "Save 30\u202f%", EmailSubject: "%30", EmailBody: "₺500 indirim."},
			valid: true,
		},
		{
			name:  "percentage words in email subject are checked",
			brief: "%30 indirim",
			draft: Draft{EmailSubject: "Save 35 percent"},
		},
		{
			name:  "grouped amount cannot match its trailing digits",
			brief: "500 EUR indirim",
			draft: Draft{EmailBody: "Save 1.500 EUR"},
		},
		{
			name:  "adjacent percentage does not mask money",
			brief: "%30 ve %35 indirim",
			draft: Draft{SMS: "30% 35 TL indirim"},
		},
		{
			name:  "currency code is not the start of an ordinary word",
			brief: "Koleksiyonu tanıt",
			draft: Draft{EmailBody: "Du 5 eurodéputés au 10 juillet"},
			valid: true,
		},
		{
			name:  "unrelated numbers in the brief are not offers",
			brief: "2 yeni ürünü tanıt",
			draft: Draft{SMS: "2 yeni ürün seni bekliyor.", EmailSubject: "Yeni ürünler", EmailBody: "2 yeni ürünü keşfet."},
			valid: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.draft.GroundedIn(tc.brief); got != tc.valid {
				t.Fatalf("GroundedIn = %v, want %v", got, tc.valid)
			}
		})
	}
}
