package config

import "testing"

func TestNormalizeDBType(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr bool
	}{
		{name: "default", want: DBTypePostgreSQL},
		{name: "postgresql", value: "postgresql", want: DBTypePostgreSQL},
		{name: "highgo normalized", value: " HighGo ", want: DBTypeHighGo},
		{name: "other", value: "other", want: DBTypeOther},
		{name: "unsupported", value: "mysql", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizeDBType(test.value)
			if test.wantErr {
				if err == nil {
					t.Fatalf("NormalizeDBType(%q) error = nil", test.value)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeDBType(%q) error = %v", test.value, err)
			}
			if got != test.want {
				t.Fatalf("NormalizeDBType(%q) = %q, want %q", test.value, got, test.want)
			}
		})
	}
}

func TestHostUsesKubernetesRuntime(t *testing.T) {
	if !IsKubernetesRuntimeEnv(RuntimeEnvHost.String()) {
		t.Fatal("host must use Kubernetes runtime behavior")
	}
	if IsKubernetesRuntimeEnv(RuntimeEnvDocker.String()) {
		t.Fatal("docker must remain minimal runtime")
	}
}
