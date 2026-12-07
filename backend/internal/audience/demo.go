package audience

import (
	"context"
	"net/http"
	"time"
)

func NewDemoHandler() http.Handler {
	// shortcut: demo data uses a fixed clock until the persistent seed is added.
	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	users := []User{
		{City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -2)},
		{City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -30)},
		{City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -4), PurchasedAt: now.AddDate(0, 0, -1)},
		{City: "Ankara", AddedToCartAt: now.AddDate(0, 0, -3)},
		{City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -31)},
	}
	generate := func(context.Context, string) ([]byte, error) {
		return []byte(`{"city":"İstanbul","lookback_days":30}`), nil
	}
	return NewHandler(generate, users, func() time.Time { return now })
}
