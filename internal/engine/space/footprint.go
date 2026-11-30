package space

import "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"

// Footprint is what a fixed place shows the generated ground: the cells its author marked as openings, in
// [CompareCells] order.
type Footprint struct {
	Place    kernel.ContentID
	Openings []kernel.Cell
}
