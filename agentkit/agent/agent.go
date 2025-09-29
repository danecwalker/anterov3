package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/danecwalker/agentkit/client"
	"github.com/danecwalker/agentkit/history"
	"github.com/danecwalker/agentkit/prompts"
	"github.com/danecwalker/agentkit/types"
)

type Agent struct {
	client         client.LLMClient
	tools          []types.Tool
	model          string
	maxIterations  int
	streamCallback func(string, string)
	context        []string
}

func NewAgent(tools []types.Tool, model string, client client.LLMClient) *Agent {
	return &Agent{
		client:         client,
		tools:          tools,
		model:          model,
		maxIterations:  25,
		streamCallback: func(s1, s2 string) {},
	}
}

func (a *Agent) AddContext(context string) {
	a.context = append(a.context, context)
}

func (a *Agent) SetStreamCallback(fn func(string, string)) {
	a.streamCallback = fn
}

func (a *Agent) SetMaxIterations(n int) {
	a.maxIterations = n
}

func (a *Agent) processToolCalls(toolCalls []types.ToolCall) map[string]string {
	var observations map[string]string = make(map[string]string)
	for _, toolCall := range toolCalls {
		name := toolCall.Function.Name
		args := toolCall.Function.Parameters
		var t types.Tool
		for _, tool := range a.tools {
			if tool.Describe().Name == name {
				t = tool
			}
		}

		if t == nil {
			continue
		}

		b, _ := json.Marshal(map[string]any{
			"tool":       name,
			"parameters": args,
		})
		a.streamCallback("tool_call", string(b))
		result, err := t.Call(args)
		if err != nil {
			observations[toolCall.ID] = err.Error()
			a.streamCallback("observation", err.Error())
		} else {
			observations[toolCall.ID] = result
			a.streamCallback("observation", result)
		}
	}
	return observations
}

func (a *Agent) FormatTools() string {
	var toolDescriptions []string
	for _, tool := range a.tools {
		toolDescription := tool.Describe()
		b, err := json.Marshal(toolDescription)
		if err != nil {
			continue
		}
		toolDescriptions = append(toolDescriptions, string(b))
	}
	return strings.Join(toolDescriptions, "\n")
}

func (a *Agent) Run(input string) (string, error) {
	userPrompt := types.UserMessage(input)

	var chatHistory history.ChatHistory

	systemPrompt := prompts.REACT_SYSTEM_PROMPT_GOALS

	if rf, ok := a.client.ResponseFormat(a.model); !ok {
		marshaledFormat, _ := json.Marshal(rf)
		systemPrompt += fmt.Sprintf(prompts.REACT_SYSTEM_PROMPT_FORMAT_INSTRUCTIONS, marshaledFormat)
	}

	systemPrompt += fmt.Sprintf(prompts.REACT_SYSTEM_PROMPT_TOOLS, a.FormatTools())

	// If the client does not support native tools, we need to include the tools in the prompt.
	chatHistory = history.NewMemoryHistory(
		types.SystemMessage(systemPrompt),
		userPrompt,
	)

	for i := 0; i < a.maxIterations; i++ {
		thought, toolCalls, response, completion, err := a.client.CreateChatCompletion(chatHistory, a.model)
		if err != nil {
			chatHistory.AddMessage(types.AssistantMessageType, err.Error())
		}

		if response != "" {
			return response, nil
		}

		chatHistory.AddMessage(types.AssistantMessageType, completion)

		a.streamCallback("thought", thought)
		if len(toolCalls) == 0 {
			// No tool calls, return the response
			return response, nil
		}

		observations := a.processToolCalls(toolCalls)

		b, _ := json.Marshal(observations)
		chatHistory.AddMessage(types.UserMessageType, string(b))
	}

	return "", fmt.Errorf("max iterations reached without a final response")
}
