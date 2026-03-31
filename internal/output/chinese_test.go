package output

import "testing"

func TestDisplayWidth(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"hello", 5},
		{"你好", 4},
		{"hello你好", 9},
		{"", 0},
	}
	for _, tt := range tests {
		if got := DisplayWidth(tt.input); got != tt.want {
			t.Errorf("DisplayWidth(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		maxWidth int
		want     string
	}{
		{"short", 10, "short"},
		{"hello world test", 10, "hello w..."},
		{"你好世界测试", 8, "你好..."},
	}
	for _, tt := range tests {
		got := Truncate(tt.input, tt.maxWidth)
		if DisplayWidth(got) > tt.maxWidth {
			t.Errorf("Truncate(%q, %d) = %q width=%d exceeds max", tt.input, tt.maxWidth, got, DisplayWidth(got))
		}
	}
}

func TestPadRight(t *testing.T) {
	got := PadRight("你好", 8)
	if DisplayWidth(got) != 8 {
		t.Errorf("PadRight width = %d, want 8", DisplayWidth(got))
	}
}
