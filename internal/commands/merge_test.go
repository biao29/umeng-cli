package commands

import (
	"testing"

	"github.com/aspect-build/umeng-cli/internal/output"
)

func TestNormalizeProductName(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"句读_iPhone", "句读"},
		{"句读_Android", "句读"},
		{"句读_iphone", "句读"},
		{"句读_android", "句读"},
		{"句读早晚安", "句读早晚安"},
		{"格言日历", "格言日历"},
		{"冷知识酱_iPhone", "冷知识酱"},
	}
	for _, tt := range tests {
		if got := normalizeProductName(tt.input); got != tt.want {
			t.Errorf("normalizeProductName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFmtRetention(t *testing.T) {
	tests := []struct {
		rate    float64
		hasData bool
		want    string
	}{
		{45.2, true, "45.20%"},
		{0, true, "0%"},
		{0, false, "-"},
		{19.34, true, "19.34%"},
	}
	for _, tt := range tests {
		if got := fmtRetention(tt.rate, tt.hasData); got != tt.want {
			t.Errorf("fmtRetention(%f, %v) = %q, want %q", tt.rate, tt.hasData, got, tt.want)
		}
	}
}

func TestAggregateGroup_Single(t *testing.T) {
	g := &productGroup{
		name: "句读",
		platforms: []platformStats{
			{dau: 100, newUsers: 10, launches: 200, totalUsers: 5000, retDay1: 20.0, retDay7: 8.0, retNewUser: 50, hasRet: true},
		},
	}
	dau, newU, launches, total, d1, d7 := aggregateGroup(g)
	if dau != 100 {
		t.Errorf("dau = %d, want 100", dau)
	}
	if newU != 10 {
		t.Errorf("newUsers = %d, want 10", newU)
	}
	if launches != 200 {
		t.Errorf("launches = %d, want 200", launches)
	}
	if total != 5000 {
		t.Errorf("totalUsers = %d, want 5000", total)
	}
	if d1 != output.FormatPercent(20.0) {
		t.Errorf("day1 = %q, want 20.00%%", d1)
	}
	if d7 != output.FormatPercent(8.0) {
		t.Errorf("day7 = %q, want 8.00%%", d7)
	}
}

func TestAggregateGroup_MultiPlatform(t *testing.T) {
	g := &productGroup{
		name: "句读",
		platforms: []platformStats{
			{dau: 9899, newUsers: 538, launches: 20941, totalUsers: 10000000, retDay1: 19.34, retDay7: 6.38, retNewUser: 522, hasRet: true},
			{dau: 5335, newUsers: 251, launches: 13268, totalUsers: 5000000, retDay1: 20.48, retDay7: 7.51, retNewUser: 400, hasRet: true},
		},
	}
	dau, newU, launches, total, d1, d7 := aggregateGroup(g)
	if dau != 15234 {
		t.Errorf("dau = %d, want 15234", dau)
	}
	if newU != 789 {
		t.Errorf("newUsers = %d, want 789", newU)
	}
	if launches != 34209 {
		t.Errorf("launches = %d, want 34209", launches)
	}
	if total != 15000000 {
		t.Errorf("totalUsers = %d, want 15000000", total)
	}
	if d1 == "-" || d7 == "-" {
		t.Errorf("weighted retention should not be '-': d1=%s d7=%s", d1, d7)
	}
}

func TestAggregateGroup_NoRetention(t *testing.T) {
	g := &productGroup{
		name: "test",
		platforms: []platformStats{
			{dau: 10, newUsers: 1, hasRet: false},
		},
	}
	_, _, _, _, d1, d7 := aggregateGroup(g)
	if d1 != "-" || d7 != "-" {
		t.Errorf("no retention data should show '-': d1=%s d7=%s", d1, d7)
	}
}
