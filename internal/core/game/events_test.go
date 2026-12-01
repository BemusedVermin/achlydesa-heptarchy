package game_test

import (
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// paramKinds is the Go type that holds each kind of declared event parameter.
var paramKinds = map[reflect.Type]content.EventParamKind{
	reflect.TypeFor[api.UID]():           "entity",
	reflect.TypeFor[[]api.UID]():         "entities",
	reflect.TypeFor[int]():               "int",
	reflect.TypeFor[int64]():             "int",
	reflect.TypeFor[bool]():              "flag",
	reflect.TypeFor[string]():            "string",
	reflect.TypeFor[api.ContentID]():     "id",
	reflect.TypeFor[[]api.ContentID]():   "ids",
	reflect.TypeFor[api.Cell]():          "cell",
	reflect.TypeFor[api.Text]():          "text",
	reflect.TypeFor[api.Fact]():          "fact",
	reflect.TypeFor[map[string]string](): "choices",
}

func TestEveryDeclaredEventDecodesIntoAStructWithItsFields(t *testing.T) {
	g, _, _ := gametest.New(t, 1, nil)
	reg := contenttest.Sample(t)
	kinds := reg.EventKinds()
	if len(kinds) == 0 {
		t.Fatal("the test content declares no events")
	}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			def, _ := reg.Event(kind)
			typ, ok := g.Codec().EventType(kind)
			if !ok {
				t.Fatalf("no api struct is registered for %q", kind)
			}
			fields := map[string]content.EventParamKind{}
			for field := range typ.Fields() {
				name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
				kind, known := paramKinds[field.Type]
				if !known {
					t.Fatalf("field %s has type %s, which no parameter kind holds", field.Name, field.Type)
				}
				fields[name] = kind
			}
			if !maps.Equal(fields, def.Params) {
				t.Errorf("declared params %v, struct fields %v", def.Params, fields)
			}
		})
	}
}

func TestADeclaredEventWithAParamItsStructLacksDoesNotDecode(t *testing.T) {
	g, _, _ := gametest.New(t, 1, nil)
	_, err := g.Codec().DecodeDeclared(kernel.Declared{
		Kind: api.FellKind, Params: map[string]any{"body": api.UID(3), "cells": 2, "height": 1},
	})
	if err == nil {
		t.Error("decoded a param the struct has no field for")
	}
	got, err := g.Codec().DecodeDeclared(kernel.Declared{
		Kind: api.FellKind, Params: map[string]any{"body": api.UID(3), "cells": 2},
	})
	if err != nil || got != (api.Fell{Body: 3, Cells: 2}) {
		t.Errorf("decoded %v, %v", got, err)
	}
}
