package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type webhookRef struct {
	Workspace
	WebhookID string `json:"webhookId" jsonschema:"The ID of the webhook"`
}

type getWebhooksInput struct {
	Workspace
	Type string `json:"type,omitempty" enum:"USER_CREATED,SYSTEM,ADDON" jsonschema:"Filter by webhook type"`
}

type getAddonWebhooksInput struct {
	Workspace
	AddonID string `json:"addonId" jsonschema:"The ID of the addon"`
}

type webhookFields struct {
	Name              string   `json:"name" minLength:"2" maxLength:"30" jsonschema:"Webhook name (2-30 characters)"`
	URL               string   `json:"url" jsonschema:"Endpoint URL that receives the webhook calls"`
	WebhookEvent      string   `json:"webhookEvent" jsonschema:"Event that triggers the webhook, e.g. NEW_TIME_ENTRY, NEW_PROJECT, TIMER_STOPPED"`
	TriggerSourceType string   `json:"triggerSourceType" enum:"PROJECT_ID,USER_ID,TAG_ID,TASK_ID,WORKSPACE_ID,ASSIGNMENT_ID,EXPENSE_ID" jsonschema:"Type of the trigger source IDs"`
	TriggerSource     []string `json:"triggerSource" jsonschema:"IDs of the trigger sources"`
}

type addWebhookInput struct {
	Workspace
	webhookFields
}

type updateWebhookInput struct {
	webhookRef
	webhookFields
}

type getWebhookLogsInput struct {
	webhookRef
	Page         *int   `json:"page,omitempty" minimum:"0" jsonschema:"Page number (default 0)"`
	Size         *int   `json:"size,omitempty" minimum:"1" jsonschema:"Page size (default 50)"`
	From         string `json:"from,omitempty" jsonschema:"Start of the range (ISO 8601 date-time)"`
	To           string `json:"to,omitempty" jsonschema:"End of the range (ISO 8601 date-time)"`
	SortByNewest *bool  `json:"sortByNewest,omitempty" jsonschema:"Sort newest logs first"`
	Status       string `json:"status,omitempty" enum:"ALL,SUCCEEDED,FAILED" jsonschema:"Filter by status"`
}

type getWebhookStatusesInput struct {
	webhookRef
	Page     *int     `json:"page,omitempty" minimum:"0" jsonschema:"Page number (default 0)"`
	Size     *int     `json:"size,omitempty" minimum:"1" jsonschema:"Page size (default 50)"`
	Statuses []string `json:"statuses,omitempty" enum:"SUCCEEDED,RETRYING,FAILED" jsonschema:"Filter by delivery statuses"`
}

func (t *toolset) registerWebhook() {
	add(t, def{
		name:        "get_webhooks",
		title:       "Get Webhooks",
		description: "Get all webhooks of a workspace",
		action:      "fetch webhooks",
	}, func(ctx context.Context, in getWebhooksInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "webhooks"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_addon_webhooks",
		title:       "Get Addon Webhooks",
		description: "Get all webhooks of an addon in a workspace",
		action:      "fetch addon webhooks",
	}, func(ctx context.Context, in getAddonWebhooksInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "addons", in.AddonID, "webhooks"), nil)
	})

	add(t, def{
		name:        "get_webhook",
		title:       "Get Webhook",
		description: "Get a webhook by ID",
		action:      "fetch webhook",
	}, func(ctx context.Context, in webhookRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "webhooks", in.WebhookID), nil)
	})

	add(t, def{
		name:        "add_webhook",
		title:       "Add Webhook",
		description: "Create a webhook in a workspace",
		action:      "create webhook",
	}, func(ctx context.Context, in addWebhookInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "webhooks"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_webhook",
		title:       "Update Webhook",
		description: "Update a webhook",
		action:      "update webhook",
	}, func(ctx context.Context, in updateWebhookInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "webhooks", in.WebhookID), in, "workspaceId", "webhookId")
	})

	add(t, def{
		name:        "delete_webhook",
		title:       "Delete Webhook",
		description: "Delete a webhook",
		action:      "delete webhook",
	}, func(ctx context.Context, in webhookRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "webhooks", in.WebhookID), nil)
	})

	add(t, def{
		name:        "get_webhook_logs",
		title:       "Get Webhook Logs",
		description: "Get delivery logs of a webhook",
		action:      "fetch webhook logs",
	}, func(ctx context.Context, in getWebhookLogsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		// Paging goes into the query, the filters into the body.
		query, err := clockify.Query(in, "workspaceId", "webhookId", "from", "to", "sortByNewest", "status")
		if err != nil {
			return nil, err
		}
		body, err := clockify.Fields(in, "workspaceId", "webhookId", "page", "size")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPost,
			Path:   clockify.Path("workspaces", ws, "webhooks", in.WebhookID, "logs"),
			Query:  query,
			Body:   body,
		})
	})

	add(t, def{
		name:        "get_webhook_statuses",
		title:       "Get Webhook Statuses",
		description: "Get delivery statuses of a webhook",
		action:      "fetch webhook statuses",
	}, func(ctx context.Context, in getWebhookStatusesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "webhooks", in.WebhookID, "statuses"), in, "workspaceId", "webhookId")
	})

	add(t, def{
		name:        "regenerate_webhook_token",
		title:       "Regenerate Webhook Token",
		description: "Generate a new webhook token and invalidate the previous one",
		action:      "regenerate webhook token",
	}, func(ctx context.Context, in webhookRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "webhooks", in.WebhookID, "token"), nil)
	})
}
