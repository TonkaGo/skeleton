// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry.
package main

import (
	"fmt"
	"os"

	tonkagoai "github.com/TonkaGo/TonkaGoAI"
	newsletter "github.com/TonkaGo/TonkaGoNewsletter"
	tonkagoshop "github.com/TonkaGo/TonkaGoShop"
	shop "github.com/TonkaGo/TonkaGoShop/shop"
	"github.com/TonkaGo/skeleton/demobundle"
	"github.com/tonkago/tonkago"
)

func main() {
	if err := tonkago.Run(os.Args[1:], os.Stdout,
		tonkago.WithBundle(tonkagoshop.Bundle()),
		tonkago.WithBundle(newsletter.Bundle()),
		tonkago.WithBundle(tonkagoai.Bundle()),
		tonkago.WithBundle(demobundle.Bundle()),
		tonkago.WithPageController("site/pages/controller-demo.html", controllerDemo),
		tonkago.WithPageFormController("site/pages/contact-demo.html", contactPage, contactForm),
		tonkago.WithPageFormController("site/pages/demo-form.html", contactPage, contactForm),
		tonkago.WithPageFormController("site/pages/newsletter-demo.html", newsletterPage, newsletterForm),
		tonkago.WithPageFormController("site/pages/survey-demo.html", surveyPage, surveyActions.Dispatch),
		tonkago.WithPageController("site/pages/shop-catalog.html", shop.Registrations()[0].Controller),
		tonkago.WithPageController("site/pages/shop-product.html", shop.Registrations()[1].Controller),
		tonkago.WithPageFormController("site/pages/shop-checkout.html", shop.Registrations()[2].Controller, shop.Registrations()[2].Form),
		tonkago.WithPageFormController("site/pages/shop-cart.html", shop.Registrations()[3].Controller, shop.Registrations()[3].Form),
		tonkago.WithPageFormController("site/pages/shop-confirm.html", shop.Registrations()[4].Controller, shop.Registrations()[4].Form),
		tonkago.WithPageFormController("site/pages/shop-rental.html", shop.Registrations()[5].Controller, shop.Registrations()[5].Form),
	); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
