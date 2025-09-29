package client

import (
	"github.com/danecwalker/agentkit/history"
	"github.com/danecwalker/agentkit/schema"
	"github.com/danecwalker/agentkit/types"
)

type LLMClient interface {
	CreateChatCompletion(messages history.ChatHistory, model string) (thought string, toolCalls []types.ToolCall, response string, completion string, err error)
	ResponseFormat(model string) (*schema.Schema, bool)
}
