package cli

import (
	"github.com/axelrui/castalia/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func newMCPCmd() *cobra.Command {
	var at string
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve the context to an agent over MCP (stdio)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := openPackage()
			if err != nil {
				return err
			}
			srv := mcpserver.New(mcpserver.WorkTreeLoader(p, at), p.Root)
			return srv.Run(cmd.Context(), &mcp.StdioTransport{})
		},
	}
	cmd.Flags().StringVar(&at, "at", "", "serve this released tag (e.g. v1.0.0) instead of the work tree")
	return cmd
}
