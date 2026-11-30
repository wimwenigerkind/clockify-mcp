package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type clientRef struct {
	Workspace
	ClientID string `json:"clientId" jsonschema:"The ID of the client"`
}

type getClientsInput struct {
	Workspace
	Name       string `json:"name,omitempty" jsonschema:"Filter clients by name (partial match)"`
	Archived   *bool  `json:"archived,omitempty" jsonschema:"Filter by archived status"`
	SortColumn string `json:"sort-column,omitempty" enum:"NAME" jsonschema:"Column to sort by"`
	SortOrder  string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

type addClientInput struct {
	Workspace
	Name    string `json:"name" jsonschema:"Name of the client"`
	Address string `json:"address,omitempty" jsonschema:"Address of the client"`
	Note    string `json:"note,omitempty" jsonschema:"Note about the client"`
}

// clientArchiveOptions go into the query of update_client, the other fields
// into the body.
type clientArchiveOptions struct {
	ArchiveProjects *bool `json:"archive-projects,omitempty" jsonschema:"Also archive all projects of the client when archiving it"`
	MarkTasksAsDone *bool `json:"mark-tasks-as-done,omitempty" jsonschema:"Mark tasks of archived projects as done"`
}

type updateClientInput struct {
	clientRef
	Name     string `json:"name" jsonschema:"New name of the client"`
	Address  string `json:"address,omitempty" jsonschema:"New address of the client"`
	Note     string `json:"note,omitempty" jsonschema:"New note about the client"`
	Archived *bool  `json:"archived,omitempty" jsonschema:"Whether the client is archived"`
	clientArchiveOptions
}

func (t *toolset) registerClient() {
	add(t, def{
		name:        "get_clients_on_workspace",
		title:       "Get Clients on Workspace",
		description: "Get all clients on a workspace (defaults to active workspace)",
		action:      "fetch clients on workspace",
	}, func(ctx context.Context, in getClientsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "clients"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_client",
		title:       "Get Client",
		description: "Get a client by ID",
		action:      "fetch client",
	}, func(ctx context.Context, in clientRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "clients", in.ClientID), nil)
	})

	add(t, def{
		name:        "add_client",
		title:       "Add Client",
		description: "Create a new client on a workspace",
		action:      "add client",
	}, func(ctx context.Context, in addClientInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "clients"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_client",
		title:       "Update Client",
		description: "Update a client (name, address, note, archived status)",
		action:      "update client",
	}, func(ctx context.Context, in updateClientInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in.clientArchiveOptions)
		if err != nil {
			return nil, err
		}
		body, err := clockify.Fields(in, "workspaceId", "clientId", "archive-projects", "mark-tasks-as-done")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPut,
			Path:   clockify.Path("workspaces", ws, "clients", in.ClientID),
			Query:  query,
			Body:   body,
		})
	})

	add(t, def{
		name:        "delete_client",
		title:       "Delete Client",
		description: "Delete a client (the client must be archived first)",
		action:      "delete client",
	}, func(ctx context.Context, in clientRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "clients", in.ClientID), nil)
	})
}
