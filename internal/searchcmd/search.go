package searchcmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/anthropics/ant-search/internal/api"
	"github.com/anthropics/ant-search/internal/auth"
	"github.com/anthropics/ant-search/internal/browser"
	"github.com/anthropics/ant-search/internal/output"
)

var (
	engine      string
	count       int
	intent      bool
	domain      string
	recency     string
	contentSize string
	searchJSON  bool
	fallback    bool
)

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search \"query\"",
		Short: "Search the web",
		Long:  "Search the web using ZhiPu API with automatic headless browser fallback.",
		Args:  cobra.ExactArgs(1),
		RunE:  runSearch,
	}

	cmd.Flags().StringVar(&engine, "engine", "search_std", "Search engine: search_std, search_pro, search_pro_sogou, search_pro_quark")
	cmd.Flags().IntVar(&count, "count", 10, "Number of results (1-50)")
	cmd.Flags().BoolVar(&intent, "intent", false, "Enable search intent recognition")
	cmd.Flags().StringVar(&domain, "domain", "", "Whitelist domain filter")
	cmd.Flags().StringVar(&recency, "recency", "noLimit", "Time filter: oneDay, oneWeek, oneMonth, oneYear, noLimit")
	cmd.Flags().StringVar(&contentSize, "content-size", "medium", "Content size: medium, high")
	cmd.Flags().BoolVar(&searchJSON, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&fallback, "fallback", true, "Enable headless browser fallback")

	return cmd
}

func runSearch(cmd *cobra.Command, args []string) error {
	query := args[0]

	apiKey, keyErr := auth.GetAPIKey()
	if keyErr == nil && apiKey != "" {
		result, err := searchAPI(apiKey, query)
		if err == nil {
			return printResult(result)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "API search failed: %v\n", err)
		if !fallback {
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Falling back to browser search...\n")
	}

	if !fallback {
		return fmt.Errorf("no API key available. Run 'ant auth login' or use --fallback")
	}

	return searchBrowser(query)
}

func searchAPI(apiKey, query string) (*output.SearchResult, error) {
	client := api.NewClient(apiKey)

	req := &api.SearchRequest{
		SearchQuery:         query,
		SearchEngine:        engine,
		SearchIntent:        intent,
		Count:               count,
		SearchDomainFilter:  domain,
		SearchRecencyFilter: recency,
		ContentSize:         contentSize,
	}

	resp, err := client.Search(req)
	if err != nil {
		return nil, err
	}

	result := &output.SearchResult{
		Query:  query,
		Source: "zhipu",
	}
	for _, item := range resp.SearchResult {
		result.Results = append(result.Results, output.ResultItem{
			Title:       item.Title,
			URL:         item.Link,
			Content:     item.Content,
			Media:       item.Media,
			PublishDate: item.PublishDate,
		})
	}

	return result, nil
}

func searchBrowser(query string) error {
	results, err := browser.Search(query, count)
	if err != nil {
		return fmt.Errorf("browser search failed: %w", err)
	}

	result := &output.SearchResult{
		Query:   query,
		Source:  "browser",
		Results: results,
	}

	return printResult(result)
}

func printResult(result *output.SearchResult) error {
	if searchJSON {
		return output.PrintJSON(result)
	}
	output.PrintSearchText(result)
	return nil
}
