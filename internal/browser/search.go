package browser

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/anthropics/ant-search/internal/output"
)

var (
	titleRegex   = regexp.MustCompile(`<a[^>]*class="result__a"[^>]*>(.*?)</a>`)
	snippetRegex = regexp.MustCompile(`<a[^>]*class="result__snippet"[^>]*>(.*?)</a>`)
	linkRegex    = regexp.MustCompile(`href="(//duckduckgo.com/l/.*?)"`)
	htmlTagRegex = regexp.MustCompile(`<[^>]+>`)
)

func Search(query string, maxResults int) ([]output.ResultItem, error) {
	var allResults []output.ResultItem

	results, err := searchDuckDuckGo(query, maxResults)
	if err == nil {
		allResults = append(allResults, results...)
	}

	if len(allResults) >= maxResults {
		return allResults[:maxResults], nil
	}

	bingResults, err := searchBing(query, maxResults-len(allResults))
	if err == nil {
		allResults = append(allResults, bingResults...)
	}

	if len(allResults) == 0 {
		return nil, fmt.Errorf("no results found from any search engine")
	}

	if len(allResults) > maxResults {
		allResults = allResults[:maxResults]
	}

	return allResults, nil
}

func searchDuckDuckGo(query string, maxResults int) ([]output.ResultItem, error) {
	u := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("duckduckgo request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("duckduckgo returned status %d", resp.StatusCode)
	}

	body := make([]byte, 1024*1024)
	n, _ := resp.Body.Read(body)
	body = body[:n]
	html := string(body)

	return parseDDGResults(html, maxResults), nil
}

func parseDDGResults(html string, max int) []output.ResultItem {
	titleMatches := titleRegex.FindAllStringSubmatch(html, -1)
	snippetMatches := snippetRegex.FindAllStringSubmatch(html, -1)
	linkMatches := linkRegex.FindAllStringSubmatch(html, -1)

	limit := max
	if len(titleMatches) < limit {
		limit = len(titleMatches)
	}

	var results []output.ResultItem
	for i := 0; i < limit; i++ {
		title := stripHTMLTags(titleMatches[i][1])
		snippet := ""
		if i < len(snippetMatches) {
			snippet = stripHTMLTags(snippetMatches[i][1])
		}
		link := ""
		if i < len(linkMatches) {
			rawLink := linkMatches[i][1]
			if parsed, err := url.Parse(rawLink); err == nil {
				if actual := parsed.Query().Get("uddg"); actual != "" {
					link = actual
				}
			}
		}
		if link == "" {
			continue
		}

		results = append(results, output.ResultItem{
			Title:   strings.TrimSpace(title),
			URL:     link,
			Content: strings.TrimSpace(snippet),
			Media:   "DuckDuckGo",
		})
	}
	return results
}

func searchBing(query string, maxResults int) ([]output.ResultItem, error) {
	u := fmt.Sprintf("https://www.bing.com/search?q=%s&count=%d", url.QueryEscape(query), maxResults)

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("bing request failed: %w", err)
	}
	defer resp.Body.Close()

	body := make([]byte, 2*1024*1024)
	n, _ := resp.Body.Read(body)
	html := string(body[:n])

	return parseBingResults(html, maxResults), nil
}

func parseBingResults(html string, max int) []output.ResultItem {
	bingTitleRegex := regexp.MustCompile(`<li class="b_algo"><h2><a href="([^"]+)"[^>]*>(.*?)</a>`)
	bingSnippetRegex := regexp.MustCompile(`<div class="b_caption"><p>(.*?)</p>`)

	titles := bingTitleRegex.FindAllStringSubmatch(html, -1)
	snippets := bingSnippetRegex.FindAllStringSubmatch(html, -1)

	limit := max
	if len(titles) < limit {
		limit = len(titles)
	}

	var results []output.ResultItem
	for i := 0; i < limit; i++ {
		title := stripHTMLTags(titles[i][2])
		link := titles[i][1]
		snippet := ""
		if i < len(snippets) {
			snippet = stripHTMLTags(snippets[i][1])
		}

		results = append(results, output.ResultItem{
			Title:   strings.TrimSpace(title),
			URL:     link,
			Content: strings.TrimSpace(snippet),
			Media:   "Bing",
		})
	}
	return results
}

func stripHTMLTags(s string) string {
	return htmlTagRegex.ReplaceAllString(s, "")
}
