package registry

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

func TestSettlementsAreChecked(t *testing.T) {
	tests := []struct {
		name string
		edit func(*SettlementDef)
		want string
	}{
		{
			"street not among the pieces",
			func(s *SettlementDef) { s.Street = "piece.house" },
			`.street: "piece.house" is not one of the pieces`,
		},
		{
			"unknown piece",
			func(s *SettlementDef) { s.Pieces["piece.nope"] = SettlementPiece{Weight: 1, Count: 1} },
			`unknown piece "piece.nope"`,
		},
		{
			"zero weight",
			func(s *SettlementDef) { s.Pieces["piece.street"] = SettlementPiece{Count: 1} },
			"weight and count must be at least 1",
		},
		{"too wide for the world", func(s *SettlementDef) { s.Radius = 500 }, "reaches outside the world"},
		{
			"unknown landmark",
			func(s *SettlementDef) { s.LandmarkMin["affordance.nope"] = 1 },
			`unknown affordance "affordance.nope"`,
		},
		{
			"on a place",
			func(s *SettlementDef) { s.At = SettlementAt{Col: 8, Row: 8} },
			"lies within the settlement's radius",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bundle := sampleBundle(t)
			bundle.Pieces = map[string]PieceDef{"piece.street": {
				Name:   "text.piece.street",
				Layers: []LayerDef{{Depth: 0, Rows: []string{"+.+"}}},
				Legend: map[string]kernel.ContentID{".": "terrain.air"},
				Marks:  map[string]string{"+": "door"},
				Doors:  []string{"+"},
			}}
			bundle.Text["text.piece.street"] = "a street"
			bundle.Text["text.settlement.a"] = "a town"
			def := SettlementDef{
				Name: "text.settlement.a", At: SettlementAt{Col: 50, Row: 20}, Radius: 5, Street: "piece.street",
				Pieces:      map[string]SettlementPiece{"piece.street": {Weight: 1, Count: 1}},
				LandmarkMin: map[string]int{},
			}
			test.edit(&def)
			bundle.Settlements = map[string]SettlementDef{"settlement.a": def}
			_, err := New(bundle)
			requireErrContains(t, err, test.want)
		})
	}
}

func TestGeographyLandmarksAreChecked(t *testing.T) {
	tests := []struct {
		name string
		edit func(*GeographyLandmark)
		want string
	}{
		{"unknown piece", func(l *GeographyLandmark) { l.Piece = "piece.nope" }, `unknown piece "piece.nope"`},
		{
			"unknown settlement",
			func(l *GeographyLandmark) { l.Near = "settlement.nope" },
			`unknown settlement "settlement.nope"`,
		},
		{
			"inside the walls",
			func(l *GeographyLandmark) { l.MinDistance = 1 },
			"does not clear the settlement's radius",
		},
		{
			"distances reversed",
			func(l *GeographyLandmark) { l.MaxDistance = l.MinDistance - 1 },
			"min_distance is above max_distance",
		},
		{"below the world", func(l *GeographyLandmark) { l.MaxDepth = 500 }, "reaches outside the world"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bundle := sampleBundle(t)
			bundle.Text["text.settlement.a"] = "a town"
			bundle.Settlements = map[string]SettlementDef{"settlement.a": {
				Name: "text.settlement.a", At: SettlementAt{Col: 40, Row: 22}, Radius: 5, Street: "piece.street",
				Pieces:      map[string]SettlementPiece{"piece.street": {Weight: 1, Count: 1}},
				LandmarkMin: map[string]int{},
			}}
			geography := bundle.Geographies["geography.deep"]
			geography.Landmarks = []GeographyLandmark{{
				Piece: "piece.lake", Near: "settlement.a",
				MinDistance: 10, MaxDistance: 20, MinDepth: 5, MaxDepth: 7,
			}}
			test.edit(&geography.Landmarks[0])
			bundle.Geographies["geography.deep"] = geography
			_, err := New(bundle)
			requireErrContains(t, err, test.want)
		})
	}
}

func TestTheWorldsGenerationLimitsAreChecked(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Bundle)
		want string
	}{
		{
			"no pocket reach",
			func(b *Bundle) { b.World.Geography, b.World.PocketReach = "geography.deep", 0 },
			"world.pocket_reach",
		},
		{"no keep relation", func(b *Bundle) { b.World.KeepAround = "" }, "world.keep_around: required"},
		{
			"undeclared keep relation",
			func(b *Bundle) { b.World.KeepAround = "nope" },
			`"nope" is not a declared relation`,
		},
		{
			"no lay attempts",
			func(b *Bundle) {
				b.World.LayAttempts = 0
				b.Text["text.settlement.a"] = "a town"
				b.Settlements = map[string]SettlementDef{"settlement.a": {
					Name: "text.settlement.a", At: SettlementAt{Col: 40, Row: 22}, Radius: 5, Street: "piece.street",
					Pieces: map[string]SettlementPiece{"piece.street": {Weight: 1, Count: 1}},
				}}
			},
			"world.lay_attempts",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bundle := sampleBundle(t)
			test.edit(&bundle)
			_, err := New(bundle)
			requireErrContains(t, err, test.want)
		})
	}
}
