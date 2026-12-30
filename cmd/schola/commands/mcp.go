package commands

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/veawho/via54ScholaBot/internal/schola"
)

func newMCPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "启动 MCP stdio 服务端（供 AI Agent 直接调用）",
		RunE: func(cmd *cobra.Command, args []string) error {
			orch := schola.NewOrchestrator(nil, nil, nil)
			return schola.ServeMCP(cmd.Context(), os.Stdin, os.Stdout, orch)
		},
	}
}
