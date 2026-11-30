package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type tagRef struct {
	Workspace
	TagID string `json:"tagId" jsonschema:"The ID of the tag"`
}

type getTagsInput struct {
	Workspace
	Name             string   `json:"name,omitempty" jsonschema:"Filter tags by name"`
	StrictNameSearch *bool    `json:"strict-name-search,omitempty" jsonschema:"Only return tags whose name exactly matches the name filter"`
	ExcludedIDs      []string `json:"excludedIds,omitempty" jsonschema:"Tag IDs to exclude"`
	Archived         *bool    `json:"archived,omitempty" jsonschema:"Filter by archived status"`
	SortColumn       string   `json:"sort-column,omitempty" enum:"NAME" jsonschema:"Column to sort by"`
	SortOrder        string   `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

type addTagInput struct {
	Workspace
	Name string `json:"name" jsonschema:"Name of the tag"`
}

type updateTagInput struct {
	tagRef
	Name     string `json:"name" jsonschema:"New name of the tag"`
	Archived *bool  `json:"archived,omitempty" jsonschema:"Whether the tag is archived"`
}

func (t *toolset) registerTag() {
	add(t, def{
		name:        "get_tags_on_workspace",
		title:       "Get Tags on Workspace",
		description: "Get all tags on a workspace (defaults to active workspace)",
		action:      "fetch tags on workspace",
	}, func(ctx context.Context, in getTagsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "tags"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_tag",
		title:       "Get Tag",
		description: "Get a tag by ID",
		action:      "fetch tag",
	}, func(ctx context.Context, in tagRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "tags", in.TagID), nil)
	})

	add(t, def{
		name:        "add_tag",
		title:       "Add Tag",
		description: "Create a new tag on a workspace",
		action:      "add tag",
	}, func(ctx context.Context, in addTagInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "tags"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_tag",
		title:       "Update Tag",
		description: "Update a tag (name, archived status)",
		action:      "update tag",
	}, func(ctx context.Context, in updateTagInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "tags", in.TagID), in, "workspaceId", "tagId")
	})

	add(t, def{
		name:        "delete_tag",
		title:       "Delete Tag",
		description: "Delete a tag",
		action:      "delete tag",
	}, func(ctx context.Context, in tagRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "tags", in.TagID), nil)
	})
}
