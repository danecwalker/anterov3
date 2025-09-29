package types

type Response struct {
	Choices []struct {
		FinishReason string  `json:"finish_reason"`
		Message      Message `json:"message"`
	} `json:"choices"`
}

type ResponseFormat struct {
	Thought  string     `json:"thought"`
	Response string     `json:"response"`
	ToolCall []ToolCall `json:"tool_call"`
}
