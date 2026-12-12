package versionmng

import "testing"

func TestCompareVersion(t *testing.T) {
	testCases := []struct {
		name       string
		newVersion string
		oldVersion string
		expected   CompareResult
	}{
		{
			name:       "same version returns no change",
			newVersion: "3.5.15_V0.0.00.008",
			oldVersion: "3.5.15_v0.0.00.008",
			expected:   NoChange,
		},
		{
			name:       "main version upgrade wins before sub version",
			newVersion: "4.2.5_V0.0.00.014",
			oldVersion: "3.5.15_V9.9.9.999",
			expected:   Upgradeable,
		},
		{
			name:       "sub version upgrade after equal main version",
			newVersion: "3.5.15_V0.0.00.009",
			oldVersion: "3.5.15_V0.0.00.008",
			expected:   Upgradeable,
		},
		{
			name:       "version downgrade returns rollbackable",
			newVersion: "V1.0.00.039",
			oldVersion: "V1.0.00.040",
			expected:   Rollbackable,
		},
		{
			name:       "more dot segments means greater when prefix equal",
			newVersion: "7.0.12.000.00.56",
			oldVersion: "7.0.12.000.00",
			expected:   Upgradeable,
		},
		{
			name:       "fewer dot segments means smaller when prefix equal",
			newVersion: "7.0.12.000",
			oldVersion: "7.0.12.000.00.56",
			expected:   Rollbackable,
		},
		{
			name:       "numeric comparison ignores leading zero differences",
			newVersion: "V1.0.00.040",
			oldVersion: "1.0.0.40",
			expected:   NoChange,
		},
		{
			name:       "underscore extra section is greater after equal prefix",
			newVersion: "1.0_0.0.1",
			oldVersion: "1.0",
			expected:   Upgradeable,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := CompareVersion(tc.newVersion, tc.oldVersion)
			if err != nil {
				t.Fatalf("CompareVersion returned error: %v", err)
			}

			if actual != tc.expected {
				t.Fatalf("CompareVersion(%q, %q) = %v, want %v", tc.newVersion, tc.oldVersion, actual, tc.expected)
			}
		})
	}
}

func TestCompareVersionInvalidInput(t *testing.T) {
	_, err := CompareVersion("", "1.0.0")
	if err == nil {
		t.Fatal("expected error for empty new version")
	}

	_, err = CompareVersion("1.0.0_", "1.0.0")
	if err == nil {
		t.Fatal("expected error for trailing underscore")
	}
}
