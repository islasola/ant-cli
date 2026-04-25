package researchcmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/anthropics/ant-search/internal/api"
	"github.com/anthropics/ant-search/internal/auth"
	"github.com/anthropics/ant-search/internal/output"
)

var (
	researchModel  string
	researchEngine string
	researchJSON   bool
	researchStream bool
)

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "research \"topic\"",
		Short: "Deep research on a topic with citations",
		Long:  "Research a topic using ZhiPu Chat API with web search tool for synthesized answers with citations.",
		Args:  cobra.ExactArgs(1),
		RunE:  runResearch,
	}

	cmd.Flags().StringVar(&researchModel, "model", "glm-4-flash", "GLM model for synthesis")
	cmd.Flags().StringVar(&researchEngine, "engine", "search_pro", "Search engine for web_search tool")
	cmd.Flags().BoolVar(&researchJSON, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&researchStream, "stream", false, "Stream the response")

	return cmd
}

func runResearch(cmd *cobra.Command, args []string) error {
	topic := args[0]

	apiKey, err := auth.GetAPIKey()
	if err != nil {
		return fmt.Errorf("research requires an API key: %w", err)
	}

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
			return err
		}
		fmt.Println()
		return printResult(&output.ResearchResult{
			Topic:  topic,
			Answer: answer,
			Source: "zhipu",
		})
	}

	resp, err := client.Chat(chatReq)
	if err != nil {
		return err
	}

	if len(resp.Choices) == 0 {
		return fmt.Errorf("no response from model")
	}

	return printResult(&output.ResearchResult{
		Topic:  topic,
		Answer: resp.Choices[0].Message.Content,
		Source: "zhipu",
	})
}

func printResult(result *output.ResearchResult) error {
	if researchJSON {
		return output.PrintJSON(result)
	}
	output.PrintResearchText(result)
	return nil
}
