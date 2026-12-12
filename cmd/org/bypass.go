package org

import (
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-rule-kit/cmd/org/bypass"
)

// NewBypassCmd returns a new cobra.Command for organization push rule bypass request commands
func NewBypassCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bypass",
		Short: "Manage organization push rule bypass requests",
		Long:  `Commands to view push rule bypass requests within an organization`,
	}

	cmd.AddCommand(bypass.NewListCmd())

	return cmd
}
