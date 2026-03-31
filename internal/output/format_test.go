package output

import "testing"

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{100, "100"},
		{1234, "1,234"},
		{1234567, "1,234,567"},
		{-1234, "-1,234"},
	}
	for _, tt := range tests {
		if got := FormatNumber(tt.input); got != tt.want {
			t.Errorf("FormatNumber(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatPercent(t *testing.T) {
	tests := []struct {
		input float64
		want  string
	}{
		{0, "0%"},
		{45.2, "45.20%"},
		{100, "100.00%"},
	}
	for _, tt := range tests {
		if got := FormatPercent(tt.input); got != tt.want {
			t.Errorf("FormatPercent(%f) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatRetentionRates(t *testing.T) {
	rates := []float64{45.2, 38.1, 0, 28.7}
	result := FormatRetentionRates(rates, 7)
	if result[0] != "45.20%" {
		t.Errorf("rates[0] = %q", result[0])
	}
	if result[2] != "-" {
		t.Errorf("zero rate should be '-', got %q", result[2])
	}
	if result[6] != "-" {
		t.Errorf("missing rate should be '-', got %q", result[6])
	}
}

func TestPlatformLabel(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"iphone", "iPhone"},
		{"android", "Android"},
		{"mini_wechat", "小程序"},
		{"other", "other"},
	}
	for _, tt := range tests {
		if got := PlatformLabel(tt.input); got != tt.want {
			t.Errorf("PlatformLabel(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
