package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type templateRef struct {
	Workspace
	TemplateID string `json:"templateId" jsonschema:"The ID of the template"`
}

type getTemplatesInput struct {
	Workspace
	Name     string `json:"name,omitempty" jsonschema:"Filter by template name"`
	Cleansed *bool  `json:"cleansed,omitempty" jsonschema:"Return cleansed templates"`
	Hydrated *bool  `json:"hydrated,omitempty" jsonschema:"Return hydrated templates"`
	Paging
}

type templateProject struct {
	ProjectID string   `json:"projectId" jsonschema:"ID of the project"`
	TaskIDs   []string `json:"taskIds,omitempty" jsonschema:"IDs of the tasks"`
}

type addTemplateInput struct {
	Workspace
	Name             string            `json:"name" jsonschema:"Name of the template"`
	ProjectsAndTasks []templateProject `json:"projectsAndTasks,omitempty" jsonschema:"Projects and tasks contained in the template"`
	TimeEntryIDs     []string          `json:"timeEntryIds,omitempty" jsonschema:"IDs of time entries to include"`
	TimeViewMode     string            `json:"timeViewMode,omitempty" jsonschema:"Time view mode, e.g. DAY or WEEK"`
	WeekStart        string            `json:"weekStart,omitempty" jsonschema:"First day of the week, e.g. MONDAY"`
}

type updateTemplateInput struct {
	templateRef
	Name string `json:"name" jsonschema:"New name of the template"`
}

func (t *toolset) registerTemplate() {
	add(t, def{
		name:        "get_templates",
		title:       "Get Templates",
		description: "Get all templates on a workspace",
		action:      "fetch templates",
	}, func(ctx context.Context, in getTemplatesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "templates"), in, "workspaceId")
	})

	add(t, def{
		name:        "add_template",
		title:       "Add Template",
		description: "Create a template on a workspace",
		action:      "add template",
	}, func(ctx context.Context, in addTemplateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		template, err := clockify.Fields(in, "workspaceId")
		if err != nil {
			return nil, err
		}
		// The endpoint creates templates in bulk and takes a list.
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "templates"), []map[string]any{template})
	})

	add(t, def{
		name:        "update_template",
		title:       "Update Template",
		description: "Rename a template",
		action:      "update template",
	}, func(ctx context.Context, in updateTemplateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "templates", in.TemplateID), in, "workspaceId", "templateId")
	})

	add(t, def{
		name:        "get_template",
		title:       "Get Template",
		description: "Get a template by ID",
		action:      "fetch template",
	}, func(ctx context.Context, in templateRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "templates", in.TemplateID), nil)
	})

	add(t, def{
		name:        "delete_template",
		title:       "Delete Template",
		description: "Delete a template",
		action:      "delete template",
	}, func(ctx context.Context, in templateRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "templates", in.TemplateID), nil)
	})
}
