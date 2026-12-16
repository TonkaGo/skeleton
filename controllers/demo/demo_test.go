package demo

import (
	"context"
	"errors"
	"testing"

	"github.com/TonkaGo/skeleton/controllers/controllerstest"
	"github.com/tonkago/tonkago/site"
)

func TestControllerDemo(t *testing.T) {
	objects := &controllerstest.Objects{}
	data, err := controllerDemo(context.Background(), site.DocumentRequest{Objects: objects, Preview: true})
	if err != nil {
		t.Fatal(err)
	}
	articles, ok := data["Articles"].(site.ObjectPage)
	if !ok || len(articles.Items) != 1 || articles.Items[0].Key != "example" {
		t.Fatalf("articles = %#v", data["Articles"])
	}
	if objects.Filter.ClassKey != "demo_article" || objects.Filter.PerPage != 10 {
		t.Fatalf("filter = %#v", objects.Filter)
	}
	expected := errors.New("database failure")
	objects.Err = expected
	if _, err := controllerDemo(context.Background(), site.DocumentRequest{Objects: objects}); !errors.Is(err, expected) {
		t.Fatalf("controller error = %v", err)
	}
}
