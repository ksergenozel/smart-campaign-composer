package audience

import (
	"encoding/json"
	"net/http"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

// Example is a ready-made brief for the keyless demo. Picking one opens the
// same rule every time, so a reviewer can walk the whole flow without typing.
type Example struct {
	ID      string          `json:"id"`
	Title   string          `json:"title"`
	Summary string          `json:"summary"`
	Brief   string          `json:"brief"`
	Segment json.RawMessage `json:"-"`
}

// Examples is ordered for the brief screen; the first entry is the case brief.
// Each one is a coherent campaign whose rules match people in the demo seed.
var Examples = []Example{
	{
		ID:      "cart-reminder",
		Title:   "Sepet hatırlatması",
		Summary: "İstanbul · sepete ekleyip almayanlar",
		Brief:   "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
		Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":30}},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":30}}]}`),
	},
	{
		ID:      "win-back",
		Title:   "Kayıp müşteriyi geri kazan",
		Summary: "3 şehir · eski alıcı, 30 gündür sessiz, sepette bekleyen ürün",
		Brief:   "Samsun, Kocaeli veya Eskişehir'de son 90 günde alışveriş yapmış ama son 30 günde alışveriş yapmamış, son 45 günde sepete ürün eklemiş ve son 7 günde sepete dönmemiş müşterileri ücretsiz kargo fırsatıyla geri kazan.",
		Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"in","values":["Samsun","Kocaeli","Eskişehir"]},{"event":"purchase","op":"exists","window":{"type":"last_days","days":90}},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":30}},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":45}},{"event":"cart_add","op":"not_exists","window":{"type":"last_days","days":7}}]}`),
	},
	{
		ID:      "vip-early-access",
		Title:   "Sadık müşteriye erken erişim",
		Summary: "3 şehir · son 30 günde hem alışveriş hem sepet",
		Brief:   "Samsun, Kocaeli veya Eskişehir'de son 30 günde hem alışveriş yapmış hem sepetine ürün eklemiş müşterilere sadakatleri için teşekkür et ve yeni koleksiyona erken erişim davetini ilet.",
		Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"in","values":["Samsun","Kocaeli","Eskişehir"]},{"event":"purchase","op":"exists","window":{"type":"last_days","days":30}},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":30}}]}`),
	},
	{
		ID:      "multilingual",
		Title:   "Çok dilli sepet hatırlatması",
		Summary: "Kocaeli · beş dil grubu · sepetini unutanlar",
		Brief:   "Kocaeli'de son 45 günde sepetine ürün ekleyen, son 21 günde alışveriş yapmayan ve son 2 günde sepete dönmeyen müşterilere yeni koleksiyonu kendi dillerinde tanıt.",
		Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["Kocaeli"]},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":45}},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":21}},{"event":"cart_add","op":"not_exists","window":{"type":"last_days","days":2}}]}`),
	},
	{
		ID:      "new-collection",
		Title:   "Yeni koleksiyon lansmanı",
		Summary: "Samsun · geniş kitle · yakın zamanda alışveriş ve sepet yok",
		Brief:   "Samsun'da son 7 günde alışveriş yapmamış ve son 3 günde sepete ürün eklememiş müşterilere yeni koleksiyonu duyur.",
		Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["Samsun"]},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":7}},{"event":"cart_add","op":"not_exists","window":{"type":"last_days","days":3}}]}`),
	},
}

// largeDemo keeps the one-rule Samsun brief behind the 550-message delivery
// measurement reproducible; it is not listed on the brief screen.
var largeDemo = Example{
	ID:      "large-demo",
	Brief:   "Samsun’daki müşterilere yeni koleksiyonu duyur.",
	Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["Samsun"]}]}`),
}

func exampleSegment(brief string) (json.RawMessage, bool) {
	text := normalizeBrief(brief)
	for _, example := range append(Examples, largeDemo) {
		if normalizeBrief(example.Brief) == text {
			return example.Segment, true
		}
	}
	return nil, false
}

// RegisterExamples serves the catalog for the brief screen.
func RegisterExamples(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/audience/examples", func(w http.ResponseWriter, r *http.Request) {
		campaignhttp.WriteJSON(w, http.StatusOK, map[string][]Example{"examples": Examples})
	})
}
