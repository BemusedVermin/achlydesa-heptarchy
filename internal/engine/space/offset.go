package space

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// FromOffsetOddR converts a column and row of an odd-r offset layout (pointy-top rows, the odd ones
// shifted right by half a hex) to a hex. Authored map rows use this layout, one character per cell.
func FromOffsetOddR(col, row int) kernel.Hex { return kernel.FromOffsetOddR(col, row) }

// ToOffsetOddR converts a hex to its column and row in the layout of [FromOffsetOddR].
func ToOffsetOddR(h kernel.Hex) (col, row int) { return kernel.ToOffsetOddR(h) }
