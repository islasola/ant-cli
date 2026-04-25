package api

import "encoding/json"

type SearchRequest struct {
	SearchQuery         string `json:"search_query"`
	SearchEngine        string `json:"search_engine"`
	SearchIntent        bool   `json:"search_intent"`
	Count               int    `json:"count,omitempty"`
	SearchDomainFilter  string `json:"search_domain_filter,omitempty"`
	SearchRecencyFilter string `json:"search_recency_filter,omitempty"`
	ContentSize         string `json:"content_size,omitempty"`
	RequestID           string `json:"request_id,omitempty"`
	UserID              string `json:"user_id,omitempty"`
}

type SearchIntent struct {
	Query    string `json:"query"`
	Intent   string `json:"intent"`
	Keywords string `json:"keywords"`
}

type SearchItem struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	Link        string `json:"link"`
	Media       string `json:"media"`
	Icon        string `json:"icon"`
	Refer       string `json:"refer"`
	PublishDate string `json:"publish_date"`
}

type SearchResponse struct {
	ID           string         `json:"id"`
	Created      int64          `json:"created"`
	RequestID    string         `json:"request_id"`
	SearchIntent []SearchIntent `json:"search_intent"`
	SearchResult []SearchItem   `json:"search_result"`
}

func (c *Client) Search(req *SearchRequest) (*SearchResponse, error) {
	data, err := c.doRequestWithRetry("POST", "/web_search", req)
	if err != nil {
		return nil, err
	}

	var resp SearchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
