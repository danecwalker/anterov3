package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/danecwalker/agentkit/agent"
	"github.com/danecwalker/agentkit/client"
	"github.com/danecwalker/agentkit/tools"
	"github.com/danecwalker/agentkit/types"
)

func main() {
	c := client.NewGroqClient(os.Getenv("GROQ_API_KEY"))
	_tools := []types.Tool{
		tools.NewWebSearchTool(),
		tools.NewListFilesTool("."),
		tools.NewFileExistsTool("."),
		tools.NewReadFileLinesTool("."),
		tools.NewGrepFilesTool(".", []string{".git", "node_modules", "venv", "__pycache__"}),
		tools.NewWriteFileTool("."),
		tools.NewWriteAfterLineTool("."),
		tools.NewWriteFileAppendTool("."),
		tools.NewCreateFileTool("."),
		tools.NewMkDirTool("."),
		tools.NewRmTool("."),
	}

	p := tools.NewPlannerTool()
	planningAgent := agent.NewAgent([]types.Tool{p}, "llama-3.3-70b-versatile", c)
	planningAgent.SetStreamCallback(func(s1, s2 string) {
		if s1 == "tool_call" {
			fmt.Println("TOOL CALL:", s2)
		}

		if s1 == "observation" {
			fmt.Println("OBSERVATION:", s2)
		}

		if s1 == "thought" {
			fmt.Println("THOUGHT:", s2)
		}

	})
	planningAgent.SetMaxIterations(15)
	f, err := planningAgent.Run(`
		You are a meticulous planner. Create a list of at least 5 tasks to accomplish the goal below. Be specific with each task.

		GOAL: Implement test specs to cover the new functionality described in the following JIRA ticket: "As a user, I want to be able to click the button to increase the counter on the homepage so that I can see the updated count."
	`)

	if err != nil {
		panic(err)
	}

	context := `GOAL: Implement test specs to cover the new functionality described in the following JIRA ticket: "As a user, I want to be able to click the button to increase the counter on the homepage so that I can see the updated count."
	
	` + f

	for len(p.Tasks()) != len(p.CompletedTasks()) {
		task := p.IncompleteTasks()[0]
		fmt.Println("TASK:", task.Description)

		f := agent.NewAgent(_tools, "llama-3.3-70b-versatile", c)

		f.SetStreamCallback(func(s1, s2 string) {
			if s1 == "tool_call" {
				fmt.Println("TOOL CALL:", s2)
			}

			if s1 == "observation" {
				fmt.Println("OBSERVATION:", s2)
			}

			if s1 == "thought" {
				fmt.Println("THOUGHT:", s2)
			}
		})
		f.SetMaxIterations(15)
		result, err := f.Run(fmt.Sprintf(`
			CONTEXT:
			%s

			You are a meticulous software engineer. Complete the task below as best you can, using the tools available to you. If you need to read or write code, use the file system tools. If you need to look up information, use the web search tool.
			Be sure to write code that is well formatted and correct. If you are writing tests, be sure to write tests that are well formatted and correct. When you are done, give a brief summary of your approach.
			e.g.
			<summary>
			I wrote 3 tests to cover the new functionality. I ran the tests and they all passed.
			</summary>

			TASK: %s
		`, context, task.Description))

		if err != nil {
			fmt.Println("ERROR:", err)
			continue
		}

		fmt.Println("RESULT:", result)
		fmt.Println("-----")
		f = nil

		if strings.Contains(result, "summary") {
			split := strings.Split(result, "<summary>")
			if len(split) > 1 {
				split2 := strings.Split(split[1], "</summary>")
				if len(split2) > 1 {
					summary := strings.TrimSpace(split2[0])
					context += "\n\n" + summary
					fmt.Println("SUMMARY:", summary)
				}
			}
		}
	}

	fmt.Println("final", p.CompletedTasks())
}
