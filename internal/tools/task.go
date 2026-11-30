package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type taskRef struct {
	projectRef
	TaskID string `json:"taskId" jsonschema:"The ID of the task"`
}

type taskFields struct {
	AssigneeIDs    []string `json:"assigneeIds,omitempty" jsonschema:"IDs of assigned users"`
	UserGroupIDs   []string `json:"userGroupIds,omitempty" jsonschema:"IDs of assigned user groups"`
	Estimate       string   `json:"estimate,omitempty" jsonschema:"Time estimate as ISO 8601 duration, e.g. PT2H"`
	Status         string   `json:"status,omitempty" enum:"ACTIVE,DONE,ALL" jsonschema:"Task status"`
	Billable       *bool    `json:"billable,omitempty" jsonschema:"Whether the task is billable"`
	BudgetEstimate *int     `json:"budgetEstimate,omitempty" jsonschema:"Budget estimate of the task"`
}

type getTasksInput struct {
	projectRef
	Name             string `json:"name,omitempty" jsonschema:"Filter tasks by name (partial match)"`
	StrictNameSearch *bool  `json:"strict-name-search,omitempty" jsonschema:"Only return tasks whose name exactly matches the name filter"`
	IsActive         *bool  `json:"is-active,omitempty" jsonschema:"Filter by active status"`
	SortColumn       string `json:"sort-column,omitempty" enum:"ID,NAME" jsonschema:"Column to sort by"`
	SortOrder        string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

// The query structs hold the fields that go into the query string instead
// of the body.

type addTaskQuery struct {
	ContainsAssignee *bool `json:"contains-assignee,omitempty" jsonschema:"Whether the created task contains its assignees in the response"`
}

type addTaskInput struct {
	projectRef
	Name string `json:"name" jsonschema:"Name of the task"`
	taskFields
	addTaskQuery
}

type updateTaskQuery struct {
	ContainsAssignee *bool  `json:"contains-assignee,omitempty" jsonschema:"Whether the response contains the assignees"`
	MembershipStatus string `json:"membership-status,omitempty" enum:"PENDING,ACTIVE,DECLINED,INACTIVE,ALL" jsonschema:"Membership status filter for the assignees"`
}

type updateTaskInput struct {
	taskRef
	Name string `json:"name" jsonschema:"New name of the task"`
	taskFields
	updateTaskQuery
}

type taskRateInput struct {
	taskRef
	Rate
}

func (t *toolset) registerTask() {
	add(t, def{
		name:        "get_tasks_on_project",
		title:       "Get Tasks on Project",
		description: "Get all tasks on a project",
		action:      "fetch tasks on project",
	}, func(ctx context.Context, in getTasksInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "projects", in.ProjectID, "tasks"), in, "workspaceId", "projectId")
	})

	add(t, def{
		name:        "get_task",
		title:       "Get Task",
		description: "Get a task by ID",
		action:      "fetch task",
	}, func(ctx context.Context, in taskRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "projects", in.ProjectID, "tasks", in.TaskID), nil)
	})

	add(t, def{
		name:        "add_tasks_on_project",
		title:       "Add Task on Project",
		description: "Create a new task on a project",
		action:      "add task on project",
	}, func(ctx context.Context, in addTaskInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in.addTaskQuery)
		if err != nil {
			return nil, err
		}
		body, err := clockify.Fields(in, "workspaceId", "projectId", "contains-assignee")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPost,
			Path:   clockify.Path("workspaces", ws, "projects", in.ProjectID, "tasks"),
			Query:  query,
			Body:   body,
		})
	})

	add(t, def{
		name:        "update_task",
		title:       "Update Task",
		description: "Update a task (name, status, assignees, estimate, billable)",
		action:      "update task",
	}, func(ctx context.Context, in updateTaskInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in.updateTaskQuery)
		if err != nil {
			return nil, err
		}
		body, err := clockify.Fields(in, "workspaceId", "projectId", "taskId", "contains-assignee", "membership-status")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPut,
			Path:   clockify.Path("workspaces", ws, "projects", in.ProjectID, "tasks", in.TaskID),
			Query:  query,
			Body:   body,
		})
	})

	add(t, def{
		name:        "delete_task",
		title:       "Delete Task",
		description: "Delete a task (the task must be marked as done first)",
		action:      "delete task",
	}, func(ctx context.Context, in taskRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "projects", in.ProjectID, "tasks", in.TaskID), nil)
	})

	for _, rate := range []struct{ kind, title, description, path string }{
		{"hourly", "Hourly", "hourly (billable)", "hourly-rate"},
		{"cost", "Cost", "cost", "cost-rate"},
	} {
		add(t, def{
			name:        "update_task_" + rate.kind + "_rate",
			title:       "Update Task " + rate.title + " Rate",
			description: "Update the " + rate.description + " rate of a task",
			action:      "update task " + rate.kind + " rate",
		}, func(ctx context.Context, in taskRateInput) (any, error) {
			ws, err := t.workspace(ctx, in.WorkspaceID)
			if err != nil {
				return nil, err
			}
			return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "projects", in.ProjectID, "tasks", in.TaskID, rate.path), in, "workspaceId", "projectId", "taskId")
		})
	}
}
