package cmd

import (
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-rule-kit/cmd/enterprise"
)

// NewEnterpriseCmd returns a new cobra.Command for enterprise commands
func NewEnterpriseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "enterprise",
		Short: "Manage enterprise rule related resources",
		Long:  `Commands to manage enterprise rule related resources`,
	}

	cmd.AddCommand(enterprise.NewBypassCmd())

	return cmd
}

func init() {
	rootCmd.AddCommand(NewEnterpriseCmd())
}
