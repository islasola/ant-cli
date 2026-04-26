package main

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/islasola/ant-cli/internal/auth"
	"github.com/islasola/ant-cli/internal/extractcmd"
	"github.com/islasola/ant-cli/internal/researchcmd"
	"github.com/islasola/ant-cli/internal/searchcmd"
	"github.com/islasola/ant-cli/internal/skillscmd"
)

var version = "0.1.0"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "ant",
		Short:  "Web search and content extraction CLI",
		Long:   "Search the web and extract page content using the ZhiPu API with automatic headless browser fallback.",
		Version: version,
	}

	authCmd := auth.NewCmd()
	authCmd.AddCommand(auth.NewLoginCmd())
	cmd.AddCommand(authCmd)

	cmd.AddCommand(searchcmd.NewCmd())
	cmd.AddCommand(extractcmd.NewCmd())
	cmd.AddCommand(researchcmd.NewCmd())
	cmd.AddCommand(skillscmd.NewCmd())

	return cmd
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
