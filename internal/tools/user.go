package tools

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type userRef struct {
	Workspace
	User
}

type userCustomField struct {
	CustomFieldID string `json:"customFieldId" jsonschema:"The ID of the custom field"`
	Value         any    `json:"value" jsonschema:"Value of the custom field"`
}

type getCurrentUserInput struct {
	IncludeMemberships *bool `json:"include-memberships,omitempty" jsonschema:"Include the memberships of the user"`
}

type getWorkspaceUsersInput struct {
	Workspace
	Email           string `json:"email,omitempty" jsonschema:"Filter users by email"`
	Name            string `json:"name,omitempty" jsonschema:"Filter users by name"`
	ProjectID       string `json:"project-id,omitempty" jsonschema:"Only users with access to this project"`
	Status          string `json:"status,omitempty" enum:"PENDING,ACTIVE,DECLINED,INACTIVE,ALL" jsonschema:"Filter users by status"`
	AccountStatuses string `json:"account-statuses,omitempty" jsonschema:"Filter users by account status"`
	SortColumn      string `json:"sort-column,omitempty" enum:"ID,EMAIL,NAME,NAME_LOWERCASE,ACCESS,HOURLYRATE,COSTRATE" jsonschema:"Column used for sorting"`
	SortOrder       string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Memberships     string `json:"memberships,omitempty" enum:"ALL,NONE,WORKSPACE,PROJECT,USERGROUP" jsonschema:"Include workspace, group or project memberships"`
	IncludeRoles    *bool  `json:"include-roles,omitempty" jsonschema:"Include detailed manager roles"`
	Paging
}

type filterWorkspaceUsersInput struct {
	Workspace
	AccountStatuses []string `json:"accountStatuses,omitempty" jsonschema:"Account statuses to match"`
	Email           string   `json:"email,omitempty" jsonschema:"Filter users by email"`
	IncludeRoles    *bool    `json:"includeRoles,omitempty" jsonschema:"Include detailed manager roles"`
	Memberships     string   `json:"memberships,omitempty" enum:"ALL,NONE,WORKSPACE,PROJECT,USERGROUP" jsonschema:"Include workspace, group or project memberships"`
	Name            string   `json:"name,omitempty" jsonschema:"Filter users by name"`
	Page            *int     `json:"page,omitempty" minimum:"1" jsonschema:"Page number"`
	PageSize        *int     `json:"pageSize,omitempty" minimum:"1" jsonschema:"Items per page"`
	ProjectID       string   `json:"projectId,omitempty" jsonschema:"Only users with access to this project"`
	Roles           []string `json:"roles,omitempty" enum:"WORKSPACE_ADMIN,OWNER,TEAM_MANAGER,PROJECT_MANAGER" jsonschema:"Only users with one of these roles"`
	SortColumn      string   `json:"sortColumn,omitempty" enum:"ID,EMAIL,NAME,NAME_LOWERCASE,ACCESS,HOURLYRATE,COSTRATE" jsonschema:"Column used for sorting"`
	SortOrder       string   `json:"sortOrder,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Status          string   `json:"status,omitempty" enum:"PENDING,ACTIVE,DECLINED,INACTIVE,ALL" jsonschema:"Filter users by status"`
	UserGroups      []string `json:"userGroups,omitempty" jsonschema:"IDs of user groups to match"`
}

type addWorkspaceUserInput struct {
	Workspace
	Email     string `json:"email" jsonschema:"Email address of the user to add"`
	SendEmail *bool  `json:"send-email,omitempty" jsonschema:"Whether to send an invitation email (default true)"`
}

type limitedUser struct {
	Name             string            `json:"name" jsonschema:"Name of the limited user"`
	CostRate         *int              `json:"costRate,omitempty" jsonschema:"Cost rate in cents"`
	HourlyRate       *int              `json:"hourlyRate,omitempty" jsonschema:"Hourly rate in cents"`
	UserCustomFields []userCustomField `json:"userCustomFields,omitempty" jsonschema:"Custom field values of the user"`
	UserGroups       []string          `json:"userGroups,omitempty" jsonschema:"User group IDs"`
	WeekStart        string            `json:"weekStart,omitempty" enum:"MONDAY,TUESDAY,WEDNESDAY,THURSDAY,FRIDAY,SATURDAY,SUNDAY" jsonschema:"First day of the week"`
	WorkCapacity     string            `json:"workCapacity,omitempty" jsonschema:"Work capacity as ISO-8601 duration"`
	WorkingDays      []string          `json:"workingDays,omitempty" enum:"MONDAY,TUESDAY,WEDNESDAY,THURSDAY,FRIDAY,SATURDAY,SUNDAY" jsonschema:"Working days of the user"`
}

type addLimitedUsersInput struct {
	Workspace
	Users []limitedUser `json:"users" jsonschema:"Limited users to add"`
}

type updateUserStatusInput struct {
	userRef
	Status string `json:"status" enum:"ACTIVE,INACTIVE" jsonschema:"New status of the user"`
}

type removeWorkspaceUserInput struct {
	Workspace
	UserID string `json:"userId" jsonschema:"User ID"`
}

type userRateInput struct {
	userRef
	Rate
}

type updateUserCustomFieldValueInput struct {
	userRef
	CustomFieldID string `json:"customFieldId" jsonschema:"The ID of the custom field"`
	Value         any    `json:"value" jsonschema:"Value of the custom field"`
}

type getUserManagersInput struct {
	userRef
	SortColumn string `json:"sort-column,omitempty" enum:"ID,EMAIL,NAME,NAME_LOWERCASE,ACCESS,HOURLYRATE,COSTRATE" jsonschema:"Column used for sorting"`
	SortOrder  string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

type userRoleInput struct {
	userRef
	EntityID   string `json:"entityId" jsonschema:"ID of the entity (workspace, project or user group) for the role"`
	Role       string `json:"role" enum:"WORKSPACE_ADMIN,TEAM_MANAGER,PROJECT_MANAGER" jsonschema:"Role to assign or remove (WORKSPACE_ADMIN, TEAM_MANAGER, PROJECT_MANAGER)"`
	SourceType string `json:"sourceType,omitempty" enum:"USER_GROUP" jsonschema:"Source type of the role entity"`
}

type updateUserProfileInput struct {
	userRef
	Name               string            `json:"name,omitempty" jsonschema:"New name"`
	ImageURL           string            `json:"imageUrl,omitempty" jsonschema:"URL of the profile image"`
	RemoveProfileImage *bool             `json:"removeProfileImage,omitempty" jsonschema:"Remove the profile image"`
	UserCustomFields   []userCustomField `json:"userCustomFields,omitempty" jsonschema:"Custom field values of the user"`
	WeekStart          string            `json:"weekStart,omitempty" enum:"MONDAY,TUESDAY,WEDNESDAY,THURSDAY,FRIDAY,SATURDAY,SUNDAY" jsonschema:"First day of the week"`
	WorkCapacity       string            `json:"workCapacity,omitempty" jsonschema:"Work capacity as ISO-8601 duration"`
	WorkingDays        []string          `json:"workingDays,omitempty" enum:"MONDAY,TUESDAY,WEDNESDAY,THURSDAY,FRIDAY,SATURDAY,SUNDAY" jsonschema:"Working days of the user"`
}

func (t *toolset) registerUser() {
	add(t, def{
		name:        "get_current_user",
		title:       "Get Current User",
		description: "Get information about the currently authenticated Clockify user",
		action:      "fetch current user",
	}, func(ctx context.Context, in getCurrentUserInput) (any, error) {
		return t.get(ctx, "/user", in)
	})

	add(t, def{
		name:        "get_workspace_users",
		title:       "Get Workspace Users",
		description: "Find all users in a workspace (defaults to active workspace)",
		action:      "fetch workspace users",
	}, func(ctx context.Context, in getWorkspaceUsersInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "users"), in, "workspaceId")
	})

	add(t, def{
		name:        "filter_workspace_users",
		title:       "Filter Workspace Users",
		description: "Filter workspace users with an extended set of criteria (roles, groups)",
		action:      "filter workspace users",
	}, func(ctx context.Context, in filterWorkspaceUsersInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "users", "info"), in, "workspaceId")
	})

	add(t, def{
		name:        "add_workspace_user",
		title:       "Add Workspace User",
		description: "Add (invite) a user to a workspace by email",
		action:      "add workspace user",
	}, func(ctx context.Context, in addWorkspaceUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		send := true
		if in.SendEmail != nil {
			send = *in.SendEmail
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPost,
			Path:   clockify.Path("workspaces", ws, "users"),
			Query:  url.Values{"send-email": {strconv.FormatBool(send)}},
			Body:   map[string]any{"email": in.Email},
		})
	})

	add(t, def{
		name:        "add_limited_users",
		title:       "Add Limited Users",
		description: "Add limited users (users without an account) to a workspace",
		action:      "add limited users",
	}, func(ctx context.Context, in addLimitedUsersInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "limited-users"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_user_status",
		title:       "Update User Status",
		description: "Activate or deactivate a user in a workspace",
		action:      "update user status",
	}, func(ctx context.Context, in updateUserStatusInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "users", user), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "remove_workspace_user",
		title:       "Remove Workspace User",
		description: "Remove a user from a workspace",
		action:      "remove workspace user",
	}, func(ctx context.Context, in removeWorkspaceUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "users", in.UserID), nil)
	})

	add(t, def{
		name:        "update_user_cost_rate",
		title:       "Update User Cost Rate",
		description: "Update a user's cost rate",
		action:      "update user cost rate",
	}, func(ctx context.Context, in userRateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "users", user, "cost-rate"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "update_user_hourly_rate",
		title:       "Update User Hourly Rate",
		description: "Update a user's billable (hourly) rate",
		action:      "update user hourly rate",
	}, func(ctx context.Context, in userRateInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "users", user, "hourly-rate"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "update_user_custom_field_value",
		title:       "Update User Custom Field Value",
		description: "Update the value of a user's custom field",
		action:      "update user custom field value",
	}, func(ctx context.Context, in updateUserCustomFieldValueInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		path := clockify.Path("workspaces", ws, "users", user, "custom-field", in.CustomFieldID, "value")
		return t.send(ctx, http.MethodPut, path, in, "workspaceId", "userId", "customFieldId")
	})

	add(t, def{
		name:        "get_user_managers",
		title:       "Get User Managers",
		description: "Find a user's team managers",
		action:      "fetch user managers",
	}, func(ctx context.Context, in getUserManagersInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "users", user, "managers"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "add_user_role",
		title:       "Add User Role",
		description: "Give a manager/admin role to a user",
		action:      "add user role",
	}, func(ctx context.Context, in userRoleInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "users", user, "roles"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "remove_user_role",
		title:       "Remove User Role",
		description: "Remove a user's manager/admin role",
		action:      "remove user role",
	}, func(ctx context.Context, in userRoleInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "users", user, "roles"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "get_user_profile",
		title:       "Get User Profile",
		description: "Get a member's profile (defaults to the authenticated user)",
		action:      "fetch user profile",
	}, func(ctx context.Context, in userRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "member-profile", user), nil)
	})

	add(t, def{
		name:        "update_user_profile",
		title:       "Update User Profile",
		description: "Update a member's profile (defaults to the authenticated user)",
		action:      "update user profile",
	}, func(ctx context.Context, in updateUserProfileInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "member-profile", user), in, "workspaceId", "userId")
	})
}
