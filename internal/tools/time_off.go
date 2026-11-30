package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type policyRef struct {
	Workspace
	PolicyID string `json:"policyId" jsonschema:"The ID of the time off policy"`
}

type timeOffRequestRef struct {
	policyRef
	RequestID string `json:"requestId" jsonschema:"The ID of the time off request"`
}

type userPolicyRef struct {
	policyRef
	User
}

type balanceAssignmentRef struct {
	userPolicyRef
	BalanceAssignmentID string `json:"balanceAssignmentId" jsonschema:"The ID of the balance assignment"`
}

type getTimeOffPoliciesInput struct {
	Workspace
	Name       string `json:"name,omitempty" jsonschema:"Filter policies by name (contains)"`
	Status     string `json:"status,omitempty" enum:"ACTIVE,ARCHIVED,ALL" jsonschema:"Policy status"`
	SortColumn string `json:"sort-column,omitempty" jsonschema:"Sort column"`
	SortOrder  string `json:"sort-order,omitempty" jsonschema:"Sort order"`
	Paging
}

type approval struct {
	RequiresApproval *bool    `json:"requiresApproval,omitempty" jsonschema:"Whether requests need approval"`
	SpecificMembers  *bool    `json:"specificMembers,omitempty" jsonschema:"Whether specific members approve"`
	TeamManagers     *bool    `json:"teamManagers,omitempty" jsonschema:"Whether team managers approve"`
	UserIDs          []string `json:"userIds,omitempty" jsonschema:"IDs of approving users"`
}

type automaticAccrual struct {
	Amount float64 `json:"amount" jsonschema:"Accrued amount per period"`
	Period string  `json:"period,omitempty" enum:"MONTH,YEAR" jsonschema:"Accrual period"`
}

type negativeBalance struct {
	Amount      float64 `json:"amount" jsonschema:"Maximum negative balance"`
	Period      string  `json:"period,omitempty" enum:"MONTH,YEAR" jsonschema:"Accrual period"`
	ShouldReset *bool   `json:"shouldReset,omitempty" jsonschema:"Whether the negative balance resets"`
}

// policyFields leaves out the flags that are optional on create and required
// on update.
type policyFields struct {
	Name                       string                      `json:"name" jsonschema:"Name of the policy"`
	Approve                    approval                    `json:"approve" jsonschema:"Approval settings"`
	AutomaticAccrual           *automaticAccrual           `json:"automaticAccrual,omitempty" jsonschema:"Automatic accrual settings"`
	AutomaticTimeEntryCreation *automaticTimeEntryCreation `json:"automaticTimeEntryCreation,omitempty" jsonschema:"Automatic time entry creation settings"`
	Color                      string                      `json:"color,omitempty" jsonschema:"Color of the policy (hex, e.g. #FF5722)"`
	Icon                       string                      `json:"icon,omitempty" enum:"UMBRELLA,SNOWFLAKE,FAMILY,PLANE,STETHOSCOPE,HEALTH_METRICS,CHILDCARE,LUGGAGE,MONETIZATION,CALENDAR" jsonschema:"Icon of the policy"`
	NegativeBalance            *negativeBalance            `json:"negativeBalance,omitempty" jsonschema:"Negative balance settings"`
	UserGroups                 *userGroupsFilter           `json:"userGroups,omitempty" jsonschema:"Filter describing which user groups the item is assigned to"`
	Users                      *usersFilter                `json:"users,omitempty" jsonschema:"Filter describing which users the item is assigned to"`
}

type createTimeOffPolicyInput struct {
	Workspace
	policyFields
	AllowHalfDay         *bool  `json:"allowHalfDay,omitempty" jsonschema:"Whether half days are allowed"`
	AllowNegativeBalance *bool  `json:"allowNegativeBalance,omitempty" jsonschema:"Whether a negative balance is allowed"`
	Archived             *bool  `json:"archived,omitempty" jsonschema:"Whether the policy is archived"`
	EveryoneIncludingNew *bool  `json:"everyoneIncludingNew,omitempty" jsonschema:"Whether the policy applies to everyone, including new members"`
	HasExpiration        *bool  `json:"hasExpiration,omitempty" jsonschema:"Whether the balance expires"`
	TimeUnit             string `json:"timeUnit,omitempty" enum:"DAYS,HOURS" jsonschema:"Time unit of the policy"`
}

type updateTimeOffPolicyInput struct {
	policyRef
	policyFields
	AllowHalfDay         bool   `json:"allowHalfDay" jsonschema:"Whether half days are allowed"`
	AllowNegativeBalance bool   `json:"allowNegativeBalance" jsonschema:"Whether a negative balance is allowed"`
	Archived             bool   `json:"archived" jsonschema:"Whether the policy is archived"`
	EveryoneIncludingNew bool   `json:"everyoneIncludingNew" jsonschema:"Whether the policy applies to everyone, including new members"`
	HasExpiration        bool   `json:"hasExpiration" jsonschema:"Whether the balance expires"`
	ToilSyncMethod       string `json:"toilSyncMethod,omitempty" jsonschema:"TOIL sync method"`
}

type updateTimeOffPolicyStatusInput struct {
	policyRef
	Status string `json:"status" enum:"ACTIVE,ARCHIVED,ALL" jsonschema:"New status of the policy"`
}

type getTimeOffRequestsInput struct {
	Workspace
	Start      string   `json:"start,omitempty" jsonschema:"Start date-time (ISO 8601)"`
	End        string   `json:"end,omitempty" jsonschema:"End date-time (ISO 8601)"`
	Page       *int     `json:"page,omitempty" minimum:"1" jsonschema:"Page number (default 1)"`
	PageSize   *int     `json:"pageSize,omitempty" minimum:"1" jsonschema:"Items per page"`
	Statuses   []string `json:"statuses,omitempty" enum:"PENDING,APPROVED,REJECTED,ALL" jsonschema:"Filter by request statuses"`
	UserGroups []string `json:"userGroups,omitempty" jsonschema:"Filter by user group IDs"`
	Users      []string `json:"users,omitempty" jsonschema:"Filter by user IDs"`
}

type timeOffPeriod struct {
	Period        timeOffDays `json:"period" jsonschema:"Period of the time off"`
	IsHalfDay     *bool       `json:"isHalfDay,omitempty" jsonschema:"Whether the time off is a half day"`
	HalfDayPeriod string      `json:"halfDayPeriod,omitempty" enum:"FIRST_HALF,SECOND_HALF,NOT_DEFINED" jsonschema:"Which half of the day"`
}

type timeOffDays struct {
	Days  *int   `json:"days,omitempty" minimum:"1" maximum:"999" jsonschema:"Number of days"`
	Start string `json:"start,omitempty" jsonschema:"Start date (yyyy-MM-dd)"`
	End   string `json:"end,omitempty" jsonschema:"End date (yyyy-MM-dd)"`
}

type timeOffRequestFields struct {
	Note          string        `json:"note,omitempty" jsonschema:"Note"`
	TimeOffPeriod timeOffPeriod `json:"timeOffPeriod" jsonschema:"Time off period"`
	TimeViewMode  string        `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode used to display dates"`
}

type createTimeOffRequestInput struct {
	policyRef
	timeOffRequestFields
}

type createTimeOffRequestForUserInput struct {
	userPolicyRef
	timeOffRequestFields
}

type changeTimeOffRequestStatusInput struct {
	timeOffRequestRef
	Status       string `json:"status" enum:"APPROVED,REJECTED" jsonschema:"New status of the request"`
	Note         string `json:"note,omitempty" jsonschema:"Note"`
	TimeViewMode string `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode used to display dates"`
}

type deleteTimeOffRequestInput struct {
	timeOffRequestRef
	TimeViewMode string `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode used to display dates"`
}

type balanceQuery struct {
	Sort      string `json:"sort,omitempty" enum:"USER,POLICY,USED,BALANCE,TOTAL" jsonschema:"Sort column"`
	SortOrder string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

type getTimeOffBalancesForUserInput struct {
	Workspace
	User
	balanceQuery
}

type getTimeOffBalancesForPolicyInput struct {
	policyRef
	balanceQuery
}

type dateRange struct {
	Start string `json:"start,omitempty" jsonschema:"Start date"`
	End   string `json:"end,omitempty" jsonschema:"End date"`
}

type updateTimeOffBalanceInput struct {
	policyRef
	UserIDs   []string   `json:"userIds" jsonschema:"IDs of the users whose balance is updated"`
	Value     float64    `json:"value" jsonschema:"New balance value"`
	DateRange *dateRange `json:"dateRange,omitempty" jsonschema:"Date range of the balance"`
	Note      string     `json:"note,omitempty" jsonschema:"Note"`
	Sync      *bool      `json:"sync,omitempty" jsonschema:"Whether to sync the balance"`
}

type createTimeOffBalanceAssignmentInput struct {
	policyRef
	UserIDs   []string   `json:"userIds" jsonschema:"IDs of the users receiving the balance"`
	Balance   float64    `json:"balance" jsonschema:"Assigned balance"`
	DateRange *dateRange `json:"dateRange,omitempty" jsonschema:"Date range of the balance"`
	Note      string     `json:"note,omitempty" jsonschema:"Note"`
}

type updateTimeOffBalanceAssignmentInput struct {
	balanceAssignmentRef
	BalanceChange float64    `json:"balanceChange" jsonschema:"Change of the balance"`
	DateRange     *dateRange `json:"dateRange,omitempty" jsonschema:"Date range of the balance"`
	Note          string     `json:"note,omitempty" jsonschema:"Note"`
}

type deleteTimeOffBalanceAssignmentInput struct {
	balanceAssignmentRef
	Note string `json:"note" jsonschema:"Reason for deleting the assignment"`
}

func (t *toolset) registerTimeOff() {
	add(t, def{
		name:        "get_time_off_policies",
		title:       "Get Time Off Policies",
		description: "Get time off policies on a workspace",
		action:      "fetch time off policies",
	}, func(ctx context.Context, in getTimeOffPoliciesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "time-off", "policies"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_time_off_policy",
		title:       "Get Time Off Policy",
		description: "Get a time off policy by ID",
		action:      "fetch time off policy",
	}, func(ctx context.Context, in policyRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID), nil)
	})

	add(t, def{
		name:        "create_time_off_policy",
		title:       "Create Time Off Policy",
		description: "Create a time off policy",
		action:      "create time off policy",
	}, func(ctx context.Context, in createTimeOffPolicyInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "time-off", "policies"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_time_off_policy",
		title:       "Update Time Off Policy",
		description: "Update a time off policy",
		action:      "update time off policy",
	}, func(ctx context.Context, in updateTimeOffPolicyInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID), in, "workspaceId", "policyId")
	})

	add(t, def{
		name:        "update_time_off_policy_status",
		title:       "Update Time Off Policy Status",
		description: "Change the status of a time off policy",
		action:      "update time off policy status",
	}, func(ctx context.Context, in updateTimeOffPolicyStatusInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID), in, "workspaceId", "policyId")
	})

	add(t, def{
		name:        "delete_time_off_policy",
		title:       "Delete Time Off Policy",
		description: "Delete a time off policy",
		action:      "delete time off policy",
	}, func(ctx context.Context, in policyRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID), nil)
	})

	add(t, def{
		name:        "get_time_off_requests",
		title:       "Get Time Off Requests",
		description: "Get time off requests on a workspace",
		action:      "fetch time off requests",
	}, func(ctx context.Context, in getTimeOffRequestsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "time-off", "requests"), in, "workspaceId")
	})

	add(t, def{
		name:        "create_time_off_request",
		title:       "Create Time Off Request",
		description: "Create a time off request for the authenticated user",
		action:      "create time off request",
	}, func(ctx context.Context, in createTimeOffRequestInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendTimeOffRequest(ctx, clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID, "requests"), in.timeOffRequestFields)
	})

	add(t, def{
		name:        "create_time_off_request_for_user",
		title:       "Create Time Off Request For User",
		description: "Create a time off request on behalf of a user",
		action:      "create time off request for user",
	}, func(ctx context.Context, in createTimeOffRequestForUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.sendTimeOffRequest(ctx, clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID, "users", user, "requests"), in.timeOffRequestFields)
	})

	add(t, def{
		name:        "change_time_off_request_status",
		title:       "Change Time Off Request Status",
		description: "Approve or reject a time off request",
		action:      "change time off request status",
	}, func(ctx context.Context, in changeTimeOffRequestStatusInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in, "workspaceId", "policyId", "requestId", "status", "note")
		if err != nil {
			return nil, err
		}
		body, err := clockify.Fields(in, "workspaceId", "policyId", "requestId", "timeViewMode")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPatch,
			Path:   clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID, "requests", in.RequestID),
			Query:  query,
			Body:   body,
		})
	})

	add(t, def{
		name:        "delete_time_off_request",
		title:       "Delete Time Off Request",
		description: "Delete a time off request",
		action:      "delete time off request",
	}, func(ctx context.Context, in deleteTimeOffRequestInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in, "workspaceId", "policyId", "requestId")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodDelete,
			Path:   clockify.Path("workspaces", ws, "time-off", "policies", in.PolicyID, "requests", in.RequestID),
			Query:  query,
		})
	})

	add(t, def{
		name:        "get_time_off_balances_for_user",
		title:       "Get Time Off Balances For User",
		description: "Get time off balances of a user",
		action:      "fetch time off balances for user",
	}, func(ctx context.Context, in getTimeOffBalancesForUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "time-off", "balance", "user", user), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "get_time_off_balances_for_policy",
		title:       "Get Time Off Balances For Policy",
		description: "Get time off balances for a policy",
		action:      "fetch time off balances for policy",
	}, func(ctx context.Context, in getTimeOffBalancesForPolicyInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "time-off", "balance", "policy", in.PolicyID), in, "workspaceId", "policyId")
	})

	add(t, def{
		name:        "update_time_off_balance",
		title:       "Update Time Off Balance",
		description: "Update time off balances of users in a policy",
		action:      "update time off balance",
	}, func(ctx context.Context, in updateTimeOffBalanceInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "time-off", "balance", "policy", in.PolicyID), in, "workspaceId", "policyId")
	})

	add(t, def{
		name:        "create_time_off_balance_assignment",
		title:       "Create Time Off Balance Assignment",
		description: "Create a balance assignment for users in a policy",
		action:      "create time off balance assignment",
	}, func(ctx context.Context, in createTimeOffBalanceAssignmentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		// policyId is not in the path, so it stays in the body.
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "time-off", "balance", "assignment"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_time_off_balance_assignments",
		title:       "Get Time Off Balance Assignments",
		description: "Get all balance assignments of a user in a policy",
		action:      "fetch time off balance assignments",
	}, func(ctx context.Context, in userPolicyRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "time-off", "balance", "assignment", "user", user, "policy", in.PolicyID), nil)
	})

	add(t, def{
		name:        "update_time_off_balance_assignment",
		title:       "Update Time Off Balance Assignment",
		description: "Update a balance assignment of a user in a policy",
		action:      "update time off balance assignment",
	}, func(ctx context.Context, in updateTimeOffBalanceAssignmentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "time-off", "balance", "assignment", in.BalanceAssignmentID, "user", user, "policy", in.PolicyID), in, "workspaceId", "userId", "policyId", "balanceAssignmentId")
	})

	add(t, def{
		name:        "delete_time_off_balance_assignment",
		title:       "Delete Time Off Balance Assignment",
		description: "Delete a balance assignment of a user in a policy",
		action:      "delete time off balance assignment",
	}, func(ctx context.Context, in deleteTimeOffBalanceAssignmentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "time-off", "balance", "assignment", in.BalanceAssignmentID, "user", user, "policy", in.PolicyID), in, "workspaceId", "userId", "policyId", "balanceAssignmentId")
	})
}

// sendTimeOffRequest posts a time off request; timeViewMode goes into the
// query, the rest into the body.
func (t *toolset) sendTimeOffRequest(ctx context.Context, path string, in timeOffRequestFields) (any, error) {
	query, err := clockify.Query(in, "note", "timeOffPeriod")
	if err != nil {
		return nil, err
	}
	body, err := clockify.Fields(in, "timeViewMode")
	if err != nil {
		return nil, err
	}
	return t.api.Do(ctx, clockify.Request{Method: http.MethodPost, Path: path, Query: query, Body: body})
}
