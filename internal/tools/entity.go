package tools

import (
	"context"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type getEntitiesInput struct {
	Workspace
	Type  []string `json:"type" minItems:"1" jsonschema:"Entity types to include, e.g. TIME_ENTRY, PROJECT, TASK, CLIENT, TAG"`
	Start string   `json:"start,omitempty" jsonschema:"Start of the period (ISO 8601 date-time)"`
	End   string   `json:"end,omitempty" jsonschema:"End of the period (ISO 8601 date-time)"`
	Page  *int     `json:"page,omitempty" minimum:"1" jsonschema:"Page number"`
	Limit *int     `json:"limit,omitempty" minimum:"1" jsonschema:"Maximum number of items"`
}

func (t *toolset) registerEntity() {
	for _, change := range []struct{ kind, label string }{
		{"created", "Created"},
		{"updated", "Updated"},
		{"deleted", "Deleted"},
	} {
		add(t, def{
			name:        "get_" + change.kind + "_entities",
			title:       "Get " + change.label + " Entities",
			description: "Get entities " + change.kind + " in a workspace within a period (experimental)",
			action:      "fetch " + change.kind + " entities",
		}, func(ctx context.Context, in getEntitiesInput) (any, error) {
			ws, err := t.workspace(ctx, in.WorkspaceID)
			if err != nil {
				return nil, err
			}
			return t.get(ctx, clockify.Path("workspaces", ws, "entities", change.kind), in, "workspaceId")
		})
	}
}
