package defaults

import "testing"

func TestRegistrationsFixedViews(t *testing.T) {
	regs := Registrations()
	if len(regs) != 6 {
		t.Fatalf("registrations = %d, want 6", len(regs))
	}
	for _, reg := range regs {
		if reg.Key == "" || reg.View == "" || reg.Controller == nil {
			t.Fatalf("registration %+v missing key/view/controller", reg)
		}
		if reg.Template != reg.View {
			t.Fatalf("registration %s: template %q != view %q", reg.Key, reg.Template, reg.View)
		}
	}
}
