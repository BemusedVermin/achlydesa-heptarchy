package main

import (
	"fmt"
	"os"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/rules"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: vocabdoc <path>")
		os.Exit(2)
	}
	if err := os.WriteFile(os.Args[1], []byte(rules.Reference()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
