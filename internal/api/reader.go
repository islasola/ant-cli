package api

import "encoding/json"

type ReaderRequest struct {
	URL               string `json:"url"`
	Timeout           int    `json:"timeout,omitempty"`
	NoCache           bool   `json:"no_cache,omitempty"`
	ReturnFormat      string `json:"return_format,omitempty"`
	RetainImages      bool   `json:"retain_images,omitempty"`
	NoGFM             bool   `json:"no_gfm,omitempty"`
	KeepImgDataURL    bool   `json:"keep_img_data_url,omitempty"`
	WithImagesSummary bool   `json:"with_images_summary,omitempty"`
	WithLinksSummary  bool   `json:"with_links_summary,omitempty"`
}

type ReaderResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	URL         string `json:"url"`
}

func (c *Client) Read(req *ReaderRequest) (*ReaderResponse, error) {
	data, err := c.doRequestWithRetry("POST", "/reader", req)
	if err != nil {
		return nil, err
	}

	var resp ReaderResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
