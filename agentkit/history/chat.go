package history

import "github.com/danecwalker/agentkit/types"

type MemoryHistory struct {
	messages []types.Message
}

func NewMemoryHistory(seed ...types.Message) ChatHistory {
	return &MemoryHistory{
		messages: seed,
	}
}

func (ch *MemoryHistory) Messages() []types.Message {
	return ch.messages
}

func (ch *MemoryHistory) AddMessage(role types.MessageType, content string) {
	ch.messages = append(ch.messages, types.Message{
		Role:    role,
		Content: content,
	})
}
