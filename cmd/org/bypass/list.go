package bypass

import (
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-rule-kit/internal/cmdcommon"
)

// NewListCmd returns a new cobra.Command for listing organization push rule bypass requests.
func NewListCmd() *cobra.Command {
	return cmdcommon.NewBypassListCmd(cmdcommon.NewOrgScope())
}
