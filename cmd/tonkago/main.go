// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry.
package main

import (
	"fmt"
	"os"

	"github.com/tonkago/tonkago"
)

func main() {
	if err := tonkago.Run(os.Args[1:], os.Stdout,
		tonkago.WithPageController("site/pages/controller-demo.html", controllerDemo),
		tonkago.WithPageFormController("site/pages/contact-demo.html", contactPage, contactForm),
		tonkago.WithPageFormController("site/pages/newsletter-demo.html", newsletterPage, newsletterForm),
		tonkago.WithPageFormController("site/pages/survey-demo.html", surveyPage, surveyActions.Dispatch),
	); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
