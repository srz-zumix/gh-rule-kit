package branchrulesets

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

var enforcementValues = []string{"active", "evaluate", "disabled", "all"}

// EnforcementValues returns the accepted enforcement filters.
func EnforcementValues() []string {
	return slices.Clone(enforcementValues)
}

// ValidateFlags validates branch filtering before making API requests.
func ValidateFlags(branch string, branchSet bool, enforcement []string, enforcementSet bool) error {
	if !branchSet {
		if enforcementSet {
			return fmt.Errorf("--enforcement requires --branch")
		}
		return nil
	}
	if err := validateBranch(branch); err != nil {
		return fmt.Errorf("invalid --branch %q: %w", branch, err)
	}
	if enforcementSet && len(enforcement) == 0 {
		return fmt.Errorf("--enforcement requires at least one value")
	}
	seen := make(map[string]bool, len(enforcement))
	for _, value := range enforcement {
		if !slices.Contains(enforcementValues, value) {
			return fmt.Errorf("invalid enforcement %q; valid values: %s", value, strings.Join(enforcementValues, ", "))
		}
		if seen[value] {
			return fmt.Errorf("duplicate enforcement %q", value)
		}
		seen[value] = true
	}
	if seen["all"] && len(enforcement) != 1 {
		return fmt.Errorf("enforcement %q cannot be combined with other values", "all")
	}
	return nil
}

func validateBranch(branch string) error {
	if branch == "" || !utf8.ValidString(branch) {
		return fmt.Errorf("branch name must be nonempty and valid UTF-8")
	}
	if strings.HasPrefix(branch, "/") || strings.HasSuffix(branch, "/") ||
		strings.HasSuffix(branch, ".") || strings.Contains(branch, "//") ||
		strings.Contains(branch, "..") || strings.Contains(branch, "@{") {
		return fmt.Errorf("branch name is not a valid Git ref")
	}
	for _, part := range strings.Split(branch, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return fmt.Errorf("branch path component %q is not a valid Git ref", part)
		}
	}
	for _, r := range branch {
		if r <= ' ' || r == 0x7f || strings.ContainsRune(`~^:?*[\`, r) {
			return fmt.Errorf("branch name contains invalid character %q", r)
		}
	}
	return nil
}

func includesEnforcement(values []string, value string) bool {
	if len(values) == 0 {
		return value == "active"
	}
	return slices.Contains(values, "all") || slices.Contains(values, value)
}
