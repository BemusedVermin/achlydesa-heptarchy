package rules

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// allTag is the channel tag that matches every channel of an agent.
const allTag = "all"

// EntitySet is which entities a selector means.
type EntitySet string

// The entity selectors. Allies, enemies, others and everyone all mean "in sight of the source";
// witnesses means in sight of the target, for an event such as a death that has no source.
const (
	EntitiesSelf   EntitySet = "self"
	EntitiesTarget EntitySet = "target"
	// EntitiesAllies are in sight, not hostile to the source, and not the source.
	EntitiesAllies EntitySet = "allies"
	// EntitiesEnemies are in sight and hostile to the source.
	EntitiesEnemies EntitySet = "enemies"
	// EntitiesOthers are in sight and not the source.
	EntitiesOthers EntitySet = "others"
	// EntitiesEveryone are in sight, and the source.
	EntitiesEveryone EntitySet = "everyone"
	// EntitiesWitnesses are in sight of the target, and not the target.
	EntitiesWitnesses EntitySet = "witnesses"
)

var entitySets = []EntitySet{
	EntitiesSelf, EntitiesTarget, EntitiesAllies, EntitiesEnemies, EntitiesOthers, EntitiesEveryone,
	EntitiesWitnesses,
}

// EntitySelector is a parsed entity selector: a set of entities, optionally narrowed to those whose
// template carries a tag, written <set>[<tag>] such as others[crawls].
type EntitySelector struct {
	Set EntitySet
	// Tag, when set, keeps only entities whose template has it.
	Tag string
}

// ChannelSelector is a parsed channel selector: the action's own channels, the target part, or the
// channels of some entities that carry a tag.
type ChannelSelector struct {
	Used       bool
	TargetPart bool
	Entities   EntitySelector
	// Tag "all" matches every channel.
	Tag string
}

// ParseEntities parses an entity selector: self, target, allies, enemies, others, everyone or
// witnesses, each optionally followed by a template tag in brackets, such as others[crawls].
func ParseEntities(src string) (EntitySelector, error) {
	name, tag := src, ""
	if open := strings.IndexByte(src, '['); open >= 0 {
		if !strings.HasSuffix(src, "]") || !validTag(src[open+1:len(src)-1]) {
			return EntitySelector{}, fmt.Errorf("bad body selector %q: want <set>[<tag>] with a lower-case tag", src)
		}
		name, tag = src[:open], src[open+1:len(src)-1]
	}
	set := EntitySet(name)
	if !slices.Contains(entitySets, set) {
		return EntitySelector{}, fmt.Errorf("bad body selector %q: want one of %v", src, entitySets)
	}
	return EntitySelector{Set: set, Tag: tag}, nil
}

// ParseChannels parses a channel selector: used, target_part, or <entities>:<tag>, such as
// target:all, target:arm or self:body.
func ParseChannels(src string) (ChannelSelector, error) {
	switch src {
	case "used":
		return ChannelSelector{Used: true}, nil
	case "target_part":
		return ChannelSelector{TargetPart: true}, nil
	}
	entities, tag, ok := strings.Cut(src, ":")
	if !ok {
		return ChannelSelector{}, fmt.Errorf("bad channel selector %q: want used, target_part or <bodies>:<tag>", src)
	}
	set, err := ParseEntities(entities)
	if err != nil {
		return ChannelSelector{}, fmt.Errorf("bad channel selector %q: %w", src, err)
	}
	if !validTag(tag) {
		return ChannelSelector{}, fmt.Errorf("bad channel selector %q: tag %q must be lower-case words", src, tag)
	}
	return ChannelSelector{Entities: set, Tag: tag}, nil
}

func validTag(tag string) bool {
	if tag == "" || tag[0] < 'a' || tag[0] > 'z' {
		return false
	}
	for _, r := range tag {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
}

// Entities resolves a selector for the call, sorted by UID.
func (r *Rules) Entities(sel EntitySelector, call *Call) ([]kernel.UID, error) {
	return r.resolveEntities(sel, call)
}

func (r *Rules) resolveEntities(sel EntitySelector, call *Call) ([]kernel.UID, error) {
	w := r.world
	var out []kernel.UID
	switch sel.Set {
	case EntitiesSelf:
		out = r.livingOnly(call.Source)
	case EntitiesTarget:
		out = r.livingOnly(call.Target)
	case EntitiesWitnesses:
		inSight, err := w.InSight(call.Target)
		if err != nil {
			return nil, err
		}
		out = slices.DeleteFunc(inSight, func(id kernel.UID) bool { return id == call.Target })
	default:
		inSight, err := w.InSight(call.Source)
		if err != nil {
			return nil, err
		}
		for _, id := range inSight {
			isSource := id == call.Source
			switch sel.Set {
			case EntitiesEveryone:
				out = append(out, id)
			case EntitiesOthers:
				if !isSource {
					out = append(out, id)
				}
			case EntitiesAllies:
				if !isSource && !w.Hostile(call.Source, id) {
					out = append(out, id)
				}
			case EntitiesEnemies:
				if !isSource && w.Hostile(call.Source, id) {
					out = append(out, id)
				}
			case EntitiesSelf, EntitiesTarget, EntitiesWitnesses:
			}
		}
	}
	if sel.Tag != "" {
		out = slices.DeleteFunc(out, func(id kernel.UID) bool { return !slices.Contains(w.TemplateTags(id), sel.Tag) })
	}
	slices.Sort(out)
	return out, nil
}

// Channels resolves a selector for the call, sorted by UID.
func (r *Rules) Channels(sel ChannelSelector, call *Call) ([]timeline.Channel, error) {
	return r.resolveChannels(sel, call)
}

func (r *Rules) livingOnly(id kernel.UID) []kernel.UID {
	if id != 0 && r.world.Alive(id) {
		return []kernel.UID{id}
	}
	return nil
}

// resolveChannels returns the selected channels, sorted by UID. A tag nothing carries gives none.
func (r *Rules) resolveChannels(sel ChannelSelector, call *Call) ([]timeline.Channel, error) {
	w := r.world
	var out []timeline.Channel
	switch {
	case sel.Used:
		for _, c := range call.Used {
			if w.Alive(c.ID) {
				out = append(out, c)
			}
		}
	case sel.TargetPart:
		if call.TargetPart != 0 && call.Target != 0 && w.Alive(call.TargetPart) && w.Alive(call.Target) {
			out = append(out, r.partChannel(call.Target, call.TargetPart))
		}
	default:
		entities, err := r.resolveEntities(sel.Entities, call)
		if err != nil {
			return nil, err
		}
		for _, id := range entities {
			for _, c := range w.Timeline().Channels(id) {
				if sel.Tag == allTag || slices.Contains(c.Tags, sel.Tag) {
					out = append(out, c)
				}
			}
		}
	}
	slices.SortStableFunc(out, func(a, b timeline.Channel) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

// partChannel finds the related entity among the owner's channels, so it comes with its tags.
func (r *Rules) partChannel(owner, related kernel.UID) timeline.Channel {
	for _, c := range r.world.Timeline().Channels(owner) {
		if c.ID == related {
			return c
		}
	}
	return timeline.Channel{ID: related, Owner: owner}
}
