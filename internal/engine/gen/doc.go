// Package gen is the generation pipeline: a pure function of the seed, the epoch and the content to
// chunks and the bodies that start in them. [NewSource] builds the fixed [World] of places,
// settlements and landmarks, lays a kept [Pocket] over it, and runs the geography's named stages on
// each chunk from the seed, the epoch and the chunk key alone. It owns no state: it reads content and
// the space it is given, and returns values for the world's one writer to apply.
package gen
