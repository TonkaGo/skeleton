// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry.
package main

import (
	"fmt"
	"os"

	"github.com/tonkago/tonkago"
)

// The TonkaGoShop, TonkaGoNewsletter and TonkaGoAI bundles are NOT
// compiled in: they live in their own repositories (TonkaGo/
// TonkaGoShop, TonkaGo/TonkaGoNewsletter, TonkaGo/TonkaGoAI) and are
// added with tonkago.WithBundle by projects that want them. This
// skeleton ships the core without bundles.
func main() {
	if err := tonkago.Run(os.Args[1:], os.Stdout,
		tonkago.WithPageController("site/pages/controller-demo.html", controllerDemo),
		tonkago.WithPageFormController("site/pages/contact-demo.html", contactPage, contactForm),
		tonkago.WithPageFormController("site/pages/demo-form.html", contactPage, contactForm),
		tonkago.WithPageFormController("site/pages/newsletter-demo.html", newsletterPage, newsletterForm),
		tonkago.WithPageFormController("site/pages/survey-demo.html", surveyPage, surveyActions.Dispatch),
	); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
