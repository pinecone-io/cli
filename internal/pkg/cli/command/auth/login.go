package auth

import (
	_ "embed"

	"github.com/pinecone-io/cli/internal/pkg/utils/help"
	"github.com/pinecone-io/cli/internal/pkg/utils/login"
	"github.com/spf13/cobra"
)

var (
	LoginLong = help.Long(`
		Log in to the Pinecone CLI using your web browser.

		This is the standard authentication method for interactive use. Logging in
		grants you access to the Admin API (allowing you to manage your
		organizations, projects, and other account-level resources directly
		from the command line), as well as control and data plane operations.

		INTERACTIVE MODE (default)

		Opens a browser to the Pinecone login page and waits for you to complete
		authentication. Once complete, the CLI is automatically configured with a
		default target organization and project.

		You can view your current target with 'pc target --show' or change it at
		any time with 'pc target --org "ORG_NAME" --project "PROJECT_NAME"'.

		AGENTIC / NON-INTERACTIVE MODE (--json / -j, or non-TTY stdout)

		Uses a daemon-backed two-call flow designed for AI agents and scripts:

		First call — starts a background listener and returns immediately:
		  {"status":"pending","url":"<auth-url>","session_id":"<id>"}

		Open the URL in a browser to complete authentication. The background
		listener captures the OAuth callback automatically.

		Second call (or any other command) — completes the flow:
		  {"status":"authenticated","email":"...","org_id":"...","org_name":"...","project_id":"...","project_name":"..."}

		Other outcomes:
		  {"status":"needs_project","email":"...","org_id":"...","org_name":"...","message":"...","next_command":"..."}
		    Authenticated, but the organization has no project. Run next_command.
		  {"status":"error","code":"...","message":"...","org_id":"..."}
		    Any login failure; exits non-zero. code is one of no_org, auth_failed,
		    timeout or login_failed. org_id is only set for no_org.

		These statuses are only emitted by 'pc auth login --json'. Other commands
		that complete a pending login lazily do not print them.

		If the process is interrupted between calls, the background listener keeps
		running. The next invocation detects the pending session and resumes
		automatically. After authentication is complete, the first subsequent
		command also sets the target context automatically, so a separate
		'pc target' call is not required.
	`)
)

func NewLoginCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Pinecone via user login in a web browser",
		Long:  LoginLong,
		Example: help.Examples(`
			# Interactive login (opens a browser)
			pc auth login

			# Agentic login — first call returns a pending URL
			pc auth login --json

			# Agentic login — second call (or any command) completes the flow
			pc auth login --json
		`),
		GroupID: help.GROUP_AUTH.ID,
		Run: func(cmd *cobra.Command, args []string) {
			login.Run(cmd.Context(), login.Options{Json: jsonOutput})
		},
	}

	cmd.Flags().BoolVarP(&jsonOutput, "json", "j", false, "emit JSON output")

	return cmd
}
