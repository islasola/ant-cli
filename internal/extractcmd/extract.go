package extractcmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/anthropics/ant-search/internal/api"
	"github.com/anthropics/ant-search/internal/auth"
	"github.com/anthropics/ant-search/internal/browser"
	"github.com/anthropics/ant-search/internal/output"
)

var (
	extractFormat   string
	extractTimeout  int
	retainImages    bool
	extractJSON     bool
	extractFallback bool
)

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "extract \"url\"",
		Short: "Extract content from a URL",
		Long:  "Extract page content using ZhiPu Reader API with automatic headless browser fallback.",
		Args:  cobra.ExactArgs(1),
		RunE:  runExtract,
	}

	cmd.Flags().StringVar(&extractFormat, "format", "markdown", "Output format: markdown, text")
	cmd.Flags().IntVar(&extractTimeout, "timeout", 20, "Request timeout in seconds")
	cmd.Flags().BoolVar(&retainImages, "retain-images", false, "Retain images in output")
	cmd.Flags().BoolVar(&extractJSON, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&extractFallback, "fallback", true, "Enable headless browser fallback")

	return cmd
}

func runExtract(cmd *cobra.Command, args []string) error {
	url := args[0]

	apiKey, keyErr := auth.GetAPIKey()
	if keyErr == nil && apiKey != "" {
		result, err := extractAPI(apiKey, url)
		if err == nil {
			return printResult(result)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "API extraction failed: %v\n", err)
		if !extractFallback {
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Falling back to browser extraction...\n")
	}

	if !extractFallback {
		return fmt.Errorf("no API key available. Run 'ant auth login' or use --fallback")
	}

	return extractBrowser(url)
}

func extractAPI(apiKey, url string) (*output.ExtractResult, error) {
	client := api.NewClient(apiKey)

	req := &api.ReaderRequest{
		URL:          url,
		Timeout:      extractTimeout,
		ReturnFormat: extractFormat,
		RetainImages: retainImages,
	}

	resp, err := client.Read(req)
	if err != nil {
		return nil, err
	}

	return &output.ExtractResult{
		URL:     url,
		Title:   resp.Title,
		Content: resp.Content,
		Source:  "zhipu",
		Links:   output.ParseLinks(resp.Content),
	}, nil
}

func extractBrowser(url string) error {
	result, err := browser.Extract(url, extractFormat)
	if err != nil {
		return fmt.Errorf("browser extraction failed: %w", err)
	}
	return printResult(result)
}

func printResult(result *output.ExtractResult) error {
	if extractJSON {
		return output.PrintJSON(result)
	}
	output.PrintExtractText(result)
	return nil
}
