// Package branchrulesets selects repository rulesets applicable to a branch.
package branchrulesets

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
)

type Options struct {
	Branch         string
	Enforcement    []string
	IncludesParent bool
}

type Results struct {
	Summaries []*github.RepositoryRuleset
	Details   []*github.RepositoryRuleset
}

type source struct {
	name string
	kind github.RulesetSourceType
}

type candidate struct {
	id              int64
	summary         *github.RepositoryRuleset
	repo            repository.Repository
	includesParents bool
	source          source
	active          bool
	listed          bool
}

type detailKey struct {
	owner, name string
	id          int64
	parents     bool
}

type detail struct {
	ruleset    *github.RepositoryRuleset
	rules      []json.RawMessage
	hasRules   bool
	conditions json.RawMessage
}

type collector struct {
	ctx        context.Context
	client     *gh.GitHubClient
	repo       repository.Repository
	options    Options
	candidates []*candidate
	byID       map[int64]*candidate
	details    map[detailKey]*detail
	target     *github.Repository
}

// List combines effective branch rules with locally matched candidate rulesets.
func List(ctx context.Context, client *gh.GitHubClient, repo repository.Repository, options Options) (Results, error) {
	if err := ValidateFlags(options.Branch, true, options.Enforcement, len(options.Enforcement) > 0); err != nil {
		return Results{}, err
	}
	c := &collector{
		ctx:     ctx,
		client:  client,
		repo:    repo,
		options: options,
		byID:    make(map[int64]*candidate),
		details: make(map[detailKey]*detail),
	}
	summaries, err := gh.ListRepositoryRulesets(ctx, client, repo, options.IncludesParent)
	if err != nil {
		return Results{}, fmt.Errorf("list rulesets for %s: %w", repoName(repo), err)
	}
	for _, summary := range summaries {
		if err := c.addSummary(summary, repo, options.IncludesParent, false); err != nil {
			return Results{}, fmt.Errorf("process rulesets for %s: %w", repoName(repo), err)
		}
	}

	if includesEnforcement(options.Enforcement, "active") {
		if err := c.addActiveRules(); err != nil {
			return Results{}, err
		}
	}
	if options.IncludesParent {
		if err := c.addForkRootPushRulesets(); err != nil {
			return Results{}, err
		}
	}

	results := Results{
		Summaries: make([]*github.RepositoryRuleset, 0),
		Details:   make([]*github.RepositoryRuleset, 0),
	}
	for _, entry := range c.candidates {
		summary, details, include, err := c.selectCandidate(entry)
		if err != nil {
			return Results{}, fmt.Errorf("select ruleset %d: %w", entry.id, err)
		}
		if include {
			results.Summaries = append(results.Summaries, summary)
			results.Details = append(results.Details, details)
		}
	}
	return results, nil
}

func (c *collector) addSummary(summary *github.RepositoryRuleset, repo repository.Repository, parents, preferRepo bool) error {
	if summary == nil || summary.ID == nil || *summary.ID <= 0 {
		return fmt.Errorf("listed ruleset has no valid ID")
	}
	id := *summary.ID
	entry, ok := c.byID[id]
	if !ok {
		copy := *summary
		entry = &candidate{id: id, summary: &copy, repo: repo, includesParents: parents, listed: true}
		c.candidates = append(c.candidates, entry)
		c.byID[id] = entry
	} else {
		if entry.summary == nil {
			copy := *summary
			entry.summary = &copy
		} else if err := mergeSummary(entry.summary, summary); err != nil {
			return fmt.Errorf("conflicting summaries for ruleset %d: %w", id, err)
		}
		entry.listed = true
		if preferRepo {
			entry.repo = repo
			entry.includesParents = parents
		}
	}
	return entry.source.merge(sourceOf(summary))
}

func (c *collector) addActiveRules() error {
	rules, err := gh.ListRepositoryBranchRules(c.ctx, c.client, c.repo, c.options.Branch)
	if err != nil {
		return fmt.Errorf("list active rules for branch %q in %s: %w", c.options.Branch, repoName(c.repo), err)
	}
	for _, raw := range rules {
		if raw == nil {
			return fmt.Errorf("active rule for branch %q is null", c.options.Branch)
		}
		var rule struct {
			ID         *int64                   `json:"ruleset_id"`
			Source     string                   `json:"ruleset_source"`
			SourceType github.RulesetSourceType `json:"ruleset_source_type"`
		}
		if err := json.Unmarshal(*raw, &rule); err != nil {
			return fmt.Errorf("decode active rule for branch %q: %w", c.options.Branch, err)
		}
		if rule.ID == nil || *rule.ID <= 0 {
			return fmt.Errorf("active rule for branch %q has no valid ruleset ID", c.options.Branch)
		}
		entry, ok := c.byID[*rule.ID]
		if !ok {
			entry = &candidate{id: *rule.ID, repo: c.repo, includesParents: true}
			c.byID[entry.id] = entry
			c.candidates = append(c.candidates, entry)
		}
		entry.active = true
		if err := entry.source.merge(source{name: rule.Source, kind: rule.SourceType}); err != nil {
			return fmt.Errorf("conflicting source for active ruleset %d: %w", entry.id, err)
		}
	}
	return nil
}

func (c *collector) addForkRootPushRulesets() error {
	root, err := c.forkRoot()
	if err != nil {
		return err
	}
	if sameRepo(root, c.repo) {
		return nil
	}
	summaries, err := gh.ListRepositoryRulesets(c.ctx, c.client, root, true)
	if err != nil {
		return fmt.Errorf("list fork root rulesets for %s: %w", repoName(root), err)
	}
	for _, summary := range summaries {
		if summary == nil || summary.ID == nil || *summary.ID <= 0 {
			return fmt.Errorf("fork root %s has a ruleset without a valid ID", repoName(root))
		}
		target := summary.Target
		if target == nil {
			d, err := c.getDetail(root, *summary.ID, true)
			if err != nil {
				return err
			}
			target = d.ruleset.Target
		}
		if target == nil {
			return fmt.Errorf("fork root ruleset %d has no target", *summary.ID)
		}
		switch *target {
		case github.RulesetTargetPush:
			if err := c.addSummary(summary, root, true, true); err != nil {
				return fmt.Errorf("process fork root ruleset %d: %w", *summary.ID, err)
			}
		case github.RulesetTargetBranch, github.RulesetTargetTag, github.RulesetTargetRepository:
		default:
			return fmt.Errorf("fork root ruleset %d has unsupported target %q", *summary.ID, *target)
		}
	}
	return nil
}

func (c *collector) selectCandidate(entry *candidate) (*github.RepositoryRuleset, *github.RepositoryRuleset, bool, error) {
	if entry.summary != nil {
		if target := entry.summary.Target; target != nil {
			switch *target {
			case github.RulesetTargetBranch, github.RulesetTargetPush:
			case github.RulesetTargetTag, github.RulesetTargetRepository:
				return nil, nil, false, nil
			default:
				return nil, nil, false, fmt.Errorf("unsupported target %q", *target)
			}
		}
		if enforcement := string(entry.summary.Enforcement); enforcement != "" {
			if !validEnforcement(enforcement) {
				return nil, nil, false, fmt.Errorf("unsupported enforcement %q", enforcement)
			}
			if !entry.active && !includesEnforcement(c.options.Enforcement, enforcement) {
				return nil, nil, false, nil
			}
		}
	}
	if !c.options.IncludesParent && entry.source.validate() == nil && !entry.source.ownedBy(c.repo) {
		return nil, nil, false, nil
	}
	d, err := c.getDetail(entry.repo, entry.id, entry.includesParents)
	if err != nil {
		return nil, nil, false, err
	}
	if err := entry.mergeDetail(d.ruleset); err != nil {
		return nil, nil, false, err
	}
	target := *d.ruleset.Target
	if target == github.RulesetTargetTag || target == github.RulesetTargetRepository {
		return nil, nil, false, nil
	}
	if target != github.RulesetTargetBranch && target != github.RulesetTargetPush {
		return nil, nil, false, fmt.Errorf("unsupported target %q", target)
	}
	enforcement := string(d.ruleset.Enforcement)
	if !validEnforcement(enforcement) {
		return nil, nil, false, fmt.Errorf("unsupported enforcement %q", enforcement)
	}
	if entry.active && enforcement != "active" {
		return nil, nil, false, fmt.Errorf("branch API reports an active rule but enforcement is %q", enforcement)
	}
	if !includesEnforcement(c.options.Enforcement, enforcement) {
		return nil, nil, false, nil
	}
	if !c.options.IncludesParent && !entry.source.ownedBy(c.repo) {
		return nil, nil, false, nil
	}
	if !d.hasRules {
		return nil, nil, false, fmt.Errorf("ruleset details are missing the rules array")
	}

	if target == github.RulesetTargetBranch && !entry.active && enforcement == "active" && len(d.rules) != 0 {
		return nil, nil, false, nil
	}
	needsMatch := target == github.RulesetTargetBranch && !entry.active
	ref, err := parseConditions(d.conditions, target, entry.listed || entry.active, needsMatch)
	if err != nil {
		return nil, nil, false, err
	}
	if needsMatch {
		defaultBranch := ""
		if needsDefaultBranch(ref) {
			repo, err := c.targetRepository()
			if err != nil {
				return nil, nil, false, err
			}
			defaultBranch = repo.GetDefaultBranch()
			if defaultBranch == "" {
				return nil, nil, false, fmt.Errorf("repository %s has no default branch", repoName(c.repo))
			}
		}
		matched, err := gh.MatchRulesetBranchRefName(c.options.Branch, defaultBranch, ref)
		if err != nil {
			return nil, nil, false, fmt.Errorf("match branch %q: %w", c.options.Branch, err)
		}
		if !matched {
			return nil, nil, false, nil
		}
	}
	return entry.summary, d.ruleset, true, nil
}

func (c *collector) getDetail(repo repository.Repository, id int64, parents bool) (*detail, error) {
	key := detailKey{strings.ToLower(repo.Owner), strings.ToLower(repo.Name), id, parents}
	if d, ok := c.details[key]; ok {
		return d, nil
	}
	raw, err := gh.GetRepositoryRulesetRaw(c.ctx, c.client, repo, id, parents)
	if err != nil {
		return nil, fmt.Errorf("get ruleset %d in %s: %w", id, repoName(repo), err)
	}
	d, err := decodeDetail(raw)
	if err != nil {
		return nil, fmt.Errorf("decode ruleset %d in %s: %w", id, repoName(repo), err)
	}
	if d.ruleset.ID == nil || *d.ruleset.ID != id {
		return nil, fmt.Errorf("ruleset %d in %s has a missing or mismatched ID", id, repoName(repo))
	}
	c.details[key] = d
	return d, nil
}

func decodeDetail(raw json.RawMessage) (*detail, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, err
	}
	if object == nil {
		return nil, fmt.Errorf("ruleset is not an object")
	}
	d := &detail{conditions: object["conditions"]}
	if rawRules, ok := object["rules"]; ok && !isNull(rawRules) {
		if err := json.Unmarshal(rawRules, &d.rules); err != nil {
			return nil, fmt.Errorf("decode rules array: %w", err)
		}
		if d.rules == nil {
			return nil, fmt.Errorf("rules is not an array")
		}
		for _, rawRule := range d.rules {
			var rule struct {
				Type string `json:"type"`
			}
			if isNull(rawRule) {
				return nil, fmt.Errorf("rules array contains null")
			}
			if err := json.Unmarshal(rawRule, &rule); err != nil {
				return nil, fmt.Errorf("decode rule: %w", err)
			}
			if rule.Type == "" {
				return nil, fmt.Errorf("rule has no type")
			}
		}
		d.hasRules = true
	}
	d.ruleset = &github.RepositoryRuleset{}
	if err := json.Unmarshal(raw, d.ruleset); err != nil {
		return nil, err
	}
	return d, nil
}

func (c *collector) targetRepository() (*github.Repository, error) {
	if c.target != nil {
		return c.target, nil
	}
	repo, err := gh.GetRepository(c.ctx, c.client, c.repo)
	if err != nil {
		return nil, fmt.Errorf("get repository %s: %w", repoName(c.repo), err)
	}
	if repo == nil {
		return nil, fmt.Errorf("repository %s is missing", repoName(c.repo))
	}
	c.target = repo
	return repo, nil
}

func (c *collector) forkRoot() (repository.Repository, error) {
	info, err := c.targetRepository()
	if err != nil {
		return repository.Repository{}, err
	}
	current := c.repo
	seen := map[string]bool{strings.ToLower(repoName(current)): true}
	for {
		if info.Fork == nil {
			return repository.Repository{}, fmt.Errorf("repository %s has no fork status", repoName(current))
		}
		if !*info.Fork {
			return current, nil
		}
		if info.Source != nil {
			root, err := repositoryIdentity(info.Source, c.repo.Host)
			if err != nil {
				return repository.Repository{}, fmt.Errorf("identify fork root of %s: %w", repoName(current), err)
			}
			if seen[strings.ToLower(repoName(root))] {
				return repository.Repository{}, fmt.Errorf("fork root of %s forms a cycle", repoName(current))
			}
			return root, nil
		}
		parent, err := repositoryIdentity(info.Parent, c.repo.Host)
		if err != nil {
			return repository.Repository{}, fmt.Errorf("identify fork parent of %s: %w", repoName(current), err)
		}
		key := strings.ToLower(repoName(parent))
		if seen[key] {
			return repository.Repository{}, fmt.Errorf("fork parents of %s form a cycle", repoName(c.repo))
		}
		seen[key] = true
		info, err = gh.GetRepository(c.ctx, c.client, parent)
		if err != nil {
			return repository.Repository{}, fmt.Errorf("get fork parent %s: %w", repoName(parent), err)
		}
		if info == nil {
			return repository.Repository{}, fmt.Errorf("fork parent %s is missing", repoName(parent))
		}
		current = parent
	}
}

func repositoryIdentity(info *github.Repository, host string) (repository.Repository, error) {
	if info == nil {
		return repository.Repository{}, fmt.Errorf("repository is missing")
	}
	owner, name := "", info.GetName()
	if info.Owner != nil {
		owner = info.Owner.GetLogin()
	}
	if owner == "" || name == "" {
		owner, name, _ = strings.Cut(info.GetFullName(), "/")
	}
	if owner == "" || name == "" || strings.ContainsAny(owner+name, "/\\") {
		return repository.Repository{}, fmt.Errorf("repository owner or name is missing or invalid")
	}
	return repository.Repository{Host: host, Owner: owner, Name: name}, nil
}

func repoName(repo repository.Repository) string {
	return repo.Owner + "/" + repo.Name
}

func sameRepo(a, b repository.Repository) bool {
	return strings.EqualFold(a.Host, b.Host) && strings.EqualFold(repoName(a), repoName(b))
}

func validEnforcement(value string) bool {
	return value == "active" || value == "evaluate" || value == "disabled"
}

func isNull(raw json.RawMessage) bool {
	return len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
