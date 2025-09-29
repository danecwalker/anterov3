package types

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name         string            `json:"name"`
	Arguments    map[string]string `json:"-"`
	RawArguments string            `json:"arguments"`
	Parameters   map[string]string `json:"parameters"`
}

type Tool interface {
	Call(args map[string]string) (string, error)
	Describe() RequestTool
}
