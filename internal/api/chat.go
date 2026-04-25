package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type WebSearchTool struct {
	Type      string `json:"type"`
	WebSearch struct {
		Enable       string `json:"enable"`
		SearchEngine string `json:"search_engine,omitempty"`
		SearchResult string `json:"search_result,omitempty"`
	} `json:"web_search"`
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Tools    []any         `json:"tools,omitempty"`
	Stream   bool          `json:"stream,omitempty"`
}

type ChatChoice struct {
	Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
	FinishReason string `json:"finish_reason"`
}

type ChatResponse struct {
	ID      string       `json:"id"`
	Choices []ChatChoice `json:"choices"`
}

type StreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

func (c *Client) Chat(req *ChatRequest) (*ChatResponse, error) {
	data, err := c.doRequest("POST", "/chat/completions", req)
	if err != nil {
		return nil, err
	}

	var resp ChatResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ChatStream(req *ChatRequest) (<-chan string, <-chan error) {
	out := make(chan string, 100)
	errs := make(chan error, 1)

	go func() {
		defer close(out)
		defer close(errs)

		body, _ := json.Marshal(req)
		httpReq, err := http.NewRequest("POST", BaseURL+"/chat/completions", bytes.NewReader(body))
		if err != nil {
			errs <- err
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)

		resp, err := c.HTTPClient.Do(httpReq)
		if err != nil {
			errs <- err
			return
		}
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}

			var chunk StreamChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}
			for _, ch := range chunk.Choices {
				if ch.Delta.Content != "" {
					out <- ch.Delta.Content
				}
			}
		}
	}()

	return out, errs
}

func StreamToString(out <-chan string, errs <-chan error) (string, error) {
	var sb strings.Builder
	for {
		select {
		case content, ok := <-out:
			if !ok {
				return sb.String(), nil
			}
			sb.WriteString(content)
			fmt.Print(content)
		case err, ok := <-errs:
			if !ok {
				return sb.String(), nil
			}
			return sb.String(), err
		}
	}
}
