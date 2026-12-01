package timeline_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// calendar is a 12-tick day of three phases.
var calendar = registry.Calendar{Phases: []registry.Phase{
	{ID: "phase.test.dawn", Ticks: 3},
	{ID: "phase.test.day", Ticks: 5},
	{ID: "phase.test.night", Ticks: 4},
}}

var channels = registry.ChannelsDef{Relation: "part_of", Agent: "body", Related: "part", GrantPrefix: "grant:"}

// world is a host for the timeline: agents are ready when their own channel is free.
type world struct {
	time *timeline.Timeline
	// partOf is the channel relation in the world's schema.
	partOf registry.RelationID
	agents map[kernel.UID]bool
	parts  map[kernel.UID][]kernel.UID
	slots  map[kernel.UID]string
	grants map[kernel.UID][]string
}

func newWorld() *world {
	w := &world{
		time: timeline.New(), agents: map[kernel.UID]bool{}, parts: map[kernel.UID][]kernel.UID{},
		slots: map[kernel.UID]string{}, grants: map[kernel.UID][]string{},
	}
	w.time.Attach(w, w)
	schema, err := registry.DeclaredSchema(registry.SchemaDef{Relations: []string{"worn_by", channels.Relation}})
	if err != nil {
		panic(err)
	}
	w.partOf, _ = schema.RelationID(channels.Relation)
	if err := w.time.SetContent(calendar, channels, schema); err != nil {
		panic(err)
	}
	return w
}

func (w *world) IsAgent(id kernel.UID) bool { return w.agents[id] }

func (w *world) ReadyTick(id kernel.UID) timeline.Tick { return w.time.BusyUntil(id) }

func (w *world) Sources(target kernel.UID, relation registry.RelationID) []kernel.UID {
	if relation != w.partOf {
		return nil
	}
	return w.parts[target]
}

func (w *world) Tags(id kernel.UID) []string {
	if slot, ok := w.slots[id]; ok {
		return []string{slot}
	}
	return nil
}

func (w *world) Grants(id kernel.UID) []string { return w.grants[id] }

func (w *world) add(ids ...kernel.UID) {
	for _, id := range ids {
		w.agents[id] = true
		w.time.Schedule(id)
	}
}

func own(id kernel.UID) timeline.Channel { return timeline.Channel{ID: id, Owner: id} }

func TestAdvanceCrossesEachBoundaryInOrder(t *testing.T) {
	type crossing struct {
		at      timeline.Tick
		cadence timeline.Cadence
		day     int
		phase   int
	}
	run := func(steps []timeline.Tick) ([]crossing, timeline.Tick) {
		w := newWorld()
		var got []crossing
		for _, ticks := range steps {
			err := w.time.Advance(ticks, func(b timeline.Boundary) error {
				if w.time.Now() != b.At {
					t.Errorf("Now = %d while crossing %d", w.time.Now(), b.At)
				}
				got = append(got, crossing{b.At, b.Cadence, b.Day, b.Phase})
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		return got, w.time.Now()
	}
	want := []crossing{
		{3, timeline.EachPhase, 1, 1},
		{8, timeline.EachPhase, 1, 2},
		{12, timeline.EachPhase, 2, 0},
		{12, timeline.EachDay, 2, 0},
	}
	whole, now := run([]timeline.Tick{13})
	if !reflect.DeepEqual(whole, want) || now != 13 {
		t.Errorf("advancing 13 at once crossed %v, now %d; want %v, now 13", whole, now, want)
	}
	stepped, now := run(slices.Repeat([]timeline.Tick{1}, 13))
	if !reflect.DeepEqual(stepped, want) || now != 13 {
		t.Errorf("advancing a tick at a time crossed %v, now %d; want %v", stepped, now, want)
	}
	if err := newWorld().time.Advance(-1, nil); err == nil {
		t.Error("advancing by a negative number of ticks should fail")
	}
}

func TestCalendarPlacesTicks(t *testing.T) {
	cal := timeline.NewCalendar(calendar)
	for _, tc := range []struct {
		at      timeline.Tick
		day     int
		phase   int
		inPhase timeline.Tick
		next    timeline.Tick
	}{
		{0, 1, 0, 0, 3},
		{2, 1, 0, 2, 3},
		{3, 1, 1, 0, 8},
		{11, 1, 2, 3, 12},
		{12, 2, 0, 0, 15},
	} {
		if day, phase, in, next := cal.Day(
			tc.at,
		), cal.Phase(
			tc.at,
		), cal.TickInPhase(
			tc.at,
		), cal.NextPhase(
			tc.at,
		); day != tc.day || phase != tc.phase || in != tc.inPhase ||
			next != tc.next {
			t.Errorf("tick %d: day %d phase %d in %d next %d; want %+v", tc.at, day, phase, in, next, tc)
		}
	}
}

func TestChannelsFollowTheDeclaration(t *testing.T) {
	w := newWorld()
	w.parts[1] = []kernel.UID{2, 3}
	w.slots[2], w.slots[3] = "arm", "leg"
	w.grants[2] = []string{"action", "targeting"}
	w.add(1)
	want := []timeline.Channel{
		{ID: 1, Owner: 1, Tags: []string{"body"}},
		{ID: 2, Owner: 1, Tags: []string{"part", "arm", "grant:action", "grant:targeting"}},
		{ID: 3, Owner: 1, Tags: []string{"part", "leg"}},
	}
	if got := w.time.Channels(1); !reflect.DeepEqual(got, want) {
		t.Errorf("channels = %+v, want %+v", got, want)
	}
}

func TestBusyTimeAndLocks(t *testing.T) {
	w := newWorld()
	w.add(1)
	if err := w.time.Occupy(own(1), 4); err != nil {
		t.Fatal(err)
	}
	if err := w.time.Occupy(own(1), 1); err == nil {
		t.Error("occupying a busy channel should fail")
	}
	if err := w.time.Extend(own(1), 0, false); err == nil {
		t.Error("extending by no ticks should fail")
	}
	if err := w.time.Extend(own(1), 2, true); err != nil || !w.time.Locked(1) || w.time.BusyUntil(1) != 6 {
		t.Errorf("after a lock: locked %v, busy until %d, err %v; want locked until 6",
			w.time.Locked(1), w.time.BusyUntil(1), err)
	}
	if err := w.time.Extend(own(1), 1, false); err != nil || !w.time.Locked(1) {
		t.Errorf("an active lock should survive Extend (err %v)", err)
	}
	w.time.Release(own(1))
	if !w.time.Free(1) || w.time.Locked(1) {
		t.Error("a released channel should be free and unlocked")
	}
}

func TestNextLandsFirstThenBySeqThenReadyByUID(t *testing.T) {
	w := newWorld()
	w.add(3, 1, 2)
	for _, actor := range []kernel.UID{1, 2, 3} {
		if err := w.time.Occupy(own(actor), 5); err != nil {
			t.Fatal(err)
		}
	}
	late, err := w.time.Start(timeline.Pending{Kind: "test", Actor: 2, Lands: 5})
	if err != nil {
		t.Fatal(err)
	}
	early, err := w.time.Start(timeline.Pending{Kind: "test", Actor: 1, Lands: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.time.Start(timeline.Pending{Kind: "test", Lands: 0}); err == nil {
		t.Error("an action that lands now should be refused")
	}
	var got []string
	for {
		due, ok := w.time.Next()
		if !ok {
			break
		}
		if due.At != 5 {
			t.Errorf("step at %d, want 5", due.At)
		}
		if due.Landing != 0 {
			got = append(got, "land", string(rune('0'+due.Landing)))
			w.time.Remove(due.Landing)
			continue
		}
		got = append(got, "ready", string(rune('0'+due.Ready[0])))
	}
	want := []string{"land", "1", "land", "2", "ready", "1", "ready", "2", "ready", "3"}
	if !slices.Equal(got, want) {
		t.Errorf("steps = %v, want %v", got, want)
	}
	if late != 1 || early != 2 {
		t.Errorf("pending IDs = %d, %d; want the sequence 1, 2", late, early)
	}
}

func TestAStaleEntryIsRequeuedAtItsNewTick(t *testing.T) {
	w := newWorld()
	w.add(1, 2)
	if err := w.time.Occupy(own(1), 3); err != nil {
		t.Fatal(err)
	}
	if err := w.time.Occupy(own(2), 5); err != nil {
		t.Fatal(err)
	}
	w.time.Release(own(2))
	if due, _ := w.time.Next(); due.At != 0 || due.Ready[0] != 2 {
		t.Errorf("first ready = %+v, want agent 2 at tick 0", due)
	}
	w.time.Park(1)
	if due, ok := w.time.Next(); ok {
		t.Errorf("a parked agent was ready: %+v", due)
	}
	w.time.Unpark(1)
	if due, _ := w.time.Next(); due.At != 3 || due.Ready[0] != 1 {
		t.Errorf("after unparking: %+v, want agent 1 at tick 3", due)
	}
}

func TestASavedTimelineLoadsAsItWas(t *testing.T) {
	w := newWorld()
	w.add(1, 2)
	if err := w.time.Extend(own(1), 4, true); err != nil {
		t.Fatal(err)
	}
	if _, err := w.time.Start(timeline.Pending{Kind: "test", Actor: 2, Target: 1, Lands: 6}); err != nil {
		t.Fatal(err)
	}
	w.time.Park(2)
	if err := w.time.Advance(2, func(timeline.Boundary) error { return nil }); err != nil {
		t.Fatal(err)
	}
	exists := func(kernel.UID) bool { return true }
	saved := w.time.Export(exists)
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	var decoded timeline.Saved
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	loaded := newWorld()
	loaded.agents[1], loaded.agents[2] = true, true
	if err := loaded.time.Import(decoded); err != nil {
		t.Fatal(err)
	}
	if again := loaded.time.Export(exists); !reflect.DeepEqual(again, saved) {
		t.Errorf("loaded timeline saves as %+v, want %+v", again, saved)
	}
	if !loaded.time.Locked(1) || !loaded.time.Parked(2) || loaded.time.Now() != 2 {
		t.Error("the lock, the parking or the time was lost")
	}
	if id, err := loaded.time.Start(timeline.Pending{Kind: "test", Lands: 9}); err != nil || id != 2 {
		t.Errorf("new pending ID = %d (err %v), want 2, after the saved one", id, err)
	}
}
