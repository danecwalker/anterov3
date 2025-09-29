package tools

import (
	"io"
	"net/http"
	"time"

	"github.com/danecwalker/agentkit/schema"
	"github.com/danecwalker/agentkit/types"
)

type WebSearchTool struct{}

func NewWebSearchTool() *WebSearchTool {
	return &WebSearchTool{}
}

func (w *WebSearchTool) Call(args map[string]string) (string, error) {
	url := args["url"]

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (w *WebSearchTool) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "web_search",
		Description: "Search the web for information",
		Parameters: schema.NewObjectSchema("").
			WithProperty("url", schema.NewStringSchema("The url of the webpage to visit")).
			WithRequired("url").
			WithAdditionalProperties(false),
	}
}
