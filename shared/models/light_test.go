package models

import "testing"

func TestLight_Domain(t *testing.T) {
	tests := []struct {
		id   string
		want string
	}{
		{"light.kitchen", "light"},
		{"switch.christmas_light", "switch"},
		{"nodot", ""},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			if got := (Light{EntityID: tt.id}).Domain(); got != tt.want {
				t.Errorf("Domain() for %q = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}
