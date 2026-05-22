package researchcmd

import (
	"fmt"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/islasola/ant-cli/internal/api"
	"github.com/islasola/ant-cli/internal/auth"
	"github.com/islasola/ant-cli/internal/browser"
	"github.com/islasola/ant-cli/internal/output"
)

var (
	researchModel    string
	researchEngine   string
	researchJSON     bool
	researchStream   bool
	researchFallback bool
	researchDepth    int
)

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "research \"topic\"",
		Short: "Deep research on a topic with citations",
		Long:  "Research a topic using ZhiPu Chat API with web search tool for synthesized answers with citations. Falls back to browser search + extraction when no API key is available.",
		Args:  cobra.ExactArgs(1),
		RunE:  runResearch,
	}

	cmd.Flags().StringVar(&researchModel, "model", "glm-4-flash", "GLM model for synthesis")
	cmd.Flags().StringVar(&researchEngine, "engine", "search_pro", "Search engine for web_search tool")
	cmd.Flags().BoolVar(&researchJSON, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&researchStream, "stream", false, "Stream the response")
	cmd.Flags().BoolVar(&researchFallback, "fallback", true, "Enable browser fallback when no API key")
	cmd.Flags().IntVar(&researchDepth, "depth", 3, "Number of pages to extract in fallback mode (1-5)")

	return cmd
}

func runResearch(cmd *cobra.Command, args []string) error {
	topic := args[0]

	apiKey, keyErr := auth.GetAPIKey()
	if keyErr == nil && apiKey != "" {
		result, err := researchAPI(apiKey, topic)
		if err == nil {
			return printResult(result)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "API research failed: %v\n", err)
		if !researchFallback {
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Falling back to browser research...\n")
	}

	if !researchFallback {
		return fmt.Errorf("no API key available. Run 'ant auth login' or use --fallback")
	}

	return researchBrowser(topic)
}

func researchAPI(apiKey, topic string) (*output.ResearchResult, error) {
	client := api.NewClient(apiKey)

	prompt := fmt.Sprintf(
		"Research the following topic thoroughly and provide a comprehensive answer with citations. "+
			"Include specific facts, dates, and sources. Topic: %s\n\n"+
			"Format your answer with clear sections and cite sources inline using [1], [2] etc.",
		topic,
	)

	wsTool := api.WebSearchTool{}
	wsTool.Type = "web_search"
	wsTool.WebSearch.Enable = "True"
	wsTool.WebSearch.SearchEngine = researchEngine
	wsTool.WebSearch.SearchResult = "True"

	chatReq := &api.ChatRequest{
		Model: researchModel,
		Messages: []api.ChatMessage{
			{Role: "user", Content: prompt},
		},
		Tools:  []any{wsTool},
		Stream: researchStream,
	}

	if researchStream {
		out, errs := client.ChatStream(chatReq)
		answer, err := api.StreamToString(out, errs)
		if err != nil {
			return nil, err
		}
		fmt.Println()
		return &output.ResearchResult{
			Topic:  topic,
			Answer: answer,
			Source: "zhipu",
		}, nil
	}

	resp, err := client.Chat(chatReq)
	if err != nil {
		return nil, err
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from model")
	}

	return &output.ResearchResult{
		Topic:  topic,
		Answer: resp.Choices[0].Message.Content,
		Source: "zhipu",
	}, nil
}

type extractResult struct {
	index   int
	result  *output.ExtractResult
	err     error
	snippet string
}

func researchBrowser(topic string) error {
	searchResults, err := browser.Search(topic, 5)
	if err != nil {
		return fmt.Errorf("browser search failed: %w", err)
	}

	depth := researchDepth
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}
	if depth > len(searchResults) {
		depth = len(searchResults)
	}

	extracts := make([]extractResult, depth)
	var wg sync.WaitGroup

	for i := 0; i < depth; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			result := searchResults[idx]
			extracts[idx] = extractResult{
				index:   idx,
				snippet: result.Content,
			}

			if result.URL == "" {
				extracts[idx].err = fmt.Errorf("no URL available")
				return
			}

			extracted, err := browser.Extract(result.URL, "markdown")
			if err != nil {
				extracts[idx].err = err
				return
			}

			extracts[idx].result = extracted
		}(i)
	}

	wg.Wait()

	var answerParts []string
	answerParts = append(answerParts, fmt.Sprintf("# Research: %s\n", topic))
	answerParts = append(answerParts, "*Browser fallback mode — content compiled from multiple sources*\n")

	var resultItems []output.ResultItem

	for i, ext := range extracts {
		result := searchResults[i]

		if ext.result != nil && ext.result.Content != "" {
			content := ext.result.Content
			if len(content) > 2000 {
				content = content[:2000] + "\n\n..."
			}
			answerParts = append(answerParts, fmt.Sprintf("\n## [%d] %s\n\n%s\n", i+1, result.Title, content))
			resultItems = append(resultItems, output.ResultItem{
				Title:   result.Title,
				URL:     result.URL,
				Content: ext.result.Content,
				Media:   result.Media,
			})
		} else {
			answerParts = append(answerParts, fmt.Sprintf("\n## [%d] %s\n\n%s\n", i+1, result.Title, result.Content))
			resultItems = append(resultItems, result)
		}
	}

	return printResult(&output.ResearchResult{
		Topic:   topic,
		Answer:  strings.Join(answerParts, "\n"),
		Source:  "browser",
		Results: resultItems,
	})
}

func printResult(result *output.ResearchResult) error {
	if researchJSON {
		return output.PrintJSON(result)
	}
	output.PrintResearchText(result)
	return nil
}
