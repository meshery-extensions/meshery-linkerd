package config

import (
	stderrors "errors"
	"strings"
	"testing"

	meshkiterrors "github.com/layer5io/meshkit/errors"
)

func TestConfigErrorsHaveProbableCauseAndRemediation(t *testing.T) {
	sample := stderrors.New("sample error")
	tests := []struct {
		name string
		err  error
	}{
		{name: "ErrEmptyConfig", err: ErrEmptyConfig},
		{name: "ErrGetLatestReleases", err: ErrGetLatestReleases(sample)},
		{name: "ErrGetLatestReleaseNames", err: ErrGetLatestReleaseNames(sample)},
		{name: "ErrGetFileNames", err: ErrGetFileNames(sample)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meshkitErr, ok := tt.err.(*meshkiterrors.Error)
			if !ok {
				t.Fatalf("expected *meshkiterrors.Error, got %T", tt.err)
			}
			if len(meshkitErr.ProbableCause) == 0 || strings.TrimSpace(strings.Join(meshkitErr.ProbableCause, "")) == "" {
				t.Errorf("expected probable cause to be populated, got %v", meshkitErr.ProbableCause)
			}
			if len(meshkitErr.SuggestedRemediation) == 0 || strings.TrimSpace(strings.Join(meshkitErr.SuggestedRemediation, "")) == "" {
				t.Errorf("expected suggested remediation to be populated, got %v", meshkitErr.SuggestedRemediation)
			}
		})
	}
}
