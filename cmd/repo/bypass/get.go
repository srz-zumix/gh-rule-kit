package bypass

import (
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-rule-kit/internal/cmdcommon"
)

// NewGetCmd returns a new cobra.Command for getting a repository push rule bypass request.
func NewGetCmd() *cobra.Command {
	return cmdcommon.NewBypassGetCmd(cmdcommon.NewRepoScope())
}
