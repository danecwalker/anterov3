package tools

import (
	"github.com/danecwalker/agentkit/schema"
	"github.com/danecwalker/agentkit/types"
)

type Task struct {
	Description string
	Completed   bool
}

type PlannerTool struct {
	taskList []Task
}

func NewPlannerTool() *PlannerTool {
	return &PlannerTool{
		taskList: make([]Task, 0),
	}
}

func (p *PlannerTool) Tasks() []Task {
	return p.taskList
}

func (p *PlannerTool) CompletedTasks() []Task {
	var completed []Task
	for _, task := range p.taskList {
		if task.Completed {
			completed = append(completed, task)
		}
	}
	return completed
}

func (p *PlannerTool) IncompleteTasks() []Task {
	var incomplete []Task
	for _, task := range p.taskList {
		if !task.Completed {
			incomplete = append(incomplete, task)
		}
	}
	return incomplete
}

func (p *PlannerTool) SetCompleted(taskDesc string) {
	for i, task := range p.taskList {
		if task.Description == taskDesc {
			p.taskList[i].Completed = true
		}
	}
}

func (p *PlannerTool) PrintTasks() {
	if len(p.taskList) == 0 {
		println("No tasks.")
		return
	}

	println("Tasks:")
	for _, task := range p.taskList {
		status := "incomplete"
		if task.Completed {
			status = "completed"
		}
		println("- " + task.Description + " [" + status + "]")
	}
}

func (p *PlannerTool) Call(args map[string]string) (string, error) {
	action := args["action"]
	task := args["task"]
	switch action {
	case "add":
		p.taskList = append(p.taskList, Task{Description: task, Completed: false})
		return "added task: " + task, nil
	case "list":
		var result string
		for _, t := range p.taskList {
			status := "incomplete"
			if t.Completed {
				status = "completed"
			}
			result += "- " + t.Description + " [" + status + "]\n"
		}
		if result == "" {
			result = "no tasks"
		}
		return result, nil
	}
	return "unknown action: " + action, nil
}

func (p *PlannerTool) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "planner",
		Description: "A task planner to manage and track tasks. You can add, complete, and list tasks.",
		Parameters: schema.NewObjectSchema("").
			WithProperty("action", schema.NewEnumSchema("The action to perform: add, complete, or list tasks.", []any{"add", "list"})).
			WithProperty("task", schema.NewStringSchema("The task description. Required for add and complete actions.")).
			WithRequired("action").
			WithAdditionalProperties(false),
	}
}
