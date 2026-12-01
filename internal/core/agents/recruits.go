package agents

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/rules"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

const recruitSystem = "agents.recruits"

// Text IDs of the reasons a hire or a payment is refused.
const (
	notInPartyReason api.ContentID = "text.agents.not_in_party"
	partyFullReason  api.ContentID = "text.agents.party_full"
	cannotPayReason  api.ContentID = "text.agents.cannot_pay"
	cannotQuitReason api.ContentID = "text.agents.cannot_quit"
	priceTextID      api.ContentID = "text.agents.price"
)

func installRecruits(w *gameworld.World) error {
	drive := map[string]rules.Kind{"drive": rules.KindText}
	for _, p := range []actions.Primitive{
		{
			Name: "hire", Params: []string{"drive"}, Kinds: drive, VerifyContent: verifyDrive,
			Apply: applyHire, Check: checkHire, Impossible: impossibleHire, Detail: hirePrice,
		},
		{
			Name: "pay", Params: []string{"drive"}, Kinds: drive, VerifyContent: verifyDrive,
			Apply: applyPay, Check: checkPay, Impossible: impossiblePay, Detail: payPrice,
		},
		{
			Name: "quit", Params: []string{"faction"},
			Kinds: map[string]rules.Kind{"faction": rules.KindText},
			VerifyContent: func(reg *content.Registry, raw map[string]string) error {
				return actions.KnownIDs(raw, map[string]func(api.ContentID) bool{"faction": actions.Known(reg.Faction)})
			},
			Apply: applyQuit, Check: checkQuit, Impossible: impossibleUnprompted,
		},
		{
			Name: "rob", Params: []string{"amount"}, Apply: applyRob, Check: checkRob,
			Impossible: impossibleUnprompted,
		},
		{
			Name: "unprompted", Apply: func(*actions.EffectContext, actions.EffectParams) error { return nil },
			Impossible: impossibleUnprompted,
		},
	} {
		if err := actions.RegisterPrimitive(w, p); err != nil {
			return err
		}
	}
	return w.Systems.Register(gameworld.System{Name: recruitSystem, Cadence: timeline.EachStep, Run: runRecruits})
}

// recruitOf is the recruit definition of the body's template.
func recruitOf(w *gameworld.World, body ecs.Entity) (content.RecruitDef, bool) {
	template, ok := w.Content.Template(w.TemplateOf(body))
	if !ok || template.Recruit == nil {
		return content.RecruitDef{}, false
	}
	return *template.Recruit, true
}

// payment picks, from the holder's unbound stacks in item order, the items that meet each want, or
// reports false when the holder cannot.
func payment(w *gameworld.World, holder ecs.Entity, wants []content.WantDef) ([]comp.ItemStack, bool) {
	inventories := ecs.NewMap[comp.Inventory](w.ECS)
	if !inventories.Has(holder) {
		return nil, len(wants) == 0
	}
	left := map[api.ContentID]int{}
	for _, stack := range inventories.Get(holder).Stacks {
		if stack.BoundTo == 0 {
			left[stack.Item] += stack.Count
		}
	}
	var out []comp.ItemStack
	for _, want := range wants {
		need := want.Count
		for _, stack := range inventories.Get(holder).Stacks {
			if need == 0 {
				break
			}
			item, ok := w.Content.Item(stack.Item)
			if !ok || stack.BoundTo != 0 || !slices.Contains(item.Tags, want.Tag) {
				continue
			}
			take := min(need, left[stack.Item])
			if take > 0 {
				left[stack.Item] -= take
				need -= take
				out = append(out, comp.ItemStack{Item: stack.Item, Count: take})
			}
		}
		if need > 0 {
			return nil, false
		}
	}
	return out, true
}

func priceText(wants []content.WantDef) string {
	parts := make([]string, len(wants))
	for i, want := range wants {
		parts[i] = strconv.Itoa(want.Count) + " " + want.Tag
	}
	return strings.Join(parts, ", ")
}

func livingMembers(w *gameworld.World, party ecs.Entity) int {
	dead := ecs.NewMap[comp.Dead](w.ECS)
	n := 0
	for _, member := range anatomy.Members(w, party) {
		if !dead.Has(member) {
			n++
		}
	}
	return n
}

func cannotPay(wants []content.WantDef) api.Text {
	return api.Text{ID: cannotPayReason, Args: map[string]string{"price": priceText(wants)}}
}

func checkHire(ctx *actions.EffectContext, _ actions.EffectParams) (bool, api.Text) {
	w := ctx.World
	party, ok := anatomy.PartyOf(w, ctx.Source)
	if !ok {
		return false, api.Text{ID: notInPartyReason}
	}
	def, _ := recruitOf(w, ctx.Target)
	if livingMembers(w, party) >= w.Content.Party().Slots {
		return false, api.Text{ID: partyFullReason}
	}
	wants := content.RecruitBundle(def)
	if _, ok := payment(w, party, wants); !ok {
		return false, cannotPay(wants)
	}
	return true, api.Text{}
}

func impossibleHire(ctx *actions.EffectContext, _ actions.EffectParams) (bool, api.Text) {
	_, hirable := recruitOf(ctx.World, ctx.Target)
	_, member := anatomy.PartyOf(ctx.World, ctx.Target)
	return !hirable || member || anatomy.OutOfFight(ctx.World, ctx.Target), api.Text{}
}

// applyHire takes the bundle from the party's inventory into the recruit's, and makes the recruit
// the party's last member with the allegiance of whoever hired it, hired and paid up.
func applyHire(ctx *actions.EffectContext, p actions.EffectParams) error {
	w := ctx.World
	if ok, _ := checkHire(ctx, p); !ok {
		return nil
	}
	drive, err := p.String("drive")
	if err != nil {
		return err
	}
	party, _ := anatomy.PartyOf(w, ctx.Source)
	def, _ := recruitOf(w, ctx.Target)
	if err := handOver(ctx, party, content.RecruitBundle(def)); err != nil {
		return err
	}
	if faction, ok := w.Faction(ctx.Source); ok {
		if err := w.SetFaction(ctx.Target, faction); err != nil {
			return err
		}
	}
	if err := anatomy.Join(w, party, ctx.Target); err != nil {
		return err
	}
	timeline.Resume(w, ctx.Target)
	drop(w, ctx.Target)
	ecs.NewMap[comp.Mind](w.ECS).Get(ctx.Target).Goal = ""
	setPaid(w, ctx.Target, drive)
	return nil
}

// handOver moves the items that meet the wants from the holder to the target, by the source.
func handOver(ctx *actions.EffectContext, holder ecs.Entity, wants []content.WantDef) error {
	stacks, _ := payment(ctx.World, holder, wants)
	for _, stack := range stacks {
		if reason := inventory.Transfer(
			ctx.World, holder, ctx.Target, ctx.Source, stack.Item, stack.Count,
		); reason != inventory.None {
			return fmt.Errorf(
				"agents: handing over %q was refused with reason %d after its check passed",
				stack.Item,
				reason,
			)
		}
	}
	return nil
}

func setPaid(w *gameworld.World, body ecs.Entity, drive string) {
	carriers := ecs.NewMap[comp.Drives](w.ECS)
	if carriers.Has(body) {
		if _, carried := carriers.Get(body).Levels[api.ContentID(drive)]; carried {
			carriers.Get(body).Levels[api.ContentID(drive)] = 0
		}
	}
}

// payee reports whether the target is a hirable member of the source's party.
func payee(w *gameworld.World, source, target ecs.Entity) bool {
	if _, ok := recruitOf(w, target); !ok {
		return false
	}
	mine, ok := anatomy.PartyOf(w, source)
	theirs, member := anatomy.PartyOf(w, target)
	return ok && member && mine == theirs
}

func checkPay(ctx *actions.EffectContext, _ actions.EffectParams) (bool, api.Text) {
	w := ctx.World
	if !payee(w, ctx.Source, ctx.Target) {
		return false, api.Text{ID: notInPartyReason}
	}
	party, _ := anatomy.PartyOf(w, ctx.Source)
	def, _ := recruitOf(w, ctx.Target)
	if _, ok := payment(w, party, def.Wants); !ok {
		return false, cannotPay(def.Wants)
	}
	return true, api.Text{}
}

func impossiblePay(ctx *actions.EffectContext, _ actions.EffectParams) (bool, api.Text) {
	return !payee(ctx.World, ctx.Source, ctx.Target), api.Text{}
}

// applyPay hands the recruit its upkeep from the party's inventory, and its drive for pay is met.
func applyPay(ctx *actions.EffectContext, p actions.EffectParams) error {
	if ok, _ := checkPay(ctx, p); !ok {
		return nil
	}
	drive, err := p.String("drive")
	if err != nil {
		return err
	}
	party, _ := anatomy.PartyOf(ctx.World, ctx.Source)
	def, _ := recruitOf(ctx.World, ctx.Target)
	if err := handOver(ctx, party, def.Wants); err != nil {
		return err
	}
	setPaid(ctx.World, ctx.Target, drive)
	return nil
}

func checkQuit(ctx *actions.EffectContext, _ actions.EffectParams) (bool, api.Text) {
	party, ok := anatomy.PartyOf(ctx.World, ctx.Source)
	leads := ok && ecs.NewMap[comp.Party](ctx.World.ECS).Get(party).Leader == ctx.World.UIDOf(ctx.Source)
	if !ok || leads {
		return false, api.Text{ID: cannotQuitReason}
	}
	return true, api.Text{}
}

// impossibleUnprompted hides an act that is only ever a body's own choice from the player who
// controls it.
func impossibleUnprompted(ctx *actions.EffectContext, _ actions.EffectParams) (bool, api.Text) {
	return timeline.ControllerOf(ctx.World, ctx.Source) == timeline.PlayerController, api.Text{}
}

// applyQuit takes the body out of its party and makes it its own again, with the allegiance
// the effect names. Its body, grafts, pieces and inventory go with it.
func applyQuit(ctx *actions.EffectContext, p actions.EffectParams) error {
	w := ctx.World
	if ok, _ := checkQuit(ctx, p); !ok {
		return nil
	}
	faction, err := p.String("faction")
	if err != nil {
		return err
	}
	body := ctx.Source
	anatomy.Leave(w, body)
	if err := w.SetFaction(body, api.ContentID(faction)); err != nil {
		return err
	}
	if actors := ecs.NewMap[comp.Actor](w.ECS); actors.Has(body) {
		actors.Get(body).Controller = MindController
	}
	timeline.Resume(w, body)
	drop(w, body)
	ecs.NewMap[comp.Mind](w.ECS).Get(body).Goal = ""
	return nil
}

func priceDetail(ctx *actions.EffectContext, wants []content.WantDef) string {
	return ctx.World.Content.Render(api.Text{ID: priceTextID, Args: map[string]string{"price": priceText(wants)}})
}

func hirePrice(ctx *actions.EffectContext, _ actions.EffectParams) string {
	def, ok := recruitOf(ctx.World, ctx.Target)
	if !ok {
		return ""
	}
	return priceDetail(ctx, content.RecruitBundle(def))
}

func payPrice(ctx *actions.EffectContext, _ actions.EffectParams) string {
	def, ok := recruitOf(ctx.World, ctx.Target)
	if !ok {
		return ""
	}
	return priceDetail(ctx, def.Wants)
}

// runRecruits lets each recruit that follows the party think. One whose goal is its own, such as
// grumbling or quitting, is handed to the mind controller until the goal changes or its plan is done.
func runRecruits(w *gameworld.World) error {
	dead := ecs.NewMap[comp.Dead](w.ECS)
	delegates := ecs.NewMap[comp.Delegate](w.ECS)
	minds := ecs.NewMap[comp.Mind](w.ECS)
	var bodies []ecs.Entity
	query := ecs.NewFilter1[comp.Mind](w.ECS).Query()
	for query.Next() {
		if _, member := anatomy.PartyOf(w, query.Entity()); member {
			bodies = append(bodies, query.Entity())
		}
	}
	for _, body := range w.SortByUID(bodies) {
		if dead.Has(body) || anatomy.OutOfFight(w, body) || delegates.Has(body) ||
			timeline.ControllerOf(w, body) == timeline.PlayerController {
			continue
		}
		if _, hirable := recruitOf(w, body); !hirable {
			continue
		}
		if err := think(w, body); err != nil {
			return err
		}
		if minds.Get(body).Goal != "" {
			if err := timeline.DelegateTo(w, body, MindController); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkRob holds when a living member of the source's party stands next to it and is not hostile to it.
func checkRob(ctx *actions.EffectContext, _ actions.EffectParams) (bool, api.Text) {
	w := ctx.World
	party, ok := anatomy.PartyOf(w, ctx.Source)
	from, placed := w.Position(ctx.Source)
	if !ok || !placed {
		return false, api.Text{ID: notInPartyReason}
	}
	dead := ecs.NewMap[comp.Dead](w.ECS)
	for _, member := range anatomy.Members(w, party) {
		at, memberPlaced := w.Position(member)
		if member == ctx.Source || dead.Has(member) || !memberPlaced || anatomy.Hostile(w, ctx.Source, member) {
			continue
		}
		if space.CellDistance(from, at) <= 1 {
			return true, api.Text{}
		}
	}
	return false, api.Text{ID: notInPartyReason}
}

// applyRob moves up to amount of the party's unbound items, in item order, into the source's own
// inventory.
func applyRob(ctx *actions.EffectContext, p actions.EffectParams) error {
	w := ctx.World
	if ok, _ := checkRob(ctx, p); !ok {
		return nil
	}
	amount, err := p.Int("amount")
	if err != nil {
		return err
	}
	party, _ := anatomy.PartyOf(w, ctx.Source)
	var stacks []comp.ItemStack
	held := ecs.NewMap[comp.Inventory](w.ECS)
	if !held.Has(party) {
		return nil
	}
	for _, stack := range held.Get(party).Stacks {
		if stack.BoundTo == 0 {
			stacks = append(stacks, stack)
		}
	}
	for _, stack := range stacks {
		take := min(amount, inventory.Count(w, party, stack.Item, 0))
		if take <= 0 {
			continue
		}
		if reason := inventory.Transfer(w, party, ctx.Source, ctx.Source, stack.Item, take); reason != inventory.None {
			return fmt.Errorf("agents: robbing %q was refused with reason %d", stack.Item, reason)
		}
		amount -= take
	}
	return nil
}
