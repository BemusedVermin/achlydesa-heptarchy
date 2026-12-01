// Package rules runs the behavior content writes in Starlark: rule modules are compiled and frozen
// once per content, and each rule runs against a [Host] with the engine vocabulary as its only way
// to read or change the world.
package rules
