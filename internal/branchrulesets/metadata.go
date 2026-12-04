package branchrulesets

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/google/go-github/v93/github"
)

func sourceOf(ruleset *github.RepositoryRuleset) source {
	s := source{name: ruleset.Source}
	if ruleset.SourceType != nil {
		s.kind = *ruleset.SourceType
	}
	return s
}

func (s *source) merge(other source) error {
	if s.name != "" && other.name != "" && !strings.EqualFold(s.name, other.name) {
		return fmt.Errorf("sources %q and %q differ", s.name, other.name)
	}
	if s.kind != "" && other.kind != "" && s.kind != other.kind {
		return fmt.Errorf("source types %q and %q differ", s.kind, other.kind)
	}
	if s.name == "" {
		s.name = other.name
	}
	if s.kind == "" {
		s.kind = other.kind
	}
	return nil
}

func (s source) validate() error {
	if s.name == "" {
		return fmt.Errorf("ruleset source is missing")
	}
	switch s.kind {
	case github.RulesetSourceTypeRepository:
		owner, name, ok := strings.Cut(s.name, "/")
		if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
			return fmt.Errorf("repository ruleset source %q is invalid", s.name)
		}
	case github.RulesetSourceTypeOrganization, github.RulesetSourceTypeEnterprise:
	default:
		return fmt.Errorf("ruleset source type %q is missing or unsupported", s.kind)
	}
	return nil
}

func (s source) ownedBy(repo repository.Repository) bool {
	return s.kind == github.RulesetSourceTypeRepository && strings.EqualFold(s.name, repoName(repo))
}

func mergeSummary(dst, src *github.RepositoryRuleset) error {
	if dst.Target != nil && src.Target != nil && *dst.Target != *src.Target {
		return fmt.Errorf("targets %q and %q differ", *dst.Target, *src.Target)
	}
	if dst.Enforcement != "" && src.Enforcement != "" && dst.Enforcement != src.Enforcement {
		return fmt.Errorf("enforcements %q and %q differ", dst.Enforcement, src.Enforcement)
	}
	s := sourceOf(dst)
	if err := s.merge(sourceOf(src)); err != nil {
		return err
	}
	if dst.Name == "" {
		dst.Name = src.Name
	}
	if dst.Target == nil {
		dst.Target = src.Target
	}
	if dst.Enforcement == "" {
		dst.Enforcement = src.Enforcement
	}
	if dst.Source == "" {
		dst.Source = src.Source
	}
	if dst.SourceType == nil {
		dst.SourceType = src.SourceType
	}
	return nil
}

func (c *candidate) mergeDetail(ruleset *github.RepositoryRuleset) error {
	if err := c.source.merge(sourceOf(ruleset)); err != nil {
		return err
	}
	if err := c.source.validate(); err != nil {
		return err
	}
	if c.summary == nil {
		copy := *ruleset
		copy.Rules = nil
		copy.Conditions = nil
		copy.BypassActors = nil
		c.summary = &copy
	}
	if err := mergeSummary(c.summary, ruleset); err != nil {
		return fmt.Errorf("ruleset detail conflicts with summary: %w", err)
	}
	if err := mergeSummary(ruleset, c.summary); err != nil {
		return fmt.Errorf("ruleset summary conflicts with detail: %w", err)
	}
	if ruleset.Target == nil {
		return fmt.Errorf("ruleset target is missing")
	}
	if ruleset.Name == "" {
		return fmt.Errorf("ruleset name is missing")
	}
	for _, r := range []*github.RepositoryRuleset{c.summary, ruleset} {
		r.Source = c.source.name
		r.SourceType = github.Ptr(c.source.kind)
	}
	return nil
}

func parseConditions(raw json.RawMessage, target github.RulesetTarget, scopeConfirmed, needsRef bool) (*github.RepositoryRulesetRefConditionParameters, error) {
	if isNull(raw) {
		if needsRef {
			return nil, fmt.Errorf("ruleset ref conditions are missing")
		}
		return nil, nil
	}
	var conditions map[string]json.RawMessage
	if err := json.Unmarshal(raw, &conditions); err != nil {
		return nil, fmt.Errorf("decode ruleset conditions: %w", err)
	}
	if conditions == nil {
		return nil, fmt.Errorf("ruleset conditions are not an object")
	}
	for name, value := range conditions {
		if isNull(value) {
			continue
		}
		switch name {
		case "ref_name":
			if target == github.RulesetTargetPush {
				return nil, fmt.Errorf("push ruleset has unsupported ref conditions")
			}
		case "repository_id", "repository_name", "repository_property", "organization_id", "organization_name", "organization_property":
			if !scopeConfirmed {
				return nil, fmt.Errorf("cannot verify %q conditions for a ruleset without confirmed applicability", name)
			}
		default:
			return nil, fmt.Errorf("unsupported ruleset condition %q", name)
		}
	}
	if !needsRef {
		return nil, nil
	}
	refRaw := conditions["ref_name"]
	if isNull(refRaw) {
		return nil, fmt.Errorf("ruleset ref conditions are missing")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(refRaw, &fields); err != nil {
		return nil, fmt.Errorf("decode ruleset ref conditions: %w", err)
	}
	for name := range fields {
		if name != "include" && name != "exclude" {
			return nil, fmt.Errorf("unsupported ref condition %q", name)
		}
	}
	ref := &github.RepositoryRulesetRefConditionParameters{}
	for name, destination := range map[string]*[]string{"include": &ref.Include, "exclude": &ref.Exclude} {
		value := fields[name]
		if isNull(value) {
			return nil, fmt.Errorf("ruleset ref condition %q is missing", name)
		}
		if err := json.Unmarshal(value, destination); err != nil || *destination == nil {
			if err != nil {
				return nil, fmt.Errorf("decode ruleset ref condition %q: %w", name, err)
			}
			return nil, fmt.Errorf("ruleset ref condition %q is not an array", name)
		}
	}
	return ref, nil
}

func needsDefaultBranch(ref *github.RepositoryRulesetRefConditionParameters) bool {
	return slices.Contains(ref.Include, "~DEFAULT_BRANCH") || slices.Contains(ref.Exclude, "~DEFAULT_BRANCH")
}
