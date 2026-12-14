package cmdcommon

import (
	"context"
	"fmt"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// BypassListScope is a Scope that can list push rule bypass requests.
// Each scope registers its own extra filter flags and calls its own API.
type BypassListScope interface {
	Scope
	// AddBypassListFilterFlags registers scope-specific filter flags.
	AddBypassListFilterFlags(cmd *cobra.Command, opts *gh.ListPushRuleBypassRequestsOptions)
	// ListPushRuleBypassRequests lists push rule bypass requests for the resolved target.
	ListPushRuleBypassRequests(ctx context.Context, g *gh.GitHubClient, r repository.Repository, opts *gh.ListPushRuleBypassRequestsOptions) ([]*gh.PushRuleBypassRequest, error)
}

func (s *RepoScope) AddBypassListFilterFlags(_ *cobra.Command, _ *gh.ListPushRuleBypassRequestsOptions) {
}
func (s *RepoScope) ListPushRuleBypassRequests(ctx context.Context, g *gh.GitHubClient, r repository.Repository, opts *gh.ListPushRuleBypassRequestsOptions) ([]*gh.PushRuleBypassRequest, error) {
	return gh.ListRepositoryPushRuleBypassRequests(ctx, g, r, opts)
}

func (s *OrgScope) AddBypassListFilterFlags(cmd *cobra.Command, opts *gh.ListPushRuleBypassRequestsOptions) {
	cmd.Flags().StringVar(&opts.RepositoryName, "repository-name", "", "Filter by repository name")
}
func (s *OrgScope) ListPushRuleBypassRequests(ctx context.Context, g *gh.GitHubClient, r repository.Repository, opts *gh.ListPushRuleBypassRequestsOptions) ([]*gh.PushRuleBypassRequest, error) {
	return gh.ListOrgPushRuleBypassRequests(ctx, g, r, opts)
}

func (s *EnterpriseScope) AddBypassListFilterFlags(cmd *cobra.Command, opts *gh.ListPushRuleBypassRequestsOptions) {
	cmd.Flags().StringVar(&opts.OrganizationName, "organization-name", "", "Filter by organization name")
}
func (s *EnterpriseScope) ListPushRuleBypassRequests(ctx context.Context, g *gh.GitHubClient, r repository.Repository, opts *gh.ListPushRuleBypassRequestsOptions) ([]*gh.PushRuleBypassRequest, error) {
	return gh.ListEnterprisePushRuleBypassRequests(ctx, g, r, opts)
}

// NewBypassListCmd returns a list push-rule-bypass-requests command for the given scope.
func NewBypassListCmd(s BypassListScope) *cobra.Command {
	var exporter cmdutil.Exporter
	opts := &gh.ListPushRuleBypassRequestsOptions{}

	cmd := &cobra.Command{
		Use:   "list",
		Short: fmt.Sprintf("List %s push rule bypass requests", s.Noun()),
		Long: fmt.Sprintf(
			"List requests made by users to bypass push rules (delegated bypass of push rulesets) for %s. %s "+
				"Results can be filtered by reviewer, requester, time period and request status. "+
				"When --time-period is omitted, the API returns requests from the past day.",
			s.NounWithArticle(), s.NotSpecifiedHint(),
		),
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repository, err := s.Parse()
			if err != nil {
				return fmt.Errorf("error parsing %s: %w", s.Noun(), err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("failed to create GitHub client: %w", err)
			}

			requests, err := s.ListPushRuleBypassRequests(cmd.Context(), client, repository, opts)
			if err != nil {
				return fmt.Errorf("failed to list %s push rule bypass requests: %w", s.Noun(), err)
			}

			renderer := render.NewRenderer(render.RendererOptions{Exporter: exporter})
			return renderer.RenderPushRuleBypassRequests(requests, nil)
		},
	}
	s.AddTargetFlag(cmd)
	s.AddBypassListFilterFlags(cmd, opts)
	cmd.Flags().StringVar(&opts.Reviewer, "reviewer", "", "Filter by the handle of the user who reviewed the bypass request")
	cmd.Flags().StringVar(&opts.Requester, "requester", "", "Filter by the handle of the user who requested the bypass")
	cmdutil.StringEnumFlag(cmd, &opts.TimePeriod, "time-period", "", "", gh.BypassRequestTimePeriodList, "Filter by time period (API default: day)")
	cmdutil.StringEnumFlag(cmd, &opts.RequestStatus, "status", "", "", gh.BypassRequestStatusList, "Filter by request status (API default: all)")
	cmdutil.AddFormatFlags(cmd, &exporter)
	return cmd
}
