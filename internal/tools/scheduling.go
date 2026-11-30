package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type assignmentRef struct {
	Workspace
	AssignmentID string `json:"assignmentId" jsonschema:"The ID of the assignment"`
}

type seriesUpdate struct {
	SeriesUpdateOption string `json:"seriesUpdateOption,omitempty" enum:"THIS_ONE,THIS_AND_FOLLOWING,ALL" jsonschema:"Which assignments of the recurring series are affected"`
}

type schedulePeriod struct {
	Start string `json:"start" jsonschema:"Start date (yyyy-MM-ddThh:mm:ssZ)"`
	End   string `json:"end" jsonschema:"End date (yyyy-MM-ddThh:mm:ssZ)"`
}

type schedulingUserFilter struct {
	Contains   string   `json:"contains,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN,CONTAINS_ONLY" jsonschema:"Whether the listed IDs are included, excluded or exclusive"`
	IDs        []string `json:"ids,omitempty" jsonschema:"User IDs"`
	SourceType string   `json:"sourceType,omitempty" enum:"USER_GROUP" jsonschema:"Source type of the IDs"`
	Status     string   `json:"status,omitempty" enum:"PENDING,ACTIVE,DECLINED,INACTIVE,ALL" jsonschema:"Status filter"`
	Statuses   []string `json:"statuses,omitempty" enum:"PENDING,ACTIVE,DECLINED,INACTIVE,ALL" jsonschema:"Status filters"`
}

type schedulingUserGroupFilter struct {
	Contains string   `json:"contains,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN,CONTAINS_ONLY" jsonschema:"Whether the listed IDs are included, excluded or exclusive"`
	IDs      []string `json:"ids,omitempty" jsonschema:"User group IDs"`
	Status   string   `json:"status,omitempty" enum:"PENDING,ACTIVE,DECLINED,INACTIVE,ALL" jsonschema:"Status filter"`
}

type scheduledTotalsFilter struct {
	Start        string `json:"start" jsonschema:"Start date-time (ISO 8601)"`
	End          string `json:"end" jsonschema:"End date-time (ISO 8601)"`
	Page         *int   `json:"page,omitempty" minimum:"1" jsonschema:"Page number (default 1)"`
	PageSize     *int   `json:"pageSize,omitempty" minimum:"1" jsonschema:"Items per page"`
	Search       string `json:"search,omitempty" jsonschema:"Search term"`
	StatusFilter string `json:"statusFilter,omitempty" enum:"PUBLISHED,UNPUBLISHED,ALL" jsonschema:"Filter assignments by publish status"`
}

type recurrence struct {
	Frequency            string `json:"frequency,omitempty" enum:"NONE,WEEKLY,MONTHLY" jsonschema:"Recurring frequency"`
	Interval             *int   `json:"interval,omitempty" jsonschema:"Repeat every N frequency units"`
	MonthlyRecurringType string `json:"monthlyRecurringType,omitempty" enum:"FIXED_DAY,WEEK_POSITION" jsonschema:"Monthly recurring type"`
	Occurrences          *int   `json:"occurrences,omitempty" jsonschema:"Number of occurrences"`
	RecurringEndType     string `json:"recurringEndType,omitempty" enum:"UNTIL_DATE,AFTER_OCCURRENCES" jsonschema:"How the recurrence ends"`
	Repeat               *bool  `json:"repeat,omitempty" jsonschema:"Whether the assignment repeats"`
	Until                string `json:"until,omitempty" jsonschema:"End date-time of the recurrence (ISO 8601)"`
	Weeks                *int   `json:"weeks,omitempty" jsonschema:"Number of weeks"`
}

type assignmentDetails struct {
	Billable              *bool  `json:"billable,omitempty" jsonschema:"Whether the assignment is billable"`
	IncludeNonWorkingDays *bool  `json:"includeNonWorkingDays,omitempty" jsonschema:"Whether non-working days are included"`
	Note                  string `json:"note,omitempty" jsonschema:"Note of the assignment"`
	StartTime             string `json:"startTime,omitempty" jsonschema:"Start time of the assignment (HH:mm:ss)"`
	TaskID                string `json:"taskId,omitempty" jsonschema:"Task ID"`
}

type getAllAssignmentsInput struct {
	Workspace
	Name string `json:"name,omitempty" jsonschema:"Filter assignments by name"`
	schedulePeriod
	SortColumn string `json:"sort-column,omitempty" enum:"PROJECT,USER,ID" jsonschema:"Sort column"`
	SortOrder  string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

type getScheduledProjectTotalsInput struct {
	Workspace
	Search string `json:"search,omitempty" jsonschema:"Search term for projects and clients by name"`
	schedulePeriod
	Paging
}

type filteredScheduledProjectTotalsInput struct {
	Workspace
	scheduledTotalsFilter
}

type scheduledTotalsForProjectInput struct {
	Workspace
	ProjectID string `json:"projectId" jsonschema:"The ID of the project"`
	schedulePeriod
}

type scheduledUserTotalsInput struct {
	Workspace
	scheduledTotalsFilter
	UserFilter      *schedulingUserFilter      `json:"userFilter,omitempty" jsonschema:"Filter by users"`
	UserGroupFilter *schedulingUserGroupFilter `json:"userGroupFilter,omitempty" jsonschema:"Filter by user groups"`
}

type scheduledTotalsForUserInput struct {
	Workspace
	User
	schedulePeriod
	Paging
}

type publishAssignmentsInput struct {
	Workspace
	Start           string                     `json:"start" jsonschema:"Start date-time (ISO 8601)"`
	End             string                     `json:"end" jsonschema:"End date-time (ISO 8601)"`
	NotifyUsers     *bool                      `json:"notifyUsers,omitempty" jsonschema:"Whether users are notified"`
	Search          string                     `json:"search,omitempty" jsonschema:"Search term"`
	UserFilter      *schedulingUserFilter      `json:"userFilter,omitempty" jsonschema:"Filter by users"`
	UserGroupFilter *schedulingUserGroupFilter `json:"userGroupFilter,omitempty" jsonschema:"Filter by user groups"`
	ViewType        string                     `json:"viewType,omitempty" enum:"PROJECTS,TEAM,ALL" jsonschema:"View type"`
}

type createAssignmentInput struct {
	Workspace
	UserID      string  `json:"userId" jsonschema:"ID of the assigned user"`
	ProjectID   string  `json:"projectId" jsonschema:"ID of the project"`
	Start       string  `json:"start" jsonschema:"Start date-time (ISO 8601)"`
	End         string  `json:"end" jsonschema:"End date-time (ISO 8601)"`
	HoursPerDay float64 `json:"hoursPerDay" jsonschema:"Scheduled hours per day"`
	assignmentDetails
	RecurringAssignment *recurrence `json:"recurringAssignment,omitempty" jsonschema:"Recurrence settings"`
}

type updateAssignmentInput struct {
	assignmentRef
	Start       string   `json:"start" jsonschema:"Start date-time (ISO 8601)"`
	End         string   `json:"end" jsonschema:"End date-time (ISO 8601)"`
	HoursPerDay *float64 `json:"hoursPerDay,omitempty" jsonschema:"Scheduled hours per day"`
	assignmentDetails
	seriesUpdate
}

type deleteAssignmentInput struct {
	assignmentRef
	seriesUpdate
}

type assignmentRecurringPeriodInput struct {
	assignmentRef
	recurrence
}

type copyAssignmentInput struct {
	assignmentRef
	UserID string `json:"userId" jsonschema:"ID of the user receiving the copy"`
	seriesUpdate
}

func (t *toolset) registerScheduling() {
	add(t, def{
		name:        "get_all_assignments",
		title:       "Get All Assignments",
		description: "Get all scheduled assignments in a period",
		action:      "fetch assignments",
	}, func(ctx context.Context, in getAllAssignmentsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "scheduling", "assignments", "all"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_scheduled_project_totals",
		title:       "Get Scheduled Project Totals",
		description: "Get scheduled assignment totals per project in a period",
		action:      "fetch scheduled project totals",
	}, func(ctx context.Context, in getScheduledProjectTotalsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "scheduling", "assignments", "projects", "totals"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_filtered_scheduled_project_totals",
		title:       "Get Filtered Scheduled Project Totals",
		description: "Get scheduled assignment totals per project in a period, filtered by status",
		action:      "fetch filtered scheduled project totals",
	}, func(ctx context.Context, in filteredScheduledProjectTotalsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "scheduling", "assignments", "projects", "totals"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_scheduled_totals_for_project",
		title:       "Get Scheduled Totals For Project",
		description: "Get scheduled assignment totals for a single project in a period",
		action:      "fetch scheduled totals for project",
	}, func(ctx context.Context, in scheduledTotalsForProjectInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "scheduling", "assignments", "projects", "totals", in.ProjectID), in, "workspaceId", "projectId")
	})

	add(t, def{
		name:        "get_scheduled_user_totals",
		title:       "Get Scheduled User Totals",
		description: "Get the total of users' scheduled capacity in a period, with user filters",
		action:      "fetch scheduled user totals",
	}, func(ctx context.Context, in scheduledUserTotalsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "scheduling", "assignments", "user-filter", "totals"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_scheduled_totals_for_user",
		title:       "Get Scheduled Totals For User",
		description: "Get the scheduled capacity of a single user in a period",
		action:      "fetch scheduled totals for user",
	}, func(ctx context.Context, in scheduledTotalsForUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "scheduling", "assignments", "users", user, "totals"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "publish_assignments",
		title:       "Publish Assignments",
		description: "Publish scheduled assignments in a period",
		action:      "publish assignments",
	}, func(ctx context.Context, in publishAssignmentsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "scheduling", "assignments", "publish"), in, "workspaceId")
	})

	add(t, def{
		name:        "create_assignment",
		title:       "Create Assignment",
		description: "Create a scheduled assignment, optionally recurring",
		action:      "create assignment",
	}, func(ctx context.Context, in createAssignmentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "scheduling", "assignments", "recurring"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_assignment",
		title:       "Update Assignment",
		description: "Update a scheduled assignment",
		action:      "update assignment",
	}, func(ctx context.Context, in updateAssignmentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "scheduling", "assignments", "recurring", in.AssignmentID), in, "workspaceId", "assignmentId")
	})

	add(t, def{
		name:        "delete_assignment",
		title:       "Delete Assignment",
		description: "Delete a scheduled assignment",
		action:      "delete assignment",
	}, func(ctx context.Context, in deleteAssignmentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in.seriesUpdate)
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodDelete,
			Path:   clockify.Path("workspaces", ws, "scheduling", "assignments", "recurring", in.AssignmentID),
			Query:  query,
		})
	})

	add(t, def{
		name:        "update_assignment_recurring_period",
		title:       "Update Assignment Recurring Period",
		description: "Change the recurring period of an assignment series",
		action:      "update assignment recurring period",
	}, func(ctx context.Context, in assignmentRecurringPeriodInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "scheduling", "assignments", "series", in.AssignmentID), in, "workspaceId", "assignmentId")
	})

	add(t, def{
		name:        "copy_assignment",
		title:       "Copy Assignment",
		description: "Copy a scheduled assignment to a user",
		action:      "copy assignment",
	}, func(ctx context.Context, in copyAssignmentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "scheduling", "assignments", in.AssignmentID, "copy"), in, "workspaceId", "assignmentId")
	})
}
