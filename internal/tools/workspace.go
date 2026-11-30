package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type getWorkspacesInput struct {
	Roles []string `json:"roles,omitempty" enum:"WORKSPACE_ADMIN,OWNER,TEAM_MANAGER,PROJECT_MANAGER" jsonschema:"Filter by workspace roles"`
}

type addWorkspaceInput struct {
	Name           string `json:"name" jsonschema:"Name of the new workspace"`
	OrganizationID string `json:"organizationId,omitempty" jsonschema:"ID of the organization"`
}

type workspaceRateInput struct {
	Workspace
	Rate
}

type workspaceHourlyRateInput struct {
	Workspace
	Rate
	Currency string `json:"currency" jsonschema:"Currency code of the rate, e.g. USD"`
}

func (t *toolset) registerWorkspace() {
	add(t, def{
		name:        "get_workspaces",
		title:       "Get Workspaces",
		description: "Get all available workspaces for the authenticated user",
		action:      "fetch workspaces",
	}, func(ctx context.Context, in getWorkspacesInput) (any, error) {
		return t.get(ctx, "/workspaces", in)
	})

	add(t, def{
		name:        "get_workspace",
		title:       "Get Workspace",
		description: "Get a workspace by ID (defaults to active workspace)",
		action:      "fetch workspace",
	}, func(ctx context.Context, in Workspace) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws), nil)
	})

	add(t, def{
		name:        "add_workspace",
		title:       "Add Workspace",
		description: "Create a new workspace",
		action:      "add workspace",
	}, func(ctx context.Context, in addWorkspaceInput) (any, error) {
		return t.send(ctx, http.MethodPost, "/workspaces", in)
	})

	add(t, def{
		name:        "update_workspace_cost_rate",
		title:       "Update Workspace Cost Rate",
		description: "Update the cost rate of a workspace",
		action:      "update workspace cost rate",
	}, func(ctx context.Context, in workspaceRateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "cost-rate"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_workspace_hourly_rate",
		title:       "Update Workspace Billable Rate",
		description: "Update the billable (hourly) rate of a workspace",
		action:      "update workspace hourly rate",
	}, func(ctx context.Context, in workspaceHourlyRateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "hourly-rate"), in, "workspaceId")
	})
}
