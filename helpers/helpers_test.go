package helpers

import (
	"strings"
	"testing"
	"time"
)

func TestSlugify(t *testing.T) {
	if got, want := Slugify("Héllo Wörld! 2026"), "héllo-wörld-2026"; got != want {
		t.Fatalf("Slugify = %q, want %q", got, want)
	}
	if got := Slugify("--"); got != "" {
		t.Fatalf("Slugify dashes = %q, want empty", got)
	}
}

func TestTruncateAndMailto(t *testing.T) {
	if got := Truncate("abcdef", 3); got != "abc…" {
		t.Fatalf("Truncate = %q, want abc…", got)
	}
	if got := Truncate("abc", 3); got != "abc" {
		t.Fatalf("Truncate short = %q, want abc", got)
	}
	if got := Truncate("abc", 0); got != "" {
		t.Fatalf("Truncate zero = %q, want empty", got)
	}
	mail := Mailto("info@example.ch")
	if !strings.Contains(string(mail), `href="mailto:info@example.ch"`) {
		t.Fatalf("Mailto = %q, want mailto link", mail)
	}
	funcs := Funcs()
	for _, name := range []string{"slugify", "truncate", "year", "mailto"} {
		if funcs[name] == nil {
			t.Fatalf("Funcs missing %q", name)
		}
	}
	if year, ok := funcs["year"].(func() int); !ok || year() != time.Now().Year() {
		t.Fatalf("year func = %v, want current year", funcs["year"])
	}
}
