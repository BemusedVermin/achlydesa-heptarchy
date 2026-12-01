package gen_test

import (
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
)

func TestEngineStagesNeedTheirLimitsFromContent(t *testing.T) {
	tests := []struct {
		stage, param, want string
		set                float64
	}{
		{gen.JoinStage, "weight_floor", "", -1},
		{gen.JoinStage, "weight_floor", "must be above 0", 0},
		{gen.VerifyStage, "repair_rounds", "", -1},
		{gen.VerifyStage, "repair_rounds", "whole number of at least 1", 0.5},
	}
	stages, err := gen.EngineStages()
	if err != nil {
		t.Fatal(err)
	}
	if err := stages.Validate(sample(t)); err != nil {
		t.Fatalf("the test content's stages: %v", err)
	}
	for _, test := range tests {
		t.Run(test.stage+"."+test.param, func(t *testing.T) {
			bundle := sampleBundle(t)
			geography := bundle.Geographies["geography.deep"]
			for _, stage := range geography.Stages {
				if stage.Stage != test.stage {
					continue
				}
				if test.set < 0 {
					delete(stage.Params, test.param)
				} else {
					stage.Params[test.param] = test.set
				}
			}
			err := stages.Validate(newRegistry(t, bundle))
			want := test.want
			if want == "" {
				want = `missing param "` + test.param + `"`
			}
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("validate = %v, want an error containing %q", err, want)
			}
		})
	}
}
