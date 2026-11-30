package kernel

import (
	geom "github.com/gravitton/geometry"
	hex "github.com/gravitton/hexagon"
)

// FromOffsetOddR converts a column and row of an odd-r offset layout (pointy-top rows, the odd ones
// shifted right by half a hex) to a hex. Authored map rows use this layout, one character per cell.
func FromOffsetOddR(col, row int) Hex {
	h := hex.OffsetOddR.From(geom.Pt(col, row))
	return Hex{Q: h.Q, R: h.R}
}

// ToOffsetOddR converts a hex to its column and row in the layout of [FromOffsetOddR].
func ToOffsetOddR(h Hex) (col, row int) {
	p := hex.OffsetOddR.To(hex.Hex{Q: h.Q, R: h.R})
	return p.X, p.Y
}

// Distance is the number of hex steps between two hexes, ignoring depth.
func Distance(a, b Hex) int {
	return hex.Pt(a.Q, a.R).DistanceTo(hex.Pt(b.Q, b.R))
}
