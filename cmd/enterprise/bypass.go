package enterprise

import (
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-rule-kit/cmd/enterprise/bypass"
)

// NewBypassCmd returns a new cobra.Command for enterprise push rule bypass request commands
func NewBypassCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bypass",
		Short: "Manage enterprise push rule bypass requests",
		Long:  `Commands to view push rule bypass requests within an enterprise`,
	}

	cmd.AddCommand(bypass.NewListCmd())

	return cmd
}
