package harness_test

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/harness"
)

// run plays the config and returns the CSV it wrote.
func run(t *testing.T, cfg harness.RunConfig) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := harness.Run(cfg, &out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestARunWritesARowPerStepAndTheSameSeedsWriteTheSameRows(t *testing.T) {
	cfg := harness.RunConfig{Seeds: 2, SeedStart: 1, Steps: 15, Content: contenttest.Sample(t)}
	got := run(t, cfg)
	if again := run(t, cfg); !bytes.Equal(got, again) {
		t.Fatal("the same seeds wrote different rows")
	}
	rows, err := csv.NewReader(bytes.NewReader(got)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+2*15 || len(rows[0]) != len(harness.Header) {
		t.Errorf("%d rows of %d columns, want a header and 30 rows of %d", len(rows), len(rows[0]), len(harness.Header))
	}
	path := filepath.Join("testdata", "run.golden")
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n")), got) {
		t.Errorf("the run differs from the golden file; run go test ./internal/harness -update\n%s", got)
	}
}
