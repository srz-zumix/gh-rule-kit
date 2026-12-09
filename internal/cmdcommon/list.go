package cmdcommon

import (
	"fmt"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-rule-kit/internal/branchrulesets"
	"github.com/srz-zumix/gh-rule-kit/internal/rulesetdetails"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// NewListCmd returns a list-rulesets command for the given scope.
func NewListCmd(s Scope) *cobra.Command {
	var exporter cmdutil.Exporter
	var rules []string
	var branch string
	var enforcement []string
	var branchOptions branchrulesets.Options
	var repositoryScoped bool

	cmd := &cobra.Command{
		Use:     "list",
		Short:   fmt.Sprintf("List %s rulesets", s.Noun()),
		Long:    fmt.Sprintf("List all rulesets for %s. %s Use --rule to show selected rule settings for each ruleset.", s.NounWithArticle(), s.NotSpecifiedHint()),
		Aliases: []string{"ls"},
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.NoArgs(cmd, args); err != nil {
				return err
			}
			if err := rulesetdetails.ValidateRules(rules, cmd.Flags().Changed("rule")); err != nil {
				return err
			}
			if repositoryScoped {
				branchSet := cmd.Flags().Changed("branch")
				if err := branchrulesets.ValidateFlags(branch, branchSet, enforcement, cmd.Flags().Changed("enforcement")); err != nil {
					return err
				}
				includesParent := s.IncludesParent()
				if branchSet && !cmd.Flags().Changed("includes-parent") {
					includesParent = true
				}
				branchOptions = branchrulesets.Options{Branch: branch, Enforcement: enforcement, IncludesParent: includesParent}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			repository, err := s.Parse()
			if err != nil {
				return fmt.Errorf("error parsing %s: %w", s.Noun(), err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("failed to create GitHub client: %w", err)
			}

			ctx := cmd.Context()
			renderer := render.NewRenderer(render.RendererOptions{Exporter: exporter})
			if repositoryScoped && cmd.Flags().Changed("branch") {
				results, err := branchrulesets.List(ctx, client, repository, branchOptions)
				if err != nil {
					return fmt.Errorf("failed to list repository rulesets for branch %q: %w", branch, err)
				}
				if len(rules) > 0 {
					details, err := rulesetdetails.Select(results.Details, rules)
					if err != nil {
						return fmt.Errorf("failed to select repository ruleset details: %w", err)
					}
					return rulesetdetails.Render(renderer, details)
				}
				return renderer.RenderRepositoryRulesetsDefault(results.Summaries)
			}
			rulesets, err := gh.ListRulesets(ctx, client, repository, s.IncludesParent())
			if err != nil {
				return fmt.Errorf("failed to list %s rulesets: %w", s.Noun(), err)
			}

			if len(rules) > 0 {
				details, err := rulesetdetails.Fetch(ctx, client, repository, rulesets, s.IncludesParent(), rules)
				if err != nil {
					return fmt.Errorf("failed to retrieve %s ruleset details: %w", s.Noun(), err)
				}
				return rulesetdetails.Render(renderer, details)
			}
			return renderer.RenderRepositoryRulesetsDefault(rulesets)
		},
	}
	s.AddTargetFlag(cmd)
	s.AddIncludesParentFlag(cmd)
	if parentFlag := cmd.Flags().Lookup("includes-parent"); parentFlag != nil {
		repositoryScoped = true
		parentFlag.Usage = "Include parent rulesets (default true with --branch)"
		cmd.Long += " Use --branch to list matching branch and push rulesets. Evaluate and disabled rulesets are candidates, not enforced rules."
		cmd.Flags().StringVar(&branch, "branch", "", "List rulesets applying to a branch")
		cmdflags.StringSliceEnumVar(cmd, &enforcement, "enforcement", nil, branchrulesets.EnforcementValues(), "Filter --branch results: active, evaluate, disabled, or all (comma-separated or repeated; default active)")
	}
	cmdflags.StringSliceEnumVar(cmd, &rules, "rule", nil, rulesetdetails.RuleTypes(), "Show details for rule types (comma-separated or repeated)")
	cmdutil.AddFormatFlags(cmd, &exporter)
	return cmd
}
