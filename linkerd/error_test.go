package linkerd

import (
	stderrors "errors"
	"strings"
	"testing"

	meshkiterrors "github.com/layer5io/meshkit/errors"
)

func TestAdapterErrorsHaveProbableCauseAndRemediation(t *testing.T) {
	sample := stderrors.New("sample error")
	tests := []struct {
		name string
		err  error
	}{
		{name: "ErrInstallLinkerd", err: ErrInstallLinkerd(sample)},
		{name: "ErrMeshConfig", err: ErrMeshConfig(sample)},
		{name: "ErrFetchManifest", err: ErrFetchManifest(sample, "sample")},
		{name: "ErrDownloadBinary", err: ErrDownloadBinary(sample)},
		{name: "ErrInstallBinary", err: ErrInstallBinary(sample)},
		{name: "ErrClientConfig", err: ErrClientConfig(sample)},
		{name: "ErrClientSet", err: ErrClientSet(sample)},
		{name: "ErrSampleApp", err: ErrSampleApp(sample)},
		{name: "ErrCustomOperation", err: ErrCustomOperation(sample)},
		{name: "ErrParseLinkerdCoreComponent", err: ErrParseLinkerdCoreComponent(sample)},
		{name: "ErrInvalidOAMComponentType", err: ErrInvalidOAMComponentType("sample")},
		{name: "ErrLinkerdCoreComponentFail", err: ErrLinkerdCoreComponentFail(sample)},
		{name: "ErrProcessOAM", err: ErrProcessOAM(sample)},
		{name: "ErrApplyHelmChart", err: ErrApplyHelmChart(sample)},
		{name: "ErrAddonFromHelm", err: ErrAddonFromHelm(sample)},
		{name: "ErrAnnotatingNamespace", err: ErrAnnotatingNamespace(sample)},
		{name: "ErrOpInvalid", err: ErrOpInvalid},
		{name: "ErrParseOAMComponent", err: ErrParseOAMComponent},
		{name: "ErrParseOAMConfig", err: ErrParseOAMConfig},
		{name: "ErrNilClient", err: ErrNilClient},
		{name: "ErrInvalidVersionForMeshInstallation", err: ErrInvalidVersionForMeshInstallation},
		{name: "ErrFetchLinkerdVersions", err: ErrFetchLinkerdVersions},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.err
			meshkitErr, ok := err.(*meshkiterrors.Error)
			if !ok {
				t.Fatalf("expected *meshkiterrors.Error, got %T", err)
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

func TestErrInstallLinkerdExplainsHelmFallback(t *testing.T) {
	meshkitErr, ok := ErrInstallLinkerd(stderrors.New("uninstall: Release not loaded: linkerd2: release: not found")).(*meshkiterrors.Error)
	if !ok {
		t.Fatalf("expected *meshkiterrors.Error, got %T", ErrInstallLinkerd(stderrors.New("sample")))
	}
	if meshkitErr.Code != ErrInstallLinkerdCode {
		t.Errorf("expected code %s, got %s", ErrInstallLinkerdCode, meshkitErr.Code)
	}
	probableCause := strings.Join(meshkitErr.ProbableCause, " ")
	if !strings.Contains(probableCause, "no Helm release exists") {
		t.Errorf("expected probable cause to mention the missing Helm release, got %q", probableCause)
	}
	remediation := strings.Join(meshkitErr.SuggestedRemediation, " ")
	if !strings.Contains(remediation, "No action is needed if the fallback") {
		t.Errorf("expected remediation to mention the fallback, got %q", remediation)
	}
}
