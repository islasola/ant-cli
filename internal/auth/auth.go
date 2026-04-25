package auth

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/anthropics/ant-search/internal/config"
	"golang.org/x/term"
)

func NewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication",
	}
}

func NewLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Store your ZhiPu API key",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print("Enter your ZhiPu API key: ")
			bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Println()
			if err != nil {
				return fmt.Errorf("reading API key: %w", err)
			}

			apiKey := strings.TrimSpace(string(bytePassword))
			if apiKey == "" {
				return fmt.Errorf("API key cannot be empty")
			}

			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cfg.APIKey = apiKey

			if err := config.Save(cfg); err != nil {
				return err
			}

			fmt.Println("API key saved to ~/.ant/config.json")
			return nil
		},
	}
}

func GetAPIKey() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	if cfg.APIKey != "" {
		return cfg.APIKey, nil
	}

	if envKey := os.Getenv("ZAI_API_KEY"); envKey != "" {
		return envKey, nil
	}

	return "", fmt.Errorf("no API key found. Run 'ant auth login' or set ZAI_API_KEY")
}
