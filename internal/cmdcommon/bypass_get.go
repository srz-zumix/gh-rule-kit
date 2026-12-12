package cmdcommon

import (
	"fmt"
	"strconv"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// NewBypassGetCmd returns a get push-rule-bypass-request command for a repository scope.
func NewBypassGetCmd(s *RepoScope) *cobra.Command {
	var exporter cmdutil.Exporter

	cmd := &cobra.Command{
		Use:   "get <bypass-request-number>",
		Short: "Get a repository push rule bypass request",
		Long: fmt.Sprintf(
			"Get detailed information about a request to bypass push rules, including the violated rulesets and reviewer responses, by its number. %s",
			s.NotSpecifiedHint(),
		),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			number, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid bypass request number: %w", err)
			}

			repository, err := s.Parse()
			if err != nil {
				return fmt.Errorf("error parsing %s: %w", s.Noun(), err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("failed to create GitHub client: %w", err)
			}

			request, err := gh.GetRepositoryPushRuleBypassRequest(cmd.Context(), client, repository, number)
			if err != nil {
				return fmt.Errorf("failed to get %s push rule bypass request: %w", s.Noun(), err)
			}

			renderer := render.NewRenderer(render.RendererOptions{Exporter: exporter})
			return renderer.RenderPushRuleBypassRequestDetail(request)
		},
	}
	s.AddTargetFlag(cmd)
	cmdutil.AddFormatFlags(cmd, &exporter)
	return cmd
}
