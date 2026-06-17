package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  string
		now  string
		want int
	}{
		{"birthday already passed this year", "1990-05-10", "2026-06-13", 36},
		{"birthday is today", "1990-06-13", "2026-06-13", 36},
		{"birthday hasn't happened yet this year", "1990-12-25", "2026-06-13", 35},
		{"born this year", "2026-01-01", "2026-06-13", 0},
		{"leap year edge case", "2000-02-29", "2026-03-01", 26},
	}

	const layout = "2006-01-02"

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dob, err := time.Parse(layout, tt.dob)
			if err != nil {
				t.Fatalf("failed to parse dob: %v", err)
			}
			now, err := time.Parse(layout, tt.now)
			if err != nil {
				t.Fatalf("failed to parse now: %v", err)
			}

			got := CalculateAge(dob, now)
			if got != tt.want {
				t.Errorf("CalculateAge(%s, %s) = %d; want %d", tt.dob, tt.now, got, tt.want)
			}
		})
	}
}