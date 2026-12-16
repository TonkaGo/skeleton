package sitekit

import (
	"context"
	"strings"
	"testing"

	"github.com/tonkago/tonkago/site"
)

type demo struct{ Frontend }

func (demo) Home(ctx context.Context, r site.DocumentRequest) (Out, error) { return Out{}, nil }
func (demo) Video(ctx context.Context, r site.DocumentRequest) (Out, error) {
	return Out{"variant": r.Query.Get("v")}, nil
}
func (demo) VideoForm(ctx context.Context, r site.DocumentFormRequest) (site.FormResult, error) {
	return site.FormResult{Flash: "ok"}, nil
}
func (demo) NoForm(ctx context.Context, r site.DocumentRequest) (Out, error) { return Out{}, nil }

type named struct{ Frontend }

func (named) Gallery(ctx context.Context, r site.DocumentRequest) (Out, error) { return Out{}, nil }

func (named) ViewFor(action string) string {
	if action == "gallery" {
		return "site/documents/linktree.html"
	}
	return ""
}

func TestAutoBuildsRegistrationsFromActions(t *testing.T) {
	registrations, err := Auto(demo{})
	if err != nil {
		t.Fatalf("Auto: %v", err)
	}
	byKey := map[string]site.Registration{}
	for _, registration := range registrations {
		byKey[registration.Key] = registration
	}
	if len(registrations) != 3 {
		t.Fatalf("expected 3 registrations, got %d", len(registrations))
	}
	home, ok := byKey["demo.home"]
	if !ok {
		t.Fatalf("demo.home missing: %v", byKey)
	}
	if home.Template != "site/documents/home.html" {
		t.Fatalf("home template = %q", home.Template)
	}
	if home.Form != nil {
		t.Fatal("home must have no form")
	}
	video, ok := byKey["demo.video"]
	if !ok {
		t.Fatalf("demo.video missing")
	}
	if video.Form == nil {
		t.Fatal("VideoForm must ride along on demo.video")
	}
}

func TestAutoActionsRun(t *testing.T) {
	registrations, _ := Auto(demo{})
	for _, registration := range registrations {
		if registration.Key != "demo.video" {
			continue
		}
		out, err := registration.Controller(context.Background(), site.DocumentRequest{})
		if err != nil {
			t.Fatalf("video action: %v", err)
		}
		if out["variant"] != "" {
			t.Fatalf("variant = %v", out["variant"])
		}
	}
}

func TestViewNamerOverridesConvention(t *testing.T) {
	registrations, err := Auto(named{})
	if err != nil {
		t.Fatalf("Auto: %v", err)
	}
	if len(registrations) != 1 {
		t.Fatalf("expected 1 registration, got %d", len(registrations))
	}
	if registrations[0].Template != "site/documents/linktree.html" {
		t.Fatalf("template = %q", registrations[0].Template)
	}
}

func TestRegistryAcceptsGeneratedRegistrations(t *testing.T) {
	registrations, err := Auto(demo{})
	if err != nil {
		t.Fatalf("Auto: %v", err)
	}
	registry, err := site.NewRegistry(registrations)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	if !registry.HasControllerKey("", "demo.video") {
		t.Fatal("registry must know demo.video")
	}
	if registry.HasControllerKey("", "demo.nope") {
		t.Fatal("registry must not know demo.nope")
	}
}

func TestNonControllerRejected(t *testing.T) {
	if _, err := Auto(42); err == nil {
		t.Fatal("Auto must reject a non-struct")
	}
	type empty struct{ Frontend }
	if _, err := Auto(empty{}); err == nil || !strings.Contains(err.Error(), "no page actions") {
		t.Fatalf("Auto must reject a controller without actions, got %v", err)
	}
}
