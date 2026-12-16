package controllerstest

import (
	"context"

	"github.com/tonkago/tonkago/site"
)

// FormObjects implements the full site.FormObjects contract for
// controller tests (editor-style: folder, unique key, CRUD).
type FormObjects struct {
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

func (f *FormObjects) EnsureFolder(_ context.Context, path string) (int64, error) {
	f.Folders = append(f.Folders, path)
	f.NextID++
	return f.NextID, f.Err
}

func (f *FormObjects) UniqueKey(_ context.Context, _ *int64, base string) (string, error) {
	f.Keys = append(f.Keys, base)
	if f.Err != nil {
		return "", f.Err
	}
	return base + "-1", nil
}

func (f *FormObjects) Create(_ context.Context, input site.NewObject) (site.CreatedObject, error) {
	f.Created = append(f.Created, input)
	if f.Err != nil {
		return site.CreatedObject{}, f.Err
	}
	f.NextID++
	return site.CreatedObject{ID: f.NextID, Key: input.Key, Path: "/" + input.Key}, nil
}

func (f *FormObjects) Publish(_ context.Context, id int64) error {
	f.Published = append(f.Published, id)
	return f.Err
}

func (f *FormObjects) Unpublish(_ context.Context, id int64) error {
	f.Unpub = append(f.Unpub, id)
	return f.Err
}

func (f *FormObjects) Update(_ context.Context, id int64, data map[string]any) error {
	if f.Updates == nil {
		f.Updates = map[int64]map[string]any{}
	}
	f.Updates[id] = data
	return f.Err
}

func (f *FormObjects) Delete(_ context.Context, id int64) error {
	f.Deleted = append(f.Deleted, id)
	return f.Err
}

// Objects is a minimal site.ObjectReader fake for page-controller
// tests: it records the last list filter and serves one example item.
type Objects struct {
	Filter site.ObjectFilter
	Err    error
}

func (objects *Objects) List(_ context.Context, filter site.ObjectFilter) (site.ObjectPage, error) {
	objects.Filter = filter
	return site.ObjectPage{Items: []site.Object{{Key: "example"}}}, objects.Err
}

func (*Objects) ByID(context.Context, int64) (*site.Object, error)    { return nil, nil }
func (*Objects) ByPath(context.Context, string) (*site.Object, error) { return nil, nil }
