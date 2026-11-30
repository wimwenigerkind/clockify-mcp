package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type approvalPeriod struct {
	Period       string `json:"period,omitempty" enum:"WEEKLY,SEMI_MONTHLY,MONTHLY" jsonschema:"Approval period type"`
	PeriodStart  string `json:"periodStart" jsonschema:"Start of the approval period (ISO 8601 date-time)"`
	TimeViewMode string `json:"timeViewMode,omitempty" jsonschema:"Time view mode, e.g. TIME_SENSITIVE_VIEW (default) or TIME_INSENSITIVE_VIEW"`
}

type getApprovalRequestsInput struct {
	Workspace
	Status     string `json:"status,omitempty" enum:"PENDING,APPROVED,WITHDRAWN_APPROVAL" jsonschema:"Filter by approval status"`
	Types      string `json:"types,omitempty" enum:"TIMESHEET,EXPENSE,TIMESHEET_AND_EXPENSE" jsonschema:"Filter by request type"`
	SortColumn string `json:"sort-column,omitempty" enum:"ID,USER_ID,START,UPDATED_AT" jsonschema:"Column to sort by"`
	SortOrder  string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

type submitApprovalRequestInput struct {
	Workspace
	Type string `json:"type" enum:"TIMESHEET,EXPENSE" jsonschema:"Type of the entries"`
	approvalPeriod
}

type submitApprovalRequestForUserInput struct {
	Workspace
	User
	Type string `json:"type" enum:"TIMESHEET,EXPENSE,TIMESHEET_AND_EXPENSE" jsonschema:"Type of the entries"`
	approvalPeriod
}

type resubmitEntriesInput struct {
	Workspace
	Type string `json:"type,omitempty" enum:"TIMESHEET,EXPENSE" jsonschema:"Type of the entries"`
	approvalPeriod
}

type resubmitEntriesForUserInput struct {
	Workspace
	User
	Type string `json:"type,omitempty" enum:"TIMESHEET,EXPENSE" jsonschema:"Type of the entries"`
	approvalPeriod
}

type updateApprovalRequestInput struct {
	Workspace
	ApprovalRequestID string `json:"approvalRequestId" jsonschema:"The ID of the approval request"`
	State             string `json:"state" enum:"PENDING,APPROVED,WITHDRAWN_SUBMISSION,WITHDRAWN_APPROVAL,REJECTED" jsonschema:"New state of the approval request"`
	Note              string `json:"note,omitempty" jsonschema:"Optional note, e.g. a rejection reason"`
}

// sendApproval posts the period fields of in as body and timeViewMode as
// query; omit names the further path fields to keep out of the body.
func (t *toolset) sendApproval(ctx context.Context, path string, in any, omit ...string) (any, error) {
	query, err := clockify.Query(in, "workspaceId", "userId", "type", "period", "periodStart")
	if err != nil {
		return nil, err
	}
	body, err := clockify.Fields(in, append([]string{"workspaceId", "userId", "timeViewMode"}, omit...)...)
	if err != nil {
		return nil, err
	}
	return t.api.Do(ctx, clockify.Request{Method: http.MethodPost, Path: path, Query: query, Body: body})
}

func (t *toolset) registerApproval() {
	add(t, def{
		name:        "get_approval_requests",
		title:       "Get Approval Requests",
		description: "Get approval requests of a workspace",
		action:      "fetch approval requests",
	}, func(ctx context.Context, in getApprovalRequestsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "approval-requests"), in, "workspaceId")
	})

	add(t, def{
		name:        "submit_approval_request",
		title:       "Submit Approval Request",
		description: "Submit a timesheet or expenses for approval for the authenticated user",
		action:      "submit approval request",
	}, func(ctx context.Context, in submitApprovalRequestInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendApproval(ctx, clockify.Path("workspaces", ws, "approval-requests", in.Type), in, "type")
	})

	add(t, def{
		name:        "submit_approval_request_for_user",
		title:       "Submit Approval Request For User",
		description: "Submit a timesheet and/or expenses for approval on behalf of a user",
		action:      "submit approval request for user",
	}, func(ctx context.Context, in submitApprovalRequestForUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.sendApproval(ctx, clockify.Path("workspaces", ws, "approval-requests", "users", user, in.Type), in, "type")
	})

	add(t, def{
		name:        "resubmit_entries_for_approval",
		title:       "Resubmit Entries For Approval",
		description: "Resubmit rejected entries for approval for the authenticated user",
		action:      "resubmit entries for approval",
	}, func(ctx context.Context, in resubmitEntriesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendApproval(ctx, clockify.Path("workspaces", ws, "approval-requests", "resubmit-entries-for-approval"), in)
	})

	add(t, def{
		name:        "resubmit_entries_for_approval_for_user",
		title:       "Resubmit Entries For Approval For User",
		description: "Resubmit rejected entries for approval on behalf of a user",
		action:      "resubmit entries for approval for user",
	}, func(ctx context.Context, in resubmitEntriesForUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		path := clockify.Path("workspaces", ws, "approval-requests", "users", user, "resubmit-entries-for-approval")
		return t.sendApproval(ctx, path, in)
	})

	add(t, def{
		name:        "update_approval_request",
		title:       "Update Approval Request",
		description: "Approve, reject or withdraw an approval request",
		action:      "update approval request",
	}, func(ctx context.Context, in updateApprovalRequestInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		path := clockify.Path("workspaces", ws, "approval-requests", in.ApprovalRequestID)
		return t.send(ctx, http.MethodPatch, path, in, "workspaceId", "approvalRequestId")
	})
}
