package branchrulesets

import (
	"testing"
)

func TestValidateFlags(t *testing.T) {
	tests := []struct {
		name           string
		branch         string
		branchSet      bool
		enforcement    []string
		enforcementSet bool
		wantError      bool
	}{
		{"omitted", "", false, nil, false, false},
		{"branch", "feature/nested", true, nil, false, false},
		{"unicode and punctuation", "feature/β;name", true, nil, false, false},
		{"branch resembling a full ref", "refs/heads/main", true, nil, false, false},
		{"multiple enforcement values", "main", true, []string{"active", "evaluate"}, true, false},
		{"all", "main", true, []string{"all"}, true, false},
		{"enforcement without branch", "", false, []string{"active"}, true, true},
		{"empty branch", "", true, nil, false, true},
		{"invalid UTF-8", string([]byte{0xff}), true, nil, false, true},
		{"wildcard", "feature/*", true, nil, false, true},
		{"space", "feature/one two", true, nil, false, true},
		{"leading slash", "/main", true, nil, false, true},
		{"trailing slash", "main/", true, nil, false, true},
		{"empty component", "feature//nested", true, nil, false, true},
		{"hidden component", "feature/.hidden", true, nil, false, true},
		{"lock suffix", "feature/name.lock", true, nil, false, true},
		{"trailing dot", "main.", true, nil, false, true},
		{"consecutive dots", "a..b", true, nil, false, true},
		{"reflog expression", "a@{b", true, nil, false, true},
		{"empty enforcement", "main", true, nil, true, true},
		{"empty element", "main", true, []string{"active", ""}, true, true},
		{"unknown enforcement", "main", true, []string{"future"}, true, true},
		{"duplicate enforcement", "main", true, []string{"active", "active"}, true, true},
		{"all with another enforcement", "main", true, []string{"all", "disabled"}, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFlags(tt.branch, tt.branchSet, tt.enforcement, tt.enforcementSet)
			if (err != nil) != tt.wantError {
				t.Fatalf("ValidateFlags() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestIncludesEnforcement(t *testing.T) {
	tests := []struct {
		values []string
		want   map[string]bool
	}{
		{nil, map[string]bool{"active": true, "evaluate": false, "disabled": false}},
		{[]string{"all"}, map[string]bool{"active": true, "evaluate": true, "disabled": true}},
		{[]string{"evaluate", "disabled"}, map[string]bool{"active": false, "evaluate": true, "disabled": true}},
	}
	for _, tt := range tests {
		for value, want := range tt.want {
			if got := includesEnforcement(tt.values, value); got != want {
				t.Errorf("includesEnforcement(%v, %q) = %v, want %v", tt.values, value, got, want)
			}
		}
	}
}
