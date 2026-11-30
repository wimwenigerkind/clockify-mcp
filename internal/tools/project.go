package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type projectRef struct {
	Workspace
	ProjectID string `json:"projectId" jsonschema:"The ID of the project"`
}

type projectRate struct {
	Amount   int    `json:"amount" minimum:"0" jsonschema:"Rate amount in cents"`
	Currency string `json:"currency,omitempty" jsonschema:"Currency code"`
}

type projectMembership struct {
	UserID           string       `json:"userId" jsonschema:"ID of the user"`
	HourlyRate       *projectRate `json:"hourlyRate,omitempty" jsonschema:"Hourly rate of the user on the project"`
	CostRate         *projectRate `json:"costRate,omitempty" jsonschema:"Cost rate of the user on the project"`
	MembershipType   string       `json:"membershipType,omitempty" jsonschema:"Membership type, e.g. PROJECT"`
	MembershipStatus string       `json:"membershipStatus,omitempty" jsonschema:"Membership status, e.g. ACTIVE"`
}

type projectEstimate struct {
	EstimateType string `json:"estimateType,omitempty" enum:"AUTO,MANUAL" jsonschema:"Estimate type"`
	Estimate     string `json:"estimate,omitempty" jsonschema:"Time estimate as ISO 8601 duration, e.g. PT10H"`
	Active       *bool  `json:"active,omitempty" jsonschema:"Whether the estimate is active"`
	// The TS schema also accepted an explicit null here; the enum rejects it
	// and an absent value is not sent, so the reset option cannot be cleared.
	ResetOption     string `json:"resetOption,omitempty" enum:"WEEKLY,MONTHLY,YEARLY" jsonschema:"Reset option of the estimate"`
	IncludeExpenses *bool  `json:"includeExpenses,omitempty" jsonschema:"Whether expenses are included in the budget estimate"`
}

type projectFields struct {
	ClientID       string              `json:"clientId,omitempty" jsonschema:"ID of the client"`
	IsPublic       *bool               `json:"isPublic,omitempty" jsonschema:"Whether the project is public"`
	Color          string              `json:"color,omitempty" jsonschema:"Color in hex format, e.g. #FF0000"`
	Note           string              `json:"note,omitempty" jsonschema:"Note of the project"`
	Billable       *bool               `json:"billable,omitempty" jsonschema:"Whether the project is billable"`
	HourlyRate     *projectRate        `json:"hourlyRate,omitempty" jsonschema:"Hourly rate of the project"`
	CostRate       *projectRate        `json:"costRate,omitempty" jsonschema:"Cost rate of the project"`
	Memberships    []projectMembership `json:"memberships,omitempty" jsonschema:"Project memberships"`
	Estimate       *projectEstimate    `json:"estimate,omitempty" jsonschema:"Time estimate of the project"`
	BudgetEstimate *projectEstimate    `json:"budgetEstimate,omitempty" jsonschema:"Budget estimate of the project"`
}

type getProjectsInput struct {
	Workspace
	Name             string   `json:"name,omitempty" jsonschema:"Filter projects by name (partial match)"`
	StrictNameSearch *bool    `json:"strict-name-search,omitempty" jsonschema:"Only return projects whose name exactly matches the name filter"`
	Archived         *bool    `json:"archived,omitempty" jsonschema:"Filter by archived status"`
	Billable         *bool    `json:"billable,omitempty" jsonschema:"Filter by billable status"`
	Clients          []string `json:"clients,omitempty" jsonschema:"Filter by client IDs"`
	ContainsClient   *bool    `json:"contains-client,omitempty" jsonschema:"Whether projects must belong to the given clients"`
	ClientStatus     string   `json:"client-status,omitempty" enum:"ACTIVE,ARCHIVED" jsonschema:"Filter by client status"`
	Users            []string `json:"users,omitempty" jsonschema:"Filter by user IDs"`
	ContainsUser     string   `json:"contains-user,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN" jsonschema:"Whether projects must contain the given users"`
	UserStatus       string   `json:"user-status,omitempty" enum:"PENDING,ACTIVE,DECLINED,INACTIVE,ALL" jsonschema:"Status of the users in the filter"`
	IsTemplate       *bool    `json:"is-template,omitempty" jsonschema:"Filter by template status"`
	SortColumn       string   `json:"sort-column,omitempty" enum:"ID,NAME,CLIENT_NAME,DURATION,BUDGET,PROGRESS" jsonschema:"Column to sort by"`
	SortOrder        string   `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Hydrated         *bool    `json:"hydrated,omitempty" jsonschema:"Include hydrated data (e.g. tasks, client)"`
	Access           string   `json:"access,omitempty" enum:"PUBLIC,PRIVATE" jsonschema:"Filter by project access"`
	ExpenseLimit     *int     `json:"expense-limit,omitempty" jsonschema:"Limit of expenses to include"`
	ExpenseDate      string   `json:"expense-date,omitempty" jsonschema:"Date (YYYY-MM-DD) for expense totals"`
	Paging
}

type getProjectInput struct {
	projectRef
	Hydrated              *bool  `json:"hydrated,omitempty" jsonschema:"Include hydrated data"`
	CustomFieldEntityType string `json:"custom-field-entity-type,omitempty" jsonschema:"Entity type of custom fields to include"`
}

type projectTask struct {
	Name        string   `json:"name" jsonschema:"Name of the task"`
	AssigneeIDs []string `json:"assigneeIds,omitempty" jsonschema:"Assignee user IDs"`
	Status      string   `json:"status,omitempty" enum:"ACTIVE,DONE" jsonschema:"Task status"`
}

type addProjectInput struct {
	Workspace
	Name string `json:"name" jsonschema:"Name of the project"`
	projectFields
	Tasks      []projectTask `json:"tasks,omitempty" jsonschema:"Tasks to create with the project"`
	IsTemplate *bool         `json:"isTemplate,omitempty" jsonschema:"Whether the project is a template"`
}

type updateProjectInput struct {
	projectRef
	Name     string `json:"name,omitempty" jsonschema:"New name of the project"`
	Archived *bool  `json:"archived,omitempty" jsonschema:"Whether the project is archived"`
	projectFields
	updateProjectQuery
}

// updateProjectQuery holds the field that goes into the query string instead
// of the body.
type updateProjectQuery struct {
	MarkTasksAsDone *bool `json:"mark-tasks-as-done,omitempty" jsonschema:"Mark all tasks as done when archiving the project"`
}

type memberRates struct {
	UserID     string       `json:"userId" jsonschema:"ID of the user"`
	HourlyRate *projectRate `json:"hourlyRate,omitempty" jsonschema:"Hourly rate"`
	CostRate   *projectRate `json:"costRate,omitempty" jsonschema:"Cost rate"`
}

type updateProjectMembershipsInput struct {
	projectRef
	Memberships []memberRates `json:"memberships,omitempty" jsonschema:"User memberships"`
	UserGroups  []string      `json:"userGroups,omitempty" jsonschema:"IDs of user groups to assign"`
}

type assignProjectUsersInput struct {
	projectRef
	UserIDs      []string `json:"userIds,omitempty" jsonschema:"IDs of the users to add or remove"`
	UserGroupIDs []string `json:"userGroupIds,omitempty" jsonschema:"IDs of the user groups to add or remove"`
	Remove       *bool    `json:"remove,omitempty" jsonschema:"Remove instead of adding"`
}

type projectUserRateInput struct {
	projectRef
	UserID string `json:"userId" jsonschema:"The ID of the user"`
	Rate
}

type addProjectFromTemplateInput struct {
	Workspace
	Name              string `json:"name" jsonschema:"Name of the new project"`
	TemplateProjectID string `json:"templateProjectId" jsonschema:"ID of the template project"`
	ClientID          string `json:"clientId,omitempty" jsonschema:"ID of the client"`
	Color             string `json:"color,omitempty" jsonschema:"Color in hex format, e.g. #FF0000"`
	IsPublic          *bool  `json:"isPublic,omitempty" jsonschema:"Whether the project is public"`
}

type updateProjectTemplateInput struct {
	projectRef
	IsTemplate bool `json:"isTemplate" jsonschema:"Whether the project is a template"`
}

type updateProjectEstimateInput struct {
	projectRef
	TimeEstimate   *projectEstimate `json:"timeEstimate,omitempty" jsonschema:"Time estimate"`
	BudgetEstimate *projectEstimate `json:"budgetEstimate,omitempty" jsonschema:"Budget estimate"`
}

func (t *toolset) registerProject() {
	add(t, def{
		name:        "get_projects_on_workspace",
		title:       "Get Projects on Workspace",
		description: "Get all projects on a workspace (defaults to active workspace)",
		action:      "fetch projects on workspace",
	}, func(ctx context.Context, in getProjectsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "projects"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_project",
		title:       "Get Project",
		description: "Get a project by ID",
		action:      "fetch project",
	}, func(ctx context.Context, in getProjectInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "projects", in.ProjectID), in, "workspaceId", "projectId")
	})

	add(t, def{
		name:        "add_project",
		title:       "Add Project",
		description: "Create a new project on a workspace",
		action:      "add project",
	}, func(ctx context.Context, in addProjectInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "projects"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_project",
		title:       "Update Project",
		description: "Update a project, including archiving or unarchiving it",
		action:      "update project",
	}, func(ctx context.Context, in updateProjectInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in.updateProjectQuery)
		if err != nil {
			return nil, err
		}
		body, err := clockify.Fields(in, "workspaceId", "projectId", "mark-tasks-as-done")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPut,
			Path:   clockify.Path("workspaces", ws, "projects", in.ProjectID),
			Query:  query,
			Body:   body,
		})
	})

	add(t, def{
		name:        "delete_project",
		title:       "Delete Project",
		description: "Delete a project (the project must be archived first)",
		action:      "delete project",
	}, func(ctx context.Context, in projectRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "projects", in.ProjectID), nil)
	})

	add(t, def{
		name:        "update_project_memberships",
		title:       "Update Project Memberships",
		description: "Replace the user and user group memberships of a project",
		action:      "update project memberships",
	}, func(ctx context.Context, in updateProjectMembershipsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "projects", in.ProjectID, "memberships"), in, "workspaceId", "projectId")
	})

	add(t, def{
		name:        "assign_project_users",
		title:       "Assign Project Users",
		description: "Add users or user groups to a project, or remove them from it",
		action:      "assign project users",
	}, func(ctx context.Context, in assignProjectUsersInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		type userGroups struct {
			UserGroupIDs []string `json:"userGroupIds"`
		}
		body := struct {
			UserIDs    []string    `json:"userIds,omitempty"`
			Remove     *bool       `json:"remove,omitempty"`
			UserGroups *userGroups `json:"userGroups,omitempty"`
		}{UserIDs: in.UserIDs, Remove: in.Remove}
		if in.UserGroupIDs != nil {
			body.UserGroups = &userGroups{UserGroupIDs: in.UserGroupIDs}
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "projects", in.ProjectID, "memberships"), body)
	})

	add(t, def{
		name:        "update_project_user_hourly_rate",
		title:       "Update Project User Hourly Rate",
		description: "Update the hourly (billable) rate of a user on a project",
		action:      "update project user hourly rate",
	}, func(ctx context.Context, in projectUserRateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "projects", in.ProjectID, "users", in.UserID, "hourly-rate"), in, "workspaceId", "projectId", "userId")
	})

	add(t, def{
		name:        "update_project_user_cost_rate",
		title:       "Update Project User Cost Rate",
		description: "Update the cost rate of a user on a project",
		action:      "update project user cost rate",
	}, func(ctx context.Context, in projectUserRateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "projects", in.ProjectID, "users", in.UserID, "cost-rate"), in, "workspaceId", "projectId", "userId")
	})

	add(t, def{
		name:        "add_project_from_template",
		title:       "Add Project From Template",
		description: "Create a new project from a project template",
		action:      "add project from template",
	}, func(ctx context.Context, in addProjectFromTemplateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "projects", "from-template"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_project_template",
		title:       "Update Project Template",
		description: "Mark a project as template or remove the template flag",
		action:      "update project template",
	}, func(ctx context.Context, in updateProjectTemplateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "projects", in.ProjectID, "template"), in, "workspaceId", "projectId")
	})

	add(t, def{
		name:        "update_project_estimate",
		title:       "Update Project Estimate",
		description: "Update the time and budget estimate of a project",
		action:      "update project estimate",
	}, func(ctx context.Context, in updateProjectEstimateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "projects", in.ProjectID, "estimate"), in, "workspaceId", "projectId")
	})
}
