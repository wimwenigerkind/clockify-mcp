package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type toolset struct {
	api    *clockify.Client
	server *mcp.Server
}

func Register(server *mcp.Server, api *clockify.Client) {
	t := &toolset{api: api, server: server}
	t.registerWorkspace()
	t.registerUser()
	t.registerUserGroup()
	t.registerClient()
	t.registerProject()
	t.registerTask()
	t.registerTag()
	t.registerTimeEntry()
	t.registerExpense()
	t.registerInvoice()
	t.registerTemplate()
	t.registerEntity()
	t.registerReport()
	t.registerApproval()
	t.registerWebhook()
	t.registerCustomField()
	t.registerScheduling()
	t.registerHoliday()
	t.registerTimeOff()
}

type def struct {
	name        string
	title       string
	description string
	// action prefixes error messages, e.g. "fetch projects".
	action string
}

// add registers a tool whose handler returns raw JSON or any value that
// marshals to JSON; nil reports success. The input schema is inferred from
// In and tightened by the tags described in [constrain].
func add[In any](t *toolset, d def, handle func(context.Context, In) (any, error)) {
	schema, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("tool %s: %v", d.name, err))
	}
	var zero In
	if err := constrain(typeOf(zero), schema); err != nil {
		panic(fmt.Sprintf("tool %s: %v", d.name, err))
	}

	tool := &mcp.Tool{Name: d.name, Title: d.title, Description: d.description, InputSchema: schema}
	mcp.AddTool(t.server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		out, err := handle(ctx, in)
		if err != nil {
			return failure(d.action, err), nil, nil
		}
		text, err := format(out)
		if err != nil {
			return failure(d.action, err), nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})
}

func failure(action string, err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: "Failed to " + action + ": " + err.Error()}},
	}
}

func format(out any) (string, error) {
	var raw []byte
	switch v := out.(type) {
	case nil:
		raw = []byte(`{"success":true}`)
	case json.RawMessage:
		if v == nil {
			raw = []byte(`{"success":true}`)
		} else {
			raw = v
		}
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		raw = b
	}
	b, err := json.MarshalIndent(json.RawMessage(raw), "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// workspace returns id, or the active workspace of the authenticated user.
func (t *toolset) workspace(ctx context.Context, id string) (string, error) {
	if id != "" {
		return id, nil
	}
	u, err := t.api.CurrentUser(ctx)
	return u.ActiveWorkspace, err
}

// user returns id, or the id of the authenticated user.
func (t *toolset) user(ctx context.Context, id string) (string, error) {
	if id != "" {
		return id, nil
	}
	u, err := t.api.CurrentUser(ctx)
	return u.ID, err
}

func (t *toolset) get(ctx context.Context, path string, query any, omit ...string) (any, error) {
	r := clockify.Request{Path: path}
	if query != nil {
		q, err := clockify.Query(query, omit...)
		if err != nil {
			return nil, err
		}
		r.Query = q
	}
	return t.api.Do(ctx, r)
}

// send sends body as JSON. Keys in omit are path fields of the same input and
// are stripped, so a tool input can be passed on as the body unchanged.
func (t *toolset) send(ctx context.Context, method, path string, body any, omit ...string) (any, error) {
	if len(omit) > 0 {
		fields, err := clockify.Fields(body, omit...)
		if err != nil {
			return nil, err
		}
		body = fields
	}
	return t.api.Do(ctx, clockify.Request{Method: method, Path: path, Body: body})
}

// Fields shared by many tools. They are embedded, so their JSON keys sit at
// the top level of the tool input like in the Clockify API.

type Workspace struct {
	WorkspaceID string `json:"workspaceId,omitempty" jsonschema:"The ID of the workspace (optional, defaults to active workspace)"`
}

type User struct {
	UserID string `json:"userId,omitempty" jsonschema:"The ID of the user (optional, defaults to the authenticated user)"`
}

type Rate struct {
	Amount int    `json:"amount" minimum:"0" jsonschema:"Rate amount in the smallest currency unit (cents)"`
	Since  string `json:"since,omitempty" jsonschema:"Date-time (ISO 8601) from which the rate applies, e.g. 2024-01-01T00:00:00Z"`
}

type Paging struct {
	Page     *int `json:"page,omitempty" minimum:"1" jsonschema:"Page number (default 1)"`
	PageSize *int `json:"page-size,omitempty" minimum:"1" maximum:"1000" jsonschema:"Items per page"`
}
