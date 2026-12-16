// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry.
package main

import (
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"os"
	"time"

	"github.com/TonkaGo/skeleton/controllers/test"

	"github.com/tonkago/tonkago"
)

// The TonkaGoShop, TonkaGoNewsletter and TonkaGoAI bundles are NOT
// compiled in: they live in their own repositories (TonkaGo/
// TonkaGoShop, TonkaGo/TonkaGoNewsletter, TonkaGo/TonkaGoAI) and are
// added with tonkago.WithBundle by projects that want them. This
// skeleton ships the core without bundles.
//
// The skeleton intentionally ships no production controllers: grow
// your own packages under controllers/<area>/ (site-scoped ones
// under controllers/sites/<site-key>/) and register them here with
// tonkago.WithControllers / tonkago.WithSiteControllers — see
// controllers/README.md. The test controllers under
// controllers/test/ are wired below for local verification only
// (remove them in a real project).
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
	if err := tonkago.Run(os.Args[1:], os.Stdout,
		tonkago.WithScheduler(scheduler),
		tonkago.WithTemplateFuncs(template.FuncMap{
			"cronJobs": func() any { return scheduler.Status() },
		}),
		tonkago.WithControllers(test.Registrations()),
	); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
