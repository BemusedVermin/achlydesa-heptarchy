package actions_test

import (
	"testing"

	"github.com/expr-lang/expr/vm"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/rules"
)

const formulasStar = `
def windup(env):
    return 0

def move_cost(env):
    return 1

def ai_score(env):
    target = env["target"]
    kind = env["chosen"]["type"]
    inventory = env["inventory"]
    unheld = (kind == "type.name" and inventory.get("item.name", 0) == 0) or (kind == "type.keepsake" and inventory.get("item.keepsake", 0) == 0)
    immune = kind in target["immune_to"] or unheld
    hit = 0 if immune else (6 if kind in target["weak_to"] else 3)
    score = -100 if env["material_known"] and immune else hit
    if target["integrity"] > 0 and hit >= target["integrity"]:
        score += 4
    if target["is_party"]:
        score += 1
    return score - env["windup"] * 0.1 + env["height"] * 0.5
`

func scoreEnv() content.ScoreEnv {
	return content.ScoreEnv{
		Target: content.BodyEnv{
			Integrity: 5,
			Material: content.Record{ID: "material.clay", Lists: map[string][]string{
				"immune_to": {"type.soak"}, "weak_to": {"type.cut"},
			}},
		},
		Chosen:    map[string]content.Record{"type": {ID: "type.cut"}},
		Inventory: map[string]int{"item.name": 1},
		Windup:    2, Height: 1,
	}
}

// starlarkEnv is the score environment as a rule would be handed it, built per call as the game
// would build it.
func starlarkEnv(env content.ScoreEnv) map[string]any {
	inventory := make(map[string]any, len(env.Inventory))
	for item, n := range env.Inventory {
		inventory[item] = n
	}
	list := func(name string) []any {
		var out []any
		for _, id := range env.Target.Material.Lists[name] {
			out = append(out, id)
		}
		return out
	}
	return map[string]any{
		"target": map[string]any{
			"integrity": env.Target.Integrity, "is_party": env.Target.IsParty,
			"immune_to": list("immune_to"), "weak_to": list("weak_to"),
		},
		"chosen":         map[string]any{"type": env.Chosen["type"].ID},
		"inventory":      inventory,
		"material_known": env.MaterialKnown,
		"windup":         env.Windup,
		"height":         env.Height,
	}
}

// BenchmarkFormula measures the hot one-line formulas in Expr against the same in Starlark.
func BenchmarkFormula(b *testing.B) {
	reg := contenttest.Sample(b)
	program, err := rules.Compile([]registry.Module{{Path: "bench/formulas.star", Source: formulasStar}}, nil, nil)
	if err != nil {
		b.Fatal(err)
	}
	aiScore := reg.Combat().AIScore
	cases := []struct {
		name, src string
		env       any
		starlark  func() map[string]any
	}{
		{"windup", "0", content.ActionEnv{}, func() map[string]any { return map[string]any{} }},
		{"move_cost", "1", content.MoveEnv{}, func() map[string]any { return map[string]any{} }},
		{"ai_score", aiScore, scoreEnv(), func() map[string]any { return starlarkEnv(scoreEnv()) }},
	}
	for _, c := range cases {
		b.Run(c.name+"/expr", func(b *testing.B) {
			compiled, err := reg.Compile(c.src, c.env)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				if _, err := vm.Run(compiled, c.env); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(c.name+"/starlark", func(b *testing.B) {
			for b.Loop() {
				if _, err := program.Call(nil, "formulas."+c.name, []any{c.starlark()}, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
