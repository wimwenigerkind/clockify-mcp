package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type customFieldRef struct {
	Workspace
	CustomFieldID string `json:"customFieldId" jsonschema:"The ID of the custom field"`
}

type projectCustomFieldRef struct {
	projectRef
	CustomFieldID string `json:"customFieldId" jsonschema:"The ID of the custom field"`
}

type getCustomFieldsInput struct {
	Workspace
	Name       string `json:"name,omitempty" jsonschema:"Filter custom fields by name (contains)"`
	Status     string `json:"status,omitempty" enum:"INACTIVE,VISIBLE,INVISIBLE" jsonschema:"Status of the custom field"`
	EntityType string `json:"entity-type,omitempty" jsonschema:"Filter custom fields by entity type (e.g. TIMEENTRY, USER)"`
}

type customFieldBody struct {
	Name                  string   `json:"name" jsonschema:"Name of the custom field"`
	AllowedValues         []string `json:"allowedValues,omitempty" jsonschema:"Allowed values (for dropdown custom fields)"`
	Description           string   `json:"description,omitempty" jsonschema:"Description of the custom field"`
	OnlyAdminCanEdit      *bool    `json:"onlyAdminCanEdit,omitempty" jsonschema:"Whether only admins can edit the field"`
	Placeholder           string   `json:"placeholder,omitempty" jsonschema:"Placeholder text of the custom field"`
	WorkspaceDefaultValue any      `json:"workspaceDefaultValue,omitempty" jsonschema:"Value of the custom field; its shape depends on the custom field type"`
}

type createCustomFieldInput struct {
	Workspace
	customFieldBody
	Type       string `json:"type" enum:"TXT,NUMBER,DROPDOWN_SINGLE,DROPDOWN_MULTIPLE,CHECKBOX,LINK" jsonschema:"Type of the custom field"`
	EntityType string `json:"entityType,omitempty" enum:"TIMEENTRY,USER" jsonschema:"Entity the custom field applies to"`
	Status     string `json:"status,omitempty" enum:"INACTIVE,VISIBLE,INVISIBLE" jsonschema:"Status of the custom field"`
}

type updateCustomFieldInput struct {
	customFieldRef
	customFieldBody
	Type     string `json:"type,omitempty" enum:"TXT,NUMBER,DROPDOWN_SINGLE,DROPDOWN_MULTIPLE,CHECKBOX,LINK" jsonschema:"Type of the custom field"`
	Required *bool  `json:"required,omitempty" jsonschema:"Whether the custom field is required"`
	Status   string `json:"status,omitempty" enum:"INACTIVE,VISIBLE,INVISIBLE" jsonschema:"Status of the custom field"`
}

type getProjectCustomFieldsInput struct {
	projectRef
	Status     string `json:"status,omitempty" enum:"INACTIVE,VISIBLE,INVISIBLE" jsonschema:"Status of the custom field"`
	EntityType string `json:"entity-type,omitempty" jsonschema:"Filter custom fields by entity type (e.g. TIMEENTRY, USER)"`
}

type updateProjectCustomFieldInput struct {
	projectCustomFieldRef
	DefaultValue any    `json:"defaultValue,omitempty" jsonschema:"Value of the custom field; its shape depends on the custom field type"`
	Status       string `json:"status,omitempty" enum:"INACTIVE,VISIBLE,INVISIBLE" jsonschema:"Status of the custom field"`
}

type setUserCustomFieldValueInput struct {
	customFieldRef
	User
	Value any `json:"value,omitempty" jsonschema:"Value of the custom field; its shape depends on the custom field type"`
}

func (t *toolset) registerCustomField() {
	add(t, def{
		name:        "get_custom_fields",
		title:       "Get Custom Fields",
		description: "Get custom fields on a workspace",
		action:      "fetch custom fields",
	}, func(ctx context.Context, in getCustomFieldsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "custom-fields"), in, "workspaceId")
	})

	add(t, def{
		name:        "create_custom_field",
		title:       "Create Custom Field",
		description: "Create a custom field on a workspace",
		action:      "create custom field",
	}, func(ctx context.Context, in createCustomFieldInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "custom-fields"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_custom_field",
		title:       "Update Custom Field",
		description: "Update a custom field on a workspace",
		action:      "update custom field",
	}, func(ctx context.Context, in updateCustomFieldInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "custom-fields", in.CustomFieldID), in, "workspaceId", "customFieldId")
	})

	add(t, def{
		name:        "delete_custom_field",
		title:       "Delete Custom Field",
		description: "Delete a custom field from a workspace",
		action:      "delete custom field",
	}, func(ctx context.Context, in customFieldRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "custom-fields", in.CustomFieldID), nil)
	})

	add(t, def{
		name:        "get_project_custom_fields",
		title:       "Get Project Custom Fields",
		description: "Get custom fields on a project",
		action:      "fetch project custom fields",
	}, func(ctx context.Context, in getProjectCustomFieldsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "projects", in.ProjectID, "custom-fields"), in, "workspaceId", "projectId")
	})

	add(t, def{
		name:        "update_project_custom_field",
		title:       "Update Project Custom Field",
		description: "Update the default value or status of a custom field on a project",
		action:      "update project custom field",
	}, func(ctx context.Context, in updateProjectCustomFieldInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "projects", in.ProjectID, "custom-fields", in.CustomFieldID), in, "workspaceId", "projectId", "customFieldId")
	})

	add(t, def{
		name:        "remove_project_custom_field",
		title:       "Remove Project Custom Field",
		description: "Remove a custom field from a project",
		action:      "remove project custom field",
	}, func(ctx context.Context, in projectCustomFieldRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "projects", in.ProjectID, "custom-fields", in.CustomFieldID), nil)
	})

	add(t, def{
		name:        "set_user_custom_field_value",
		title:       "Set User Custom Field Value",
		description: "Update a user's custom field value",
		action:      "set user custom field value",
	}, func(ctx context.Context, in setUserCustomFieldValueInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "users", user, "custom-field", in.CustomFieldID, "value"), in, "workspaceId", "userId", "customFieldId")
	})
}
