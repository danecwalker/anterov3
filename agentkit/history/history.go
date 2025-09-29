package history

import "github.com/danecwalker/agentkit/types"

type ChatHistory interface {
	AddMessage(role types.MessageType, content string)
	Messages() []types.Message
}
