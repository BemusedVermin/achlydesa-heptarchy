// Package gameworld owns the game's world: the kernel's handle plus the Ark world, the store of
// declared state, the engine timeline and its systems, the command and view registries, spawning,
// the space that holds the cells, and the content. It builds, populates, regenerates and unloads the
// cells from a gen source. Each entity is a UID in the store linked to an Ark entity that holds the
// components rules still write. Each part leaves for its engine component as that component
// arrives. Foundation layer.
package gameworld
