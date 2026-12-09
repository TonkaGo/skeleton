// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry.
package main

import (
	"context"
	"fmt"
	"html/template"
	"os"

	newsletter "github.com/TonkaGo/TonkaGoNewsletter"
	tonkagoshop "github.com/TonkaGo/TonkaGoShop"
	shop "github.com/TonkaGo/TonkaGoShop/shop"
	"github.com/TonkaGo/skeleton/demobundle"
	"github.com/tonkago/tonkago"
	"github.com/tonkago/tonkago/site"
)

func main() {
	if err := tonkago.Run(os.Args[1:], os.Stdout,
		tonkago.WithBundle(tonkagoshop.Bundle()),
		tonkago.WithBundle(newsletter.Bundle()),
		tonkago.WithBundle(demobundle.Bundle()),
		tonkago.WithPageController("site/pages/controller-demo.html", controllerDemo),
		tonkago.WithRenderlet("showcase-note", func(_ context.Context, request site.RenderletRequest) (template.HTML, error) {
			label, _ := request.Options["label"].(string)
			return template.HTML("<p class=\"editable-demo-renderlet\">" + template.HTMLEscapeString(label) + "</p>"), nil
		}),
		tonkago.WithPageFormController("site/pages/contact-demo.html", contactPage, contactForm),
		tonkago.WithPageFormController("site/pages/demo-form.html", contactPage, contactForm),
		tonkago.WithPageFormController("site/pages/newsletter-demo.html", newsletterPage, newsletterForm),
		tonkago.WithPageFormController("site/pages/survey-demo.html", surveyPage, surveyActions.Dispatch),
		tonkago.WithPageController("site/pages/shop-catalog.html", shop.Registrations()[0].Controller),
		tonkago.WithPageController("site/pages/shop-product.html", shop.Registrations()[1].Controller),
		tonkago.WithPageFormController("site/pages/shop-checkout.html", shop.Registrations()[2].Controller, shop.Registrations()[2].Form),
	); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
