package registry

import "testing"

func TestAMisspelledIDInADeclaredStepFailsAtLoad(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Bundle)
		want string
	}{
		{"a step's id param", func(b *Bundle) {
			rest := b.Actions["action.rest"]
			rest.OnLand[0].Params["affordance"] = "affordance.rset"
			b.Actions["action.rest"] = rest
		}, `actions["action.rest"].on_land[0] (rest).affordance: no record has the ID "affordance.rset"`},
		{"a picker's param", func(b *Bundle) {
			b.Pickers["flee"].Params["move"] = "move.wlak"
		}, `pickers["flee"].params.move: no record has the ID "move.wlak"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bundle := sampleBundle(t)
			tt.edit(&bundle)
			_, err := New(bundle)
			requireErrContains(t, err, tt.want)
		})
	}
}
