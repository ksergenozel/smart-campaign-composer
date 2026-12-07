package draft

import (
	"context"
	"time"
)

func MockGenerate(ctx context.Context, _ string, emit func(field, text string) error) error {
	parts := [][2]string{
		{"sms", "Sepetindeki ürünler seni bekliyor! "},
		{"sms", "Alışverişini tamamla, %30 indirimden yararlan."},
		{"email_subject", "Sepetindeki ürünlerde "},
		{"email_subject", "%30 indirim"},
		{"email_body", "Merhaba! Sepetindeki ürünleri unutma. "},
		{"email_body", "Alışverişini tamamla ve %30 indirimden yararlan."},
	}
	for i, part := range parts {
		if i > 0 {
			timer := time.NewTimer(250 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		if err := emit(part[0], part[1]); err != nil {
			return err
		}
	}
	return nil
}
