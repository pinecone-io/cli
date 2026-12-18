package login

import (
	"github.com/pinecone-io/cli/internal/pkg/cli/command/auth"
	"github.com/pinecone-io/cli/internal/pkg/utils/help"
	"github.com/pinecone-io/cli/internal/pkg/utils/login"
	"github.com/spf13/cobra"
)

func NewLoginCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Pinecone via user login in a web browser. This command is an alias for 'pc auth login'.",
		Long:  "This command is an alias for 'pc auth login'.\n\n" + auth.LoginLong,
		Example: help.Examples(`
			# Interactive login (opens a browser)
			pc login

			# Agentic login — first call returns a pending URL
			pc login --json

			# Agentic login — second call (or any command) completes the flow
			pc login --json
		`),
		GroupID: help.GROUP_AUTH.ID,
		Run: func(cmd *cobra.Command, args []string) {
			login.Run(cmd.Context(), login.Options{Json: jsonOutput})
		},
	}

	cmd.Flags().BoolVarP(&jsonOutput, "json", "j", false, "emit JSON output")

	return cmd
}
