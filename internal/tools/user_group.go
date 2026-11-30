package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type userGroupRef struct {
	Workspace
	UserGroupID string `json:"userGroupId" jsonschema:"The ID of the user group"`
}

type getUserGroupsInput struct {
	Workspace
	ProjectID           string `json:"project-id,omitempty" jsonschema:"Filter groups by project ID"`
	Name                string `json:"name,omitempty" jsonschema:"Filter groups by name"`
	SortColumn          string `json:"sort-column,omitempty" enum:"ID,NAME" jsonschema:"Column used for sorting"`
	SortOrder           string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	IncludeTeamManagers *bool  `json:"includeTeamManagers,omitempty" jsonschema:"Include team managers assigned to the user groups"`
	Paging
}

type addUserGroupInput struct {
	Workspace
	Name string `json:"name" jsonschema:"Name of the user group"`
}

type updateUserGroupInput struct {
	userGroupRef
	Name string `json:"name" jsonschema:"New name of the user group"`
}

type addUserToUserGroupInput struct {
	userGroupRef
	UserID string `json:"userId" jsonschema:"The ID of the user to add"`
}

type removeUserFromUserGroupInput struct {
	userGroupRef
	UserID string `json:"userId" jsonschema:"The ID of the user to remove"`
}

func (t *toolset) registerUserGroup() {
	add(t, def{
		name:        "get_user_groups",
		title:       "Get User Groups",
		description: "Find all user groups on a workspace",
		action:      "fetch user groups",
	}, func(ctx context.Context, in getUserGroupsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "user-groups"), in, "workspaceId")
	})

	add(t, def{
		name:        "add_user_group",
		title:       "Add User Group",
		description: "Create a new user group",
		action:      "add user group",
	}, func(ctx context.Context, in addUserGroupInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "user-groups"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_user_group",
		title:       "Update User Group",
		description: "Update (rename) a user group",
		action:      "update user group",
	}, func(ctx context.Context, in updateUserGroupInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "user-groups", in.UserGroupID), in, "workspaceId", "userGroupId")
	})

	add(t, def{
		name:        "delete_user_group",
		title:       "Delete User Group",
		description: "Delete a user group",
		action:      "delete user group",
	}, func(ctx context.Context, in userGroupRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "user-groups", in.UserGroupID), nil)
	})

	add(t, def{
		name:        "add_user_to_user_group",
		title:       "Add User To User Group",
		description: "Add a user to a user group",
		action:      "add user to user group",
	}, func(ctx context.Context, in addUserToUserGroupInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "user-groups", in.UserGroupID, "users"), in, "workspaceId", "userGroupId")
	})

	add(t, def{
		name:        "remove_user_from_user_group",
		title:       "Remove User From User Group",
		description: "Remove a user from a user group",
		action:      "remove user from user group",
	}, func(ctx context.Context, in removeUserFromUserGroupInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "user-groups", in.UserGroupID, "users", in.UserID), nil)
	})
}
