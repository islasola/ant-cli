package browser

import (
	"context"
	"fmt"
	"strings"
	"time"

	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/chromedp/chromedp"
	"github.com/anthropics/ant-search/internal/output"
)

func Extract(url string, format string) (*output.ExtractResult, error) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var htmlContent, title string
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body"),
		chromedp.Title(&title),
		chromedp.OuterHTML("body", &htmlContent),
	)
	if err != nil {
		return nil, fmt.Errorf("chromedp navigation failed: %w", err)
	}

	var content string
	if format == "text" {
		content = htmlToText(htmlContent)
	} else {
		content, err = htmlToMarkdown(htmlContent)
		if err != nil {
			return nil, fmt.Errorf("markdown conversion failed: %w", err)
		}
	}

	links := output.ParseLinks(content)

	return &output.ExtractResult{
		URL:     url,
		Title:   title,
		Content: content,
		Source:  "browser",
		Links:   links,
	}, nil
}

func htmlToMarkdown(html string) (string, error) {
	converter := md.NewConverter("", true, nil)
	result, err := converter.ConvertString(html)
	if err != nil {
		return "", err
	}
	return cleanMarkdown(result), nil
}

func htmlToText(html string) string {
	text := stripHTMLTags(html)
	text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	lines := strings.Split(text, "\n")
	var cleaned []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return strings.Join(cleaned, "\n")
}

func cleanMarkdown(mdText string) string {
	lines := strings.Split(mdText, "\n")
	var cleaned []string
	prevBlank := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if !prevBlank {
				cleaned = append(cleaned, "")
			}
			prevBlank = true
			continue
		}
		prevBlank = false
		cleaned = append(cleaned, line)
	}
	return strings.Join(cleaned, "\n")
}
