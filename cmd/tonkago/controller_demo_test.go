package main

import (
	"context"
	"errors"
	"testing"

	"github.com/tonkago/tonkago/site"
)

type demoObjects struct {
	filter site.ObjectFilter
	err    error
}

func (objects *demoObjects) List(_ context.Context, filter site.ObjectFilter) (site.ObjectPage, error) {
	objects.filter = filter
	return site.ObjectPage{Items: []site.Object{{Key: "example"}}}, objects.err
}

func (*demoObjects) ByID(context.Context, int64) (*site.Object, error)    { return nil, nil }
func (*demoObjects) ByPath(context.Context, string) (*site.Object, error) { return nil, nil }

func TestControllerDemo(t *testing.T) {
	objects := &demoObjects{}
	data, err := controllerDemo(context.Background(), site.PageRequest{Objects: objects, Preview: true})
	if err != nil {
		t.Fatal(err)
	}
	articles, ok := data["Articles"].(site.ObjectPage)
	if !ok || len(articles.Items) != 1 || articles.Items[0].Key != "example" {
		t.Fatalf("articles = %#v", data["Articles"])
	}
	if objects.filter.ClassKey != "demo_article" || objects.filter.PerPage != 10 {
		t.Fatalf("filter = %#v", objects.filter)
	}
	expected := errors.New("database failure")
	objects.err = expected
	if _, err := controllerDemo(context.Background(), site.PageRequest{Objects: objects}); !errors.Is(err, expected) {
		t.Fatalf("controller error = %v", err)
	}
}
