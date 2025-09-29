package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/danecwalker/agentkit/history"
	"github.com/danecwalker/agentkit/schema"
	"github.com/danecwalker/agentkit/types"
)

type GroqClient struct {
	baseUrl string
	apiKey  string
}

// CreateChatCompletion implements LLMClient.
func (g *GroqClient) CreateChatCompletion(messages history.ChatHistory, model string) (thought string, toolCalls []types.ToolCall, response string, completion string, err error) {
	request := types.Request{
		Model:               model,
		Messages:            messages.Messages(),
		MaxCompletionTokens: 1024,
		ToolChoice:          "none",
	}

	if schema, ok := g.ResponseFormat(model); ok {
		request.ResponseFormat = map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"strict": true,
				"schema": schema,
			},
		}
	}

	b, err := json.MarshalIndent(request, "", "  ")
	if err != nil {
		return "", nil, "", "", err
	}

	c := http.Client{}
	req, err := http.NewRequest(http.MethodPost, g.baseUrl, bytes.NewReader(b))
	if err != nil {
		return "", nil, "", "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.apiKey)

	res, err := c.Do(req)
	if err != nil {
		return "", nil, "", "", err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", nil, "", "", err
	}

	var m types.Response
	json.Unmarshal(body, &m)

	if len(m.Choices) == 0 {
		return "", nil, "", "", fmt.Errorf("no choices in response: %s", string(body))
	}
	choice := m.Choices[0]

	var rf types.ResponseFormat
	err = json.Unmarshal([]byte(choice.Message.Content), &rf)
	if err != nil {
		return "", nil, "", "", err
	}

	for i := range rf.ToolCall {
		rf.ToolCall[i].ID = fmt.Sprint(i)
	}

	comp, err := json.Marshal(rf)
	if err != nil {
		return "", nil, "", "", err
	}

	return rf.Thought, rf.ToolCall, rf.Response, string(comp), nil
}

func NewGroqClient(apiKey string) LLMClient {
	return &GroqClient{
		baseUrl: "https://api.groq.com/openai/v1/chat/completions",
		apiKey:  apiKey,
	}
}

func (g *GroqClient) ResponseFormat(model string) (*schema.Schema, bool) {
	s := schema.NewObjectSchema("").
		WithAdditionalProperties(false).
		WithProperty("thought", schema.NewStringSchema("The thought process behind short and concise responses.")).
		WithProperty("tool_call", schema.NewArraySchema("List of tool calls to make").
			WithItems(schema.NewObjectSchema("").
				WithProperty("type", schema.NewStringSchema("The type of tool to call. always function")).
				WithProperty("function", schema.NewObjectSchema("").
					WithProperty("name", schema.NewStringSchema("The name of the function")).
					WithProperty("parameters", schema.NewObjectSchema("The parameters for the function"))))).
		WithProperty("response", schema.NewStringSchema("The final response. Must remain empty if a tool calls are present."))

	return s, false
}
