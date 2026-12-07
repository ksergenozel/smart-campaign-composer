package audience

import (
	"context"
	"net/http"
	"time"
)

func DemoData() ([]User, func() time.Time) {
	// shortcut: demo data uses a fixed clock until the persistent seed is added.
	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	return []User{
		{ID: "demo-1", City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -2), SMSConsent: true},
		{ID: "demo-2", City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -30), EmailConsent: true},
		{ID: "demo-3", City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -4), PurchasedAt: now.AddDate(0, 0, -1), SMSConsent: true},
		{ID: "demo-4", City: "Ankara", AddedToCartAt: now.AddDate(0, 0, -3), SMSConsent: true, EmailConsent: true},
		{ID: "demo-5", City: "İstanbul", AddedToCartAt: now.AddDate(0, 0, -31)},
	}, func() time.Time { return now }
}

func NewDemoHandler(users []User, now func() time.Time) http.Handler {
	generate := func(context.Context, string) ([]byte, error) {
		return []byte(`{"city":"İstanbul","lookback_days":30}`), nil
	}
	return NewHandler(generate, users, now)
}
