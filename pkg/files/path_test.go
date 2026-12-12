// path_test.go
package files

import (
	"testing"
)

func TestConstructPath(t *testing.T) {
	tests := []struct {
		name     string
		dir      string
		fileName string
		want     string
	}{
		{
			name:     "basic path construction",
			dir:      "/home/user",
			fileName: "config.yaml",
			want:     "/home/user/config.yaml",
		},
		{
			name:     "relative path",
			dir:      "configs",
			fileName: "app.json",
			want:     "configs/app.json",
		},
		{
			name:     "empty filename",
			dir:      "/root",
			fileName: "",
			want:     "/root",
		},
		{
			name:     "empty dir",
			dir:      "",
			fileName: "file.txt",
			want:     "file.txt",
		},
		{
			name:     "both empty",
			dir:      "./",
			fileName: "test.txt",
			want:     "./test.txt",
		},
		{
			name:     "nested directories",
			dir:      "/etc/nginx/sites",
			fileName: "default.conf",
			want:     "/etc/nginx/sites/default.conf",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ConstructPath(tt.dir, tt.fileName); got != tt.want {
				t.Errorf("ConstructPath() = %v, want %v", got, tt.want)
			}
		})
	}
}
