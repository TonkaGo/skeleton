// Command tonkago bootstraps the TonkaGo core for this project: the
// core ships serve/migrate/user/cache commands; this file is the only
// project-owned binary entry. Page controllers register themselves —
// the structs' action methods are the API (sitekit.Auto, ReferenceCMS
// style: one action renders one view, forms pair as <Action>Form).
package main

import (
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"os"
	"time"

	"github.com/TonkaGo/skeleton/controllers"
	"github.com/TonkaGo/skeleton/controllers/sitekit"
	"github.com/TonkaGo/skeleton/helpers"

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
// under controllers/sites/<site-key>/) and add them to the
// sitekit.Auto(...) call below — controllers/default.go is the
// example to grow from.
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

	pageControllers, err := sitekit.Auto(controllers.Default{}, controllers.Contact{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	if err := tonkago.Run(os.Args[1:], os.Stdout,
		tonkago.WithScheduler(scheduler),
		// Template helpers live in the helpers package (one file per
		// helper area); service-backed ones (cronJobs) merge here.
		// Core helpers: dict, slice, upper, lower, trim, default,
		// join, add, sub, inky; view methods live on .Doc.
		tonkago.WithTemplateFuncs(mergeTemplateFuncs(helpers.Funcs(), template.FuncMap{
			"cronJobs": func() any { return scheduler.Status() },
		})),
		tonkago.WithControllers(pageControllers),
	); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// mergeTemplateFuncs overlays helper maps (later maps win).
func mergeTemplateFuncs(maps ...template.FuncMap) template.FuncMap {
	merged := template.FuncMap{}
	for _, m := range maps {
		for name, fn := range m {
			merged[name] = fn
		}
	}
	return merged
}
