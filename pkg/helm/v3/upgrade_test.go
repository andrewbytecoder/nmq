package v3

import (
	"testing"

	"github.com/andrewbytecoder/nmq/pkg/helm"
	"helm.sh/helm/v3/pkg/action"
)

func TestInstallOptionsIncludeCRDsForClientOnlyRendering(t *testing.T) {
	for _, tt := range []struct {
		name     string
		opts     helm.UpgradeOptions
		included bool
	}{
		{name: "client-only render", opts: helm.UpgradeOptions{ClientOnly: true}, included: true},
		{name: "skip CRDs", opts: helm.UpgradeOptions{ClientOnly: true, SkipCRDs: true}, included: false},
		{name: "server-side Helm install", opts: helm.UpgradeOptions{}, included: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			install := action.NewInstall(&action.Configuration{})
			installOptions(tt.opts).configure(install, "test")
			if install.IncludeCRDs != tt.included {
				t.Fatalf("IncludeCRDs = %v, want %v", install.IncludeCRDs, tt.included)
			}
		})
	}
}
