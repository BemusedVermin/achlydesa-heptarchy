package agents_test

import (
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
)

func TestHaulersFillTheCisternToItsCapacityAndNoFurther(t *testing.T) {
	const capacity = 7
	fx := newTownFixture(t, "0")
	ecs.NewMap[comp.Inventory](fx.w.ECS).Get(fx.entity(fx.cistern)).Capacity = capacity
	for range 60 {
		if fx.stored() >= capacity {
			break
		}
		fx.wait(50)
	}
	if got := fx.stored(); got != capacity {
		t.Fatalf("cistern holds %d water after hauling, want %d", got, capacity)
	}
	for range 20 {
		fx.wait(50)
		if got := fx.stored(); got > capacity {
			t.Fatalf("cistern holds %d water, over its capacity of %d", got, capacity)
		}
	}
}
