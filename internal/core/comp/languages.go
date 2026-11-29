package comp

import "github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"

// Languages are the languages a body knows, each with a level from 1 up.
type Languages struct {
	Known []LanguageLevel `json:"known"`
}

// LanguageLevel is how well a body knows one language ("language." ID).
type LanguageLevel struct {
	Language api.ContentID `json:"language"`
	Level    int           `json:"level"`
}
