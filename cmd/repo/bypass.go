package repo

import (
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-rule-kit/cmd/repo/bypass"
)

// NewBypassCmd returns a new cobra.Command for repository push rule bypass request commands
func NewBypassCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bypass",
		Short: "Manage repository push rule bypass requests",
		Long:  `Commands to view repository push rule bypass requests`,
	}

	cmd.AddCommand(bypass.NewGetCmd())
	cmd.AddCommand(bypass.NewListCmd())

	return cmd
}
