// Package sitekit brings the ReferenceCMS working style to TonkaGo page
// controllers: a controller is a struct with action methods, and
// sitekit.Auto turns them into the core registrations. One action
// usually renders one view — by convention site/documents/<action>.html —
// and hands its values to the template as .Controller (like
// render('default/home.html.twig', [...]) in ReferenceCMS).
//
// A form lives in the same action family: the method <Action>Form
// processes the POST of the action <Action> (ReferenceCMS style: one action
// handles view AND form), and its result (field errors, redirect,
// flash) is wired by the core.
package sitekit

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"github.com/tonkago/tonkago/site"
)

// Out is the result of an action: the values land in the template as
// .Controller (the core's DocumentController value map — an alias, so
// action methods match the core signature directly).
type Out = map[string]any

// Frontend is the base of every controller (like ReferenceCMS's
// FrontendController). It stays stateless: the per-request context
// (objects, mail, newsletter, query) arrives with every call, so one
// controller value is safe for concurrent renders.
type Frontend struct{}

// pageAction renders the view of an action and passes values to it.
type pageAction = site.DocumentController

// formAction processes the POST of its page action.
type formAction = site.DocumentFormController

// Auto reads the action methods of the given controllers and produces
// the core registrations:
//
//	page action: func (c T) Name(ctx context.Context, r site.DocumentRequest) (Out, error)
//	             → key "<controller>.<action>", view site/documents/<action>.html
//	form action: func (c T) NameForm(ctx context.Context, r site.DocumentFormRequest) (site.FormResult, error)
//	             → attaches to the page action Name
//
// Action and controller names are kebab-cased ("EditablesTest" →
// "editables-test"); a controller may override the conventional view
// per action with the optional interface ViewNamer (ViewFor(action)).
func Auto(controllers ...any) ([]site.Registration, error) {
	registrations := make([]site.Registration, 0, len(controllers))
	for _, controller := range controllers {
		own, err := auto(controller)
		if err != nil {
			return nil, err
		}
		registrations = append(registrations, own...)
	}
	return registrations, nil
}

// auto builds the registrations of one controller.
func auto(controller any) ([]site.Registration, error) {
	typ := reflect.TypeOf(controller)
	for typ != nil && typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ == nil || typ.Kind() != reflect.Struct || typ.Name() == "" {
		return nil, fmt.Errorf("sitekit: controller needs a named struct type, got %T", controller)
	}
	base := kebab(typ.Name())

	// Pointer value so that both value- and pointer-receiver methods
	// are in the method set.
	pointer := reflect.New(typ)
	pointer.Elem().Set(reflect.ValueOf(stripPointer(controller)))

	page, form, order := actionsOf(pointer, typ)
	if len(page) == 0 {
		return nil, fmt.Errorf("sitekit: controller %s has no page actions", typ.Name())
	}

	viewNamer, _ := controller.(ViewNamer)
	registrations := make([]site.Registration, 0, len(order))
	for _, action := range order {
		view := "site/documents/" + action + ".html"
		if viewNamer != nil {
			if custom := strings.TrimSpace(viewNamer.ViewFor(action)); custom != "" {
				view = custom
			}
		}
		registration := site.Registration{
			Key:        base + "." + action,
			Template:   view,
			Controller: page[action],
		}
		if formFn, ok := form[action]; ok {
			registration.Form = formFn
		}
		registrations = append(registrations, registration)
	}
	return registrations, nil
}

// ViewNamer lets a controller override the conventional view of an
// action (site/documents/<action>.html) — for actions whose template
// carries a different name.
type ViewNamer interface {
	ViewFor(action string) string
}

// actionsOf collects the page and form actions of a controller in
// declaration order (reflect keeps method order alphabetical; the
// order list preserves first-seen page actions).
func actionsOf(pointer reflect.Value, typ reflect.Type) (map[string]pageAction, map[string]formAction, []string) {
	page := map[string]pageAction{}
	form := map[string]formAction{}
	order := []string{}
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	requestType := reflect.TypeOf(site.DocumentRequest{})
	formRequestType := reflect.TypeOf(site.DocumentFormRequest{})
	outType := reflect.TypeOf(Out{})
	formResultType := reflect.TypeOf(site.FormResult{})
	errorType := reflect.TypeOf((*error)(nil)).Elem()

	matches := func(m reflect.Method, in reflect.Type, out reflect.Type) bool {
		t := m.Type
		return t.NumIn() == 3 && t.In(1) == ctxType && t.In(2) == in &&
			t.NumOut() == 2 && t.Out(0) == out && t.Out(1) == errorType
	}

	for i := 0; i < typ.NumMethod(); i++ {
		method := typ.Method(i)
		name := method.Name
		switch {
		case matches(method, requestType, outType):
			bound := pointer.Method(i)
			page[kebab(name)] = func(ctx context.Context, req site.DocumentRequest) (Out, error) {
				result := bound.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(req)})
				values, _ := result[0].Interface().(Out)
				err, _ := result[1].Interface().(error)
				return values, err
			}
			order = append(order, kebab(name))
		case matches(method, formRequestType, formResultType) && strings.HasSuffix(name, "Form"):
			action := kebab(strings.TrimSuffix(name, "Form"))
			bound := pointer.Method(i)
			form[action] = func(ctx context.Context, req site.DocumentFormRequest) (site.FormResult, error) {
				result := bound.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(req)})
				resultValue, _ := result[0].Interface().(site.FormResult)
				err, _ := result[1].Interface().(error)
				return resultValue, err
			}
		}
	}
	return page, form, order
}

// kebab turns a camel-case action name into its key and view name:
// "EditablesTest" → "editables-test" (view editables-test.html).
func kebab(name string) string {
	var out strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) {
			if i > 0 {
				out.WriteRune('-')
			}
			out.WriteRune(unicode.ToLower(r))
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// stripPointer copies a pointer controller to its value.
func stripPointer(controller any) any {
	value := reflect.ValueOf(controller)
	if value.Kind() == reflect.Pointer {
		return value.Elem().Interface()
	}
	return controller
}
