package dateutil

import (
	"testing"
	"time"
)

func TestParse_EmptyDefault(t *testing.T) {
	got, err := Parse("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Yesterday()
	if got != want {
		t.Errorf("Parse(\"\") = %q, want %q", got, want)
	}
}

func TestParse_Today(t *testing.T) {
	got, err := Parse("today")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != Today() {
		t.Errorf("Parse(\"today\") = %q, want %q", got, Today())
	}
}

func TestParse_Yesterday(t *testing.T) {
	got, err := Parse("yesterday")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != Yesterday() {
		t.Errorf("Parse(\"yesterday\") = %q, want %q", got, Yesterday())
	}
}

func TestParse_RelativeDays(t *testing.T) {
	got, err := Parse("-7d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Now().AddDate(0, 0, -7).Format(DateFormat)
	if got != want {
		t.Errorf("Parse(\"-7d\") = %q, want %q", got, want)
	}
}

func TestParse_AbsoluteDate(t *testing.T) {
	got, err := Parse("2024-01-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2024-01-15" {
		t.Errorf("Parse(\"2024-01-15\") = %q", got)
	}
}

func TestParse_Invalid(t *testing.T) {
	_, err := Parse("not-a-date")
	if err == nil {
		t.Error("expected error for invalid date")
	}
}

func TestDefaultRange(t *testing.T) {
	start, end := DefaultRange(7)
	if start == "" || end == "" {
		t.Error("DefaultRange should return non-empty dates")
	}
	s, _ := time.Parse(DateFormat, start)
	e, _ := time.Parse(DateFormat, end)
	days := int(e.Sub(s).Hours() / 24)
	if days != 6 {
		t.Errorf("DefaultRange(7) spans %d days, want 6", days)
	}
}

func TestRetentionDate(t *testing.T) {
	got := RetentionDate()
	want := time.Now().AddDate(0, 0, -8).Format(DateFormat)
	if got != want {
		t.Errorf("RetentionDate() = %q, want %q", got, want)
	}
}
