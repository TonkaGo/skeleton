package main

import (
	"context"
	"fmt"

	"github.com/tonkago/tonkago/site"
)

func controllerDemo(ctx context.Context, request site.PageRequest) (map[string]any, error) {
	if request.Objects == nil {
		return nil, fmt.Errorf("object reader unavailable")
	}
	articles, err := request.Objects.List(ctx, site.ObjectFilter{
		ClassKey: "demo_article",
		Order:    "key asc",
		Page:     1,
		PerPage:  10,
	})
	if err != nil {
		return nil, fmt.Errorf("load demo articles: %w", err)
	}
	return map[string]any{"Articles": articles}, nil
}
