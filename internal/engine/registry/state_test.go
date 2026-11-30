package registry

import (
	"strings"
	"testing"
)

// planValue finds the template's spawn value for the named field.
func planValue(tb testing.TB, reg *Registry, template, field string) (Value, bool) {
	tb.Helper()
	schema := reg.Schema()
	id, ok := schema.TemplateID(template)
	if !ok {
		tb.Fatalf("no template %q", template)
	}
	f, ok := schema.FieldID(field)
	if !ok {
		tb.Fatalf("no field %q", field)
	}
	for _, v := range schema.Plan(id).Values {
		if v.Field == f {
			return v, true
		}
	}
	return Value{}, false
}

func TestTemplatesSpawnWithTheirDeclaredFields(t *testing.T) {
	reg := sampleRegistry(t)
	schema := reg.Schema()
	glyph, ok := planValue(t, reg, "template.person.reaper", "glyph")
	if !ok || glyph.String != "@" {
		t.Errorf("reaper glyph = %+v, %v; want @", glyph, ok)
	}
	faction, ok := planValue(t, reg, "template.person.reaper", "faction")
	if !ok || schema.Name(faction.ID) != "faction.party" {
		t.Errorf("reaper faction = %q, %v; want faction.party", schema.Name(faction.ID), ok)
	}
	grants, ok := planValue(t, reg, "part.human_arm", "grants")
	action, _ := schema.NameID("action")
	if !ok || len(grants.Counts) != 1 || grants.Counts[0] != (Count{Key: action, Count: 1}) {
		t.Errorf("arm grants = %+v, want one action", grants.Counts)
	}
	if _, ok := planValue(t, reg, "part.human_arm", "glyph"); ok {
		t.Error("a part with no appearance spawns with a glyph")
	}
	if _, ok := schema.TemplateID("place.test.den"); !ok {
		t.Error("a place is not a template")
	}
	for _, name := range []string{"part_of", "member_of"} {
		if _, ok := schema.RelationID(name); !ok {
			t.Errorf("relation %q not declared", name)
		}
	}
}

func TestTwoGrantsOfOneKindAddUp(t *testing.T) {
	bundle := sampleBundle(t)
	arm := bundle.Parts["part.human_arm"]
	arm.Grants = []Grant{{Kind: "speed", Value: 2}, {Kind: "speed", Value: 3}}
	bundle.Parts["part.human_arm"] = arm
	reg, err := New(bundle)
	if err != nil {
		t.Fatal(err)
	}
	grants, _ := planValue(t, reg, "part.human_arm", "grants")
	if len(grants.Counts) != 1 || grants.Counts[0].Count != 5 {
		t.Errorf("grants = %+v, want speed 5", grants.Counts)
	}
}

func TestTheSchemaRejects(t *testing.T) {
	tests := []struct {
		name string
		edit func(*SchemaDef)
		want string
	}{
		{"an unknown kind", func(s *SchemaDef) { s.Fields["odd"] = FieldDef{Kind: "shade"} }, `unknown kind "shade"`},
		{
			"an unknown collection",
			func(s *SchemaDef) { s.Templates = append(s.Templates, "nowhere") },
			`unknown collection "nowhere"`,
		},
		{"a value of the wrong kind", func(s *SchemaDef) {
			s.Fields["glyph"] = FieldDef{Kind: KindNumber, From: "appearance.glyph"}
		}, "a field of kind number"},
		{"a relation twice", func(s *SchemaDef) { s.Relations = append(s.Relations, "part_of") }, "declared twice"},
		{"bounds the wrong way round", func(s *SchemaDef) {
			low, high := 5.0, 1.0
			s.Fields["odd"] = FieldDef{Kind: KindNumber, Min: &low, Max: &high}
		}, "is above max"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bundle := sampleBundle(t)
			tt.edit(&bundle.Schema)
			_, err := New(bundle)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one containing %q", err, tt.want)
			}
		})
	}
}
