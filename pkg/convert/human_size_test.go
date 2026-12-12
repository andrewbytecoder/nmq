package convert

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name string
		size int64
		want string
	}{
		// B (byte) 范围
		{name: "zero byte", size: 0, want: "0B"},
		{name: "positive bytes", size: 500, want: "500B"},
		{name: "one byte less than 1KB", size: 1023, want: "1023B"},

		// KB 范围
		{name: "exactly 1KB", size: 1024, want: "1.0KB"},
		{name: "half KB", size: 1536, want: "1.5KB"},
		{name: "one byte less than 1MB", size: 1048575, want: "1024.0KB"},

		// MB 范围
		{name: "exactly 1MB", size: 1048576, want: "1.0MB"},
		{name: "half MB", size: 1572864, want: "1.5MB"},
		{name: "one byte less than 1GB", size: 1073741823, want: "1024.0MB"},
		{name: "typical file size", size: 256 * 1048576, want: "256.0MB"},

		// GB 范围
		{name: "exactly 1GB", size: 1073741824, want: "1.0GB"},
		{name: "half GB", size: 1610612736, want: "1.5GB"},
		{name: "one byte less than 1TB", size: 1099511627775, want: "1024.0GB"},
		{name: "typical disk size", size: 500 * 1073741824, want: "500.0GB"},

		// TB 范围
		{name: "exactly 1TB", size: 1099511627776, want: "1.0TB"},
		{name: "half TB", size: 1649267441664, want: "1.5TB"},
		{name: "large TB", size: 10 * 1099511627776, want: "10.0TB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatBytes(tt.size)
			if got != tt.want {
				t.Errorf("FormatBytes(%d) = %q, want %q", tt.size, got, tt.want)
			}
		})
	}
}

// TestFormatBytes_Negative 测试负数的边界情况
func TestFormatBytes_Negative(t *testing.T) {
	// 负数值仍按绝对值风格处理，验证行为一致性
	tests := []struct {
		name string
		size int64
		want string
	}{
		{name: "negative bytes", size: -500, want: "-500B"},
		{name: "negative KB", size: -2048, want: "-2.0KB"},
		{name: "negative MB", size: -1048576, want: "-1.0MB"},
		{name: "negative GB", size: -1073741824, want: "-1.0GB"},
		{name: "negative TB", size: -1099511627776, want: "-1.0TB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatBytes(tt.size)
			if got != tt.want {
				t.Errorf("FormatBytes(%d) = %q, want %q", tt.size, got, tt.want)
			}
		})
	}
}
