package draft

import (
	"context"
	"fmt"
	"strings"
	"time"
)

var mockReminders = map[string]Draft{
	"tr": {"Sepetindeki ürünler seni bekliyor! Alışverişini tamamla, %30 indirimden yararlan.", "Sepetindeki ürünlerde %30 indirim", "Merhaba! Sepetindeki ürünleri unutma. Alışverişini tamamla ve %30 indirimden yararlan."},
	"en": {"Your cart is waiting! Complete your order and save 30%.", "Save 30% on your cart", "Hello! Your items are waiting. Complete your order and save 30%."},
	"fr": {"Votre panier vous attend ! Finalisez votre achat et profitez de 30 % de réduction.", "30 % de réduction sur votre panier", "Bonjour ! Retrouvez les articles de votre panier et profitez de 30 % de réduction."},
	"it": {"Il tuo carrello ti aspetta! Completa l’acquisto e risparmia il 30%.", "Sconto del 30% sul tuo carrello", "Ciao! Completa l’acquisto degli articoli nel carrello e risparmia il 30%."},
	"de": {"Dein Warenkorb wartet! Schließe den Kauf ab und spare 30 %.", "30 % Rabatt auf deinen Warenkorb", "Hallo! Schließe deinen Einkauf ab und spare 30 % auf die Artikel im Warenkorb."},
}

var mockCollections = map[string]Draft{
	"tr": {"Yeni koleksiyon yayında. Favorilerini keşfet!", "Yeni koleksiyonla tanış", "Merhaba! Yeni koleksiyondan sana uygun parçaları keşfet."},
	"en": {"Explore the new collection and find your favorites!", "Meet the new collection", "Hello! Explore the new collection and find something for you."},
	"fr": {"Votre nouvelle collection vous attend. Découvrez vos favoris !", "Découvrez la nouvelle collection", "Bonjour ! Découvrez les nouveautés de notre collection."},
	"it": {"Scopri la nuova collezione e trova i tuoi preferiti!", "Ecco la nuova collezione", "Ciao! Scopri le novità della nostra collezione."},
	"de": {"Entdecke die neue Kollektion und finde deine Favoriten!", "Die neue Kollektion ist da", "Hallo! Entdecke die Neuheiten unserer Kollektion."},
}

var mockGeneral = map[string]Draft{
	"tr": {"Yeni duyurumuzu keşfet!", "Yeni duyurumuz", "Merhaba! Yeni duyurumuzun ayrıntılarını keşfet."},
	"en": {"Discover our latest announcement!", "Our latest announcement", "Hello! Explore the details of our latest announcement."},
	"fr": {"Découvrez notre nouvelle annonce !", "Notre nouvelle annonce", "Bonjour ! Découvrez les détails de notre nouvelle annonce."},
	"it": {"Scopri il nostro nuovo annuncio!", "Il nostro nuovo annuncio", "Ciao! Scopri i dettagli del nostro nuovo annuncio."},
	"de": {"Entdecke unsere neue Ankündigung!", "Unsere neue Ankündigung", "Hallo! Hier findest du die Details zu unserer neuen Ankündigung."},
}

var mockCallsToAction = map[string]string{
	"tr": "Şimdi göz at.", "en": "Take a look now.", "fr": "Découvrez dès maintenant.",
	"it": "Dai un’occhiata ora.", "de": "Schau jetzt vorbei.",
}

func MockGenerate(ctx context.Context, brief, language, variant string, stream Stream) error {
	drafts := mockGeneral
	lower := strings.ToLower(brief)
	switch {
	case strings.Contains(lower, "yeni koleksiyon"):
		drafts = mockCollections
	case strings.Contains(lower, "sepet") && strings.Contains(lower, "%30"):
		drafts = mockReminders
	}
	content, ok := drafts[language]
	if !ok {
		return fmt.Errorf("unsupported mock draft language %q", language)
	}
	if variant == "B" {
		action := mockCallsToAction[language]
		content.SMS = action + " " + content.SMS
		content.EmailSubject = action + " " + content.EmailSubject
		content.EmailBody = action + " " + content.EmailBody
	}
	content = content.ForChannels(stream.Channels)
	var parts [][2]string
	for _, field := range [][2]string{{"sms", content.SMS}, {"email_subject", content.EmailSubject}, {"email_body", content.EmailBody}} {
		if field[1] == "" {
			continue
		}
		first, rest, found := strings.Cut(field[1], " ")
		if found {
			parts = append(parts, [2]string{field[0], first + " "}, [2]string{field[0], rest})
		} else {
			parts = append(parts, field)
		}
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
		if err := stream.Emit(part[0], part[1]); err != nil {
			return err
		}
	}
	return nil
}
