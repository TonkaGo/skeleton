package main

import (
	"context"

	"github.com/tonkago/tonkago/site"
)

// formObjectsFake implements the full site.FormObjects contract for
// controller tests (ReferenceCMS-style: folder, unique key, CRUD).
type formObjectsFake struct {
	site.ObjectReader // tests embed a reader fake or use nil behavior

	Folders   []string
	Keys      []string
	Created   []site.NewObject
	Published []int64
	Unpub     []int64
	Updates   map[int64]map[string]any
	Deleted   []int64
	Err       error
	NextID    int64
}

func (f *formObjectsFake) EnsureFolder(_ context.Context, path string) (int64, error) {
	f.Folders = append(f.Folders, path)
	f.NextID++
	return f.NextID, f.Err
}

func (f *formObjectsFake) UniqueKey(_ context.Context, _ *int64, base string) (string, error) {
	f.Keys = append(f.Keys, base)
	if f.Err != nil {
		return "", f.Err
	}
	return base + "-1", nil
}

func (f *formObjectsFake) Create(_ context.Context, input site.NewObject) (site.CreatedObject, error) {
	f.Created = append(f.Created, input)
	if f.Err != nil {
		return site.CreatedObject{}, f.Err
	}
	f.NextID++
	return site.CreatedObject{ID: f.NextID, Key: input.Key, Path: "/" + input.Key}, nil
}

func (f *formObjectsFake) Publish(_ context.Context, id int64) error {
	f.Published = append(f.Published, id)
	return f.Err
}

func (f *formObjectsFake) Unpublish(_ context.Context, id int64) error {
	f.Unpub = append(f.Unpub, id)
	return f.Err
}

func (f *formObjectsFake) Update(_ context.Context, id int64, data map[string]any) error {
	if f.Updates == nil {
		f.Updates = map[int64]map[string]any{}
	}
	f.Updates[id] = data
	return f.Err
}

func (f *formObjectsFake) Delete(_ context.Context, id int64) error {
	f.Deleted = append(f.Deleted, id)
	return f.Err
}
