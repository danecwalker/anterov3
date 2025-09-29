package types

type MessageType string

const (
	SystemMessageType    MessageType = "system"
	UserMessageType      MessageType = "user"
	ToolMessageType      MessageType = "tool"
	AssistantMessageType MessageType = "assistant"
)

type Message struct {
	Role       MessageType `json:"role"`
	Content    string      `json:"content"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
}

func SystemMessage(content string) Message {
	return Message{
		Role:    SystemMessageType,
		Content: content,
	}
}

func UserMessage(content string) Message {
	return Message{
		Role:    UserMessageType,
		Content: content,
	}
}

func ToolMessage(content string) Message {
	return Message{
		Role:    ToolMessageType,
		Content: content,
	}
}

func AssistantMessage(content string) Message {
	return Message{
		Role:    AssistantMessageType,
		Content: content,
	}
}
