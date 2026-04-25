package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type SearchResult struct {
	Query   string       `json:"query"`
	Source  string       `json:"source"`
	Results []ResultItem `json:"results"`
}

type ResultItem struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Content     string `json:"content"`
	Media       string `json:"media,omitempty"`
	PublishDate string `json:"publish_date,omitempty"`
}

type ExtractResult struct {
	URL     string   `json:"url"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Source  string   `json:"source"`
	Links   []string `json:"links,omitempty"`
}

type ResearchResult struct {
	Topic   string       `json:"topic"`
	Answer  string       `json:"answer"`
	Source  string       `json:"source"`
	Results []ResultItem `json:"results,omitempty"`
}

func PrintJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func PrintSearchText(result *SearchResult) {
	fmt.Printf("Search: %s (source: %s)\n\n", result.Query, result.Source)
	for i, r := range result.Results {
		fmt.Printf("%d. %s\n", i+1, r.Title)
		fmt.Printf("   %s\n", r.URL)
		if r.Content != "" {
			content := r.Content
			if len(content) > 300 {
				content = content[:300] + "..."
			}
			fmt.Printf("   %s\n", content)
		}
		if r.Media != "" {
			fmt.Printf("   Source: %s", r.Media)
			if r.PublishDate != "" {
				fmt.Printf(" | Date: %s", r.PublishDate)
			}
			fmt.Println()
		}
		fmt.Println()
	}
}

func PrintExtractText(result *ExtractResult) {
	fmt.Printf("# %s\n", result.Title)
	fmt.Printf("URL: %s (source: %s)\n\n", result.URL, result.Source)
	fmt.Println(result.Content)
}

func PrintResearchText(result *ResearchResult) {
	fmt.Printf("Research: %s\n\n", result.Topic)
	fmt.Println(result.Answer)
	if len(result.Results) > 0 {
		fmt.Println("\n--- Sources ---")
		for i, r := range result.Results {
			fmt.Printf("[%d] %s - %s\n", i+1, r.Title, r.URL)
		}
	}
}

func ParseLinks(content string) []string {
	var links []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(content, "\n") {
		for _, part := range strings.Split(line, "](") {
			if idx := strings.Index(part, ")"); idx > 0 {
				link := part[:idx]
				if strings.HasPrefix(link, "http") && !seen[link] {
					seen[link] = true
					links = append(links, link)
				}
			}
		}
	}
	return links
}
