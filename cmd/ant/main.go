package main

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/anthropics/ant-search/internal/auth"
	"github.com/anthropics/ant-search/internal/extractcmd"
	"github.com/anthropics/ant-search/internal/researchcmd"
	"github.com/anthropics/ant-search/internal/searchcmd"
	"github.com/anthropics/ant-search/internal/skillscmd"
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
