package types

import "github.com/danecwalker/agentkit/schema"

type Request struct {
	Model               string         `json:"model"`
	Messages            []Message      `json:"messages"`
	MaxCompletionTokens int            `json:"max_completion_tokens"`
	ResponseFormat      map[string]any `json:"response_format"`
	ToolChoice          string         `json:"tool_choice"`
}

type RequestToolWrapper struct {
	Type     string      `json:"type,omitempty"`
	Function RequestTool `json:"function,omitempty"`
}

type RequestTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  *schema.Schema `json:"parameters"`
}
