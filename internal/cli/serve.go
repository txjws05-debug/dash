package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/chun/mem/internal/mcp"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start MCP server on stdio for Claude Code integration",
		Long: `Start the mem MCP server on stdio. This is designed to be called
by Claude Code as a subprocess.

Configure Claude Code by adding to ~/.claude/settings.json:

  {
    "mcpServers": {
      "mem": {
        "command": "mem",
        "args": ["serve"]
      }
    }
  }`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}
			defer s.Close()

			fmt.Fprintln(cmd.ErrOrStderr(), "[mcp] mem MCP server starting on stdio")
			server := mcp.NewServer(s)
			return server.Run()
		},
	}
}
