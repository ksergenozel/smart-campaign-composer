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

var mockWinBack = map[string]Draft{
	"tr": {"Seni özledik! Bir sonraki siparişinde ücretsiz kargo seni bekliyor.", "Seni özledik: ücretsiz kargo", "Merhaba! Bir süredir görüşemedik. Bir sonraki siparişinde ücretsiz kargo fırsatını kaçırma."},
	"en": {"We miss you! Free shipping is waiting on your next order.", "We miss you: free shipping", "Hello! It has been a while. Enjoy free shipping on your next order."},
	"fr": {"Vous nous manquez ! La livraison gratuite vous attend pour votre prochaine commande.", "Vous nous manquez : livraison gratuite", "Bonjour ! Cela fait un moment. Profitez de la livraison gratuite sur votre prochaine commande."},
	"it": {"Ci manchi! La spedizione gratuita ti aspetta sul prossimo ordine.", "Ci manchi: spedizione gratuita", "Ciao! È passato un po’ di tempo. Approfitta della spedizione gratuita sul prossimo ordine."},
	"de": {"Wir vermissen dich! Kostenloser Versand wartet auf deine nächste Bestellung.", "Wir vermissen dich: kostenloser Versand", "Hallo! Es ist eine Weile her. Genieße kostenlosen Versand bei deiner nächsten Bestellung."},
}

var mockThankYou = map[string]Draft{
	"tr": {"Alışverişin için teşekkür ederiz! Yeni ürünlerimize de göz at.", "Teşekkür ederiz", "Merhaba! Son alışverişin için teşekkür ederiz. Yeni ürünlerimizi keşfetmeyi unutma."},
	"en": {"Thank you for shopping with us! Take a look at our new products.", "Thank you", "Hello! Thank you for your recent order. Don't miss our new products."},
	"fr": {"Merci pour votre achat ! Découvrez aussi nos nouveaux produits.", "Merci", "Bonjour ! Merci pour votre récente commande. Ne manquez pas nos nouveaux produits."},
	"it": {"Grazie per il tuo acquisto! Dai un’occhiata ai nostri nuovi prodotti.", "Grazie", "Ciao! Grazie per il tuo ultimo ordine. Non perdere i nostri nuovi prodotti."},
	"de": {"Danke für deinen Einkauf! Schau dir auch unsere neuen Produkte an.", "Vielen Dank", "Hallo! Danke für deine letzte Bestellung. Verpasse nicht unsere neuen Produkte."},
}

var mockEarlyAccess = map[string]Draft{
	"tr": {"Sadık müşterimiz olduğun için teşekkürler! Yeni koleksiyona erken erişimin açıldı.", "Yeni koleksiyona erken erişim", "Merhaba! Bizi tercih ettiğin için teşekkür ederiz. Yeni koleksiyonu herkesten önce keşfetmen için erken erişimin açıldı."},
	"en": {"Thank you for being a loyal customer! Your early access to the new collection is open.", "Early access to the new collection", "Hello! Thank you for choosing us. Your early access is open so you can explore the new collection before anyone else."},
	"fr": {"Merci de votre fidélité ! Votre accès anticipé à la nouvelle collection est ouvert.", "Accès anticipé à la nouvelle collection", "Bonjour ! Merci de nous faire confiance. Votre accès anticipé est ouvert pour découvrir la nouvelle collection avant tout le monde."},
	"it": {"Grazie per la tua fedeltà! Il tuo accesso anticipato alla nuova collezione è attivo.", "Accesso anticipato alla nuova collezione", "Ciao! Grazie per averci scelto. Il tuo accesso anticipato è attivo: scopri la nuova collezione prima di tutti."},
	"de": {"Danke für deine Treue! Dein früher Zugang zur neuen Kollektion ist freigeschaltet.", "Früher Zugang zur neuen Kollektion", "Hallo! Danke, dass du uns wählst. Dein früher Zugang ist freigeschaltet, damit du die neue Kollektion vor allen anderen entdeckst."},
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
	case strings.Contains(lower, "erken erişim"):
		drafts = mockEarlyAccess
	case strings.Contains(lower, "koleksiyon"):
		drafts = mockCollections
	case strings.Contains(lower, "ücretsiz kargo"):
		drafts = mockWinBack
	case strings.Contains(lower, "teşekkür"):
		drafts = mockThankYou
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
