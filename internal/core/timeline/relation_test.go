package timeline_test

import (
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
)

func TestTheChannelRelationCanBeAnyDeclaredRelation(t *testing.T) {
	bundle := contenttest.SampleBundle(t)
	bundle.Schema.Relations = append(bundle.Schema.Relations, "worn_by")
	bundle.Timeline.Channels.Relation = "worn_by"
	w := gameworld.NewWorld(1)
	w.Content = contenttest.Registry(t, bundle)
	if err := timeline.Install(w); err != nil {
		t.Fatal(err)
	}
	body, err := w.Spawn("template.person.reaper", nil)
	if err != nil {
		t.Fatal(err)
	}
	wornBy, _ := w.Store().Schema().RelationID("worn_by")
	cloak := w.NewIdentified("")
	if err := w.Relate(cloak, wornBy, body); err != nil {
		t.Fatal(err)
	}
	channels := timeline.Channels(w, body)
	if len(channels) != 2 || channels[0].Entity != body || channels[1].Entity != cloak {
		t.Fatalf("channels = %+v, want the body then the cloak it wears and none of its parts", channels)
	}
	if tags := channels[1].Tags; len(tags) != 1 || tags[0] != bundle.Timeline.Channels.Related {
		t.Errorf("cloak tags = %v, want only %q", tags, bundle.Timeline.Channels.Related)
	}
}

func TestAnUndeclaredChannelRelationFailsToLoad(t *testing.T) {
	bundle := contenttest.SampleBundle(t)
	bundle.Timeline.Channels.Relation = "worn_by"
	_, err := content.New(bundle)
	if err == nil || !strings.Contains(err.Error(), "timeline.channels.relation") {
		t.Errorf("error = %v, want one at timeline.channels.relation", err)
	}
}
