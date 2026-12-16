// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/TonkaGo/skeleton/helpers"

	"github.com/tonkago/tonkago"

	"github.com/TonkaGo/skeleton/controllers/contact"
	"github.com/TonkaGo/skeleton/controllers/demo"
	"github.com/TonkaGo/skeleton/controllers/newsletter"
	"github.com/TonkaGo/skeleton/controllers/survey"
)

// The TonkaGoShop, TonkaGoNewsletter and TonkaGoAI bundles are NOT
// compiled in: they live in their own repositories (TonkaGo/
// TonkaGoShop, TonkaGo/TonkaGoNewsletter, TonkaGo/TonkaGoAI) and are
// added with tonkago.WithBundle by projects that want them. This
// skeleton ships the core without bundles.
//
// Page/form controllers live one folder per template area under
// controllers/ (see controllers/README.md). Multisite projects keep
// site-scoped controllers under controllers/sites/<site-key>/ and
// wire them with tonkago.WithSiteControllers("<site-key>", regs).
func main() {
	// Project cron scheduler: the heartbeat runs hourly on the core
	// scheduler; its status is visible in templates via cronJobs and
	// in the studio API (GET /admin/api/v1/jobs/schedules).
	scheduler := tonkago.NewScheduler()
	if err := scheduler.Register(tonkago.SchedulerJob{
		Name:  "project:heartbeat",
		Every: time.Hour,
		Run: func(ctx context.Context) error {
			slog.Info("project heartbeat")
			return nil
		},
	}); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	templateFuncs := helpers.Funcs()
	templateFuncs["cronJobs"] = func() any { return scheduler.Status() }
	if err := tonkago.Run(os.Args[1:], os.Stdout,
		tonkago.WithScheduler(scheduler),
		tonkago.WithTemplateFuncs(templateFuncs),
		tonkago.WithControllers(demo.Registrations()),
		tonkago.WithControllers(contact.Registrations()),
		tonkago.WithControllers(newsletter.Registrations()),
		tonkago.WithControllers(survey.Registrations()),
	); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
