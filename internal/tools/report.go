package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

// containsFilter is shared by every "Filter by ..." field, so the ids
// description cannot name what is filtered; the field's own description does.
type containsFilter struct {
	IDs             []string `json:"ids,omitempty" jsonschema:"IDs to filter by"`
	Contains        string   `json:"contains,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN,CONTAINS_ONLY" jsonschema:"How the IDs are matched"`
	Status          string   `json:"status,omitempty" jsonschema:"Status filter, e.g. ACTIVE, ARCHIVED, ALL"`
	NumberOfFilters *int     `json:"numberOfFilters,omitempty" jsonschema:"Number of filters applied"`
}

type customFieldFilter struct {
	CustomFieldID   string `json:"customFieldId" jsonschema:"ID of the custom field"`
	Value           any    `json:"value,omitempty" jsonschema:"Value to match"`
	NumberCondition string `json:"numberCondition,omitempty" enum:"EQUAL,NOT_EQUAL,LESS_THAN,GREATER_THAN,LESS_THAN_OR_EQUAL,GREATER_THAN_OR_EQUAL" jsonschema:"Condition for number custom fields"`
	EmptyFilter     *bool  `json:"emptyFilter,omitempty" jsonschema:"Match empty values only"`
}

// reportFilter holds the filter fields shared by all time entry and team
// reports except the date range, which is required in a report and optional
// in the filter of a shared report.
type reportFilter struct {
	DateRangeType      string              `json:"dateRangeType,omitempty" enum:"ABSOLUTE,TODAY,YESTERDAY,THIS_WEEK,LAST_WEEK,THIS_MONTH,LAST_MONTH,THIS_YEAR,LAST_YEAR" jsonschema:"Date range type"`
	AmountShown        string              `json:"amountShown,omitempty" enum:"EARNED,COST,PROFIT,HIDE_AMOUNT,EXPORT" jsonschema:"Which amount to show"`
	Amounts            []string            `json:"amounts,omitempty" jsonschema:"Amounts to include, e.g. EARNED, COST, PROFIT"`
	Billable           *bool               `json:"billable,omitempty" jsonschema:"Filter by billable"`
	ApprovalState      string              `json:"approvalState,omitempty" enum:"APPROVED,UNAPPROVED,ALL" jsonschema:"Approval state"`
	InvoicingState     string              `json:"invoicingState,omitempty" enum:"INVOICED,UNINVOICED,ALL" jsonschema:"Invoicing state"`
	Description        string              `json:"description,omitempty" jsonschema:"Filter by entry description"`
	WithoutDescription *bool               `json:"withoutDescription,omitempty" jsonschema:"Only entries without description"`
	Clients            *containsFilter     `json:"clients,omitempty" jsonschema:"Filter by clients"`
	Projects           *containsFilter     `json:"projects,omitempty" jsonschema:"Filter by projects"`
	Tasks              *containsFilter     `json:"tasks,omitempty" jsonschema:"Filter by tasks"`
	Tags               *containsFilter     `json:"tags,omitempty" jsonschema:"Filter by tags"`
	Users              *containsFilter     `json:"users,omitempty" jsonschema:"Filter by users"`
	UserGroups         *containsFilter     `json:"userGroups,omitempty" jsonschema:"Filter by user groups"`
	CustomFields       []customFieldFilter `json:"customFields,omitempty" jsonschema:"Custom field filters"`
	UserCustomFields   []customFieldFilter `json:"userCustomFields,omitempty" jsonschema:"User custom field filters"`
	Currencies         *containsFilter     `json:"currencies,omitempty" jsonschema:"Filter by currencies"`
	Rounding           *bool               `json:"rounding,omitempty" jsonschema:"Round durations"`
	ZoomLevel          string              `json:"zoomLevel,omitempty" enum:"WEEK,MONTH,YEAR" jsonschema:"Zoom level"`
	TimeZone           string              `json:"timeZone,omitempty" jsonschema:"Time zone, e.g. Europe/Berlin"`
	UserLocale         string              `json:"userLocale,omitempty" jsonschema:"Locale, e.g. en_GB"`
	ExportType         string              `json:"exportType,omitempty" enum:"JSON,JSON_V1,PDF,CSV,XLSX,ZIP" jsonschema:"Export format (default JSON)"`
	SortOrder          string              `json:"sortOrder,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
}

type reportInput struct {
	Workspace
	DateRangeStart string `json:"dateRangeStart" jsonschema:"Start of the date range (ISO 8601 date-time)"`
	DateRangeEnd   string `json:"dateRangeEnd" jsonschema:"End of the date range (ISO 8601 date-time)"`
	reportFilter
}

// reportPaging is the camelCase paging of report bodies, unlike the
// page-size query parameter of [Paging].
type reportPaging struct {
	Page     *int `json:"page,omitempty" minimum:"1" jsonschema:"Page number"`
	PageSize *int `json:"pageSize,omitempty" minimum:"1" maximum:"1000" jsonschema:"Items per page"`
}

type summaryFilter struct {
	Groups           []string `json:"groups" jsonschema:"Grouping levels, e.g. PROJECT, USER, CLIENT, TASK, TAG, DATE, TIMEENTRY"`
	SortColumn       string   `json:"sortColumn,omitempty" jsonschema:"Column to sort by, e.g. GROUP, DURATION, AMOUNT"`
	SummaryChartType string   `json:"summaryChartType,omitempty" jsonschema:"Chart type, e.g. BILLABILITY"`
}

type detailedOptions struct {
	Totals string `json:"totals,omitempty" jsonschema:"Totals mode, e.g. CALCULATE"`
}

type detailedFilter struct {
	reportPaging
	SortColumn  string           `json:"sortColumn,omitempty" jsonschema:"Column to sort by, e.g. ID, DESCRIPTION, USER, DURATION, DATE"`
	Options     *detailedOptions `json:"options,omitempty" jsonschema:"Additional options"`
	AuditFilter map[string]any   `json:"auditFilter,omitempty" jsonschema:"Audit filter (e.g. changed entries)"`
}

type weeklyFilter struct {
	Group    string `json:"group" jsonschema:"Primary grouping, e.g. USER, PROJECT, TAG"`
	Subgroup string `json:"subgroup,omitempty" jsonschema:"Secondary grouping"`
}

type attendanceFilter struct {
	reportPaging
	SortColumn string `json:"sortColumn,omitempty" jsonschema:"Column to sort by"`
}

type summaryReportInput struct {
	reportInput
	SummaryFilter summaryFilter `json:"summaryFilter" jsonschema:"Summary report grouping"`
}

type detailedReportInput struct {
	reportInput
	DetailedFilter *detailedFilter `json:"detailedFilter,omitempty" jsonschema:"Detailed report options (pagination and sorting)"`
}

type weeklyReportInput struct {
	reportInput
	WeeklyFilter weeklyFilter `json:"weeklyFilter" jsonschema:"Weekly report grouping"`
}

type attendanceReportInput struct {
	reportInput
	AttendanceFilter *attendanceFilter `json:"attendanceFilter,omitempty" jsonschema:"Attendance report options (pagination and sorting)"`
}

type expenseReportInput struct {
	Workspace
	DateRangeStart string          `json:"dateRangeStart" jsonschema:"Start of the date range (ISO 8601 date-time)"`
	DateRangeEnd   string          `json:"dateRangeEnd" jsonschema:"End of the date range (ISO 8601 date-time)"`
	DateRangeType  string          `json:"dateRangeType,omitempty" jsonschema:"Date range type, e.g. ABSOLUTE, THIS_MONTH"`
	ApprovalState  string          `json:"approvalState,omitempty" enum:"APPROVED,UNAPPROVED,ALL" jsonschema:"Approval state"`
	InvoicingState string          `json:"invoicingState,omitempty" enum:"INVOICED,UNINVOICED,ALL" jsonschema:"Invoicing state"`
	Billable       *bool           `json:"billable,omitempty" jsonschema:"Filter by billable"`
	Note           string          `json:"note,omitempty" jsonschema:"Filter by expense note"`
	Categories     *containsFilter `json:"categories,omitempty" jsonschema:"Filter by expense categories"`
	Clients        *containsFilter `json:"clients,omitempty" jsonschema:"Filter by clients"`
	Projects       *containsFilter `json:"projects,omitempty" jsonschema:"Filter by projects"`
	Tasks          *containsFilter `json:"tasks,omitempty" jsonschema:"Filter by tasks"`
	Users          *containsFilter `json:"users,omitempty" jsonschema:"Filter by users"`
	UserGroups     *containsFilter `json:"userGroups,omitempty" jsonschema:"Filter by user groups"`
	Currency       *containsFilter `json:"currency,omitempty" jsonschema:"Filter by currencies"`
	SortColumn     string          `json:"sortColumn,omitempty" enum:"ID,PROJECT,USER,CATEGORY,DATE,AMOUNT" jsonschema:"Column to sort by"`
	SortOrder      string          `json:"sortOrder,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	ExportType     string          `json:"exportType,omitempty" enum:"JSON,JSON_V1,PDF,CSV,XLSX,ZIP" jsonschema:"Export type"`
	TimeZone       string          `json:"timeZone,omitempty" jsonschema:"Time zone, e.g. Europe/Berlin"`
	UserLocale     string          `json:"userLocale,omitempty" jsonschema:"Locale, e.g. en_GB"`
	reportPaging
}

type auditLogAuthors struct {
	AuthorIDs []string `json:"authorIds,omitempty" jsonschema:"IDs of the authors"`
	Contains  string   `json:"contains,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN" jsonschema:"Match mode"`
}

type auditLogInput struct {
	Workspace
	Start    string           `json:"start,omitempty" jsonschema:"Start of the period (ISO 8601 date-time)"`
	End      string           `json:"end,omitempty" jsonschema:"End of the period (ISO 8601 date-time)"`
	Actions  []string         `json:"actions,omitempty" jsonschema:"Audit actions to include, e.g. CREATE_PROJECT, UPDATE_TASK, DELETE_TAG"`
	Authors  *auditLogAuthors `json:"authors,omitempty" jsonschema:"Filter by authors"`
	Page     *int             `json:"page,omitempty" minimum:"1" jsonschema:"Page number"`
	PageSize *int             `json:"page-size,omitempty" minimum:"1" maximum:"1000" jsonschema:"Items per page"`
}

type getSharedReportsInput struct {
	Workspace
	Paging
}

type getSharedReportInput struct {
	SharedReportID string `json:"sharedReportId" jsonschema:"The ID of the shared report"`
	ExportType     string `json:"exportType,omitempty" enum:"JSON,JSON_V1,PDF,CSV,XLSX,ZIP" jsonschema:"Export format (default JSON)"`
	Page           *int   `json:"page,omitempty" minimum:"1" jsonschema:"Page number (default 1)"`
	PageSize       *int   `json:"pageSize,omitempty" minimum:"1" maximum:"1000" jsonschema:"Items per page"`
}

type sharedReportFilter struct {
	DateRangeStart string `json:"dateRangeStart,omitempty" jsonschema:"Start of the date range (ISO 8601 date-time)"`
	DateRangeEnd   string `json:"dateRangeEnd,omitempty" jsonschema:"End of the date range (ISO 8601 date-time)"`
	reportFilter
	SummaryFilter *summaryFilter `json:"summaryFilter,omitempty" jsonschema:"Summary report grouping"`
	WeeklyFilter  *weeklyFilter  `json:"weeklyFilter,omitempty" jsonschema:"Weekly report grouping"`
}

type sharedReport struct {
	Name                string              `json:"name" jsonschema:"Name of the shared report"`
	Type                string              `json:"type,omitempty" enum:"DETAILED,WEEKLY,SUMMARY" jsonschema:"Report type (required when creating)"`
	IsPublic            *bool               `json:"isPublic,omitempty" jsonschema:"Whether the report is public"`
	FixedDate           *bool               `json:"fixedDate,omitempty" jsonschema:"Whether the date range is fixed"`
	VisibleToUsers      []string            `json:"visibleToUsers,omitempty" jsonschema:"IDs of users the report is visible to"`
	VisibleToUserGroups []string            `json:"visibleToUserGroups,omitempty" jsonschema:"IDs of user groups the report is visible to"`
	Filter              *sharedReportFilter `json:"filter,omitempty" jsonschema:"Report filter"`
}

type sharedReportRef struct {
	Workspace
	SharedReportID string `json:"sharedReportId" jsonschema:"The ID of the shared report"`
}

type addSharedReportInput struct {
	Workspace
	sharedReport
}

type updateSharedReportInput struct {
	sharedReportRef
	sharedReport
}

// getReports and sendReports are [toolset.get] and [toolset.send] against the
// Reports API, which has its own base URL.
func (t *toolset) getReports(ctx context.Context, path string, query any, omit ...string) (any, error) {
	q, err := clockify.Query(query, omit...)
	if err != nil {
		return nil, err
	}
	return t.api.Do(ctx, clockify.Request{Path: path, Query: q, API: clockify.Reports})
}

func (t *toolset) sendReports(ctx context.Context, method, path string, body any, omit ...string) (any, error) {
	if len(omit) > 0 {
		fields, err := clockify.Fields(body, omit...)
		if err != nil {
			return nil, err
		}
		body = fields
	}
	return t.api.Do(ctx, clockify.Request{Method: method, Path: path, Body: body, API: clockify.Reports})
}

func (t *toolset) registerReport() {
	add(t, def{
		name:        "get_summary_report",
		title:       "Summary Report",
		description: "Generate a summary report for a workspace (Reports API)",
		action:      "generate summary report",
	}, func(ctx context.Context, in summaryReportInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPost, clockify.Path("workspaces", ws, "reports", "summary"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_detailed_report",
		title:       "Detailed Report",
		description: "Generate a detailed report for a workspace (Reports API)",
		action:      "generate detailed report",
	}, func(ctx context.Context, in detailedReportInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPost, clockify.Path("workspaces", ws, "reports", "detailed"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_weekly_report",
		title:       "Weekly Report",
		description: "Generate a weekly report for a workspace (Reports API)",
		action:      "generate weekly report",
	}, func(ctx context.Context, in weeklyReportInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPost, clockify.Path("workspaces", ws, "reports", "weekly"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_attendance_report",
		title:       "Attendance Report",
		description: "Generate a attendance report for a workspace (Reports API)",
		action:      "generate attendance report",
	}, func(ctx context.Context, in attendanceReportInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPost, clockify.Path("workspaces", ws, "reports", "attendance"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_expense_report",
		title:       "Get Expense Report",
		description: "Generate an expense report for a workspace (Reports API)",
		action:      "generate expense report",
	}, func(ctx context.Context, in expenseReportInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPost, clockify.Path("workspaces", ws, "reports", "expenses", "detailed"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_audit_log",
		title:       "Get Audit Log",
		description: "Generate an audit log report for a workspace (Reports API)",
		action:      "generate audit log",
	}, func(ctx context.Context, in auditLogInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPost, clockify.Path("workspaces", ws, "audit-log"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_shared_reports",
		title:       "Get Shared Reports",
		description: "Get all shared reports of the authenticated user in a workspace",
		action:      "fetch shared reports",
	}, func(ctx context.Context, in getSharedReportsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.getReports(ctx, clockify.Path("workspaces", ws, "shared-reports"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_shared_report",
		title:       "Generate Shared Report",
		description: "Generate a shared report by ID",
		action:      "generate shared report",
	}, func(ctx context.Context, in getSharedReportInput) (any, error) {
		return t.getReports(ctx, clockify.Path("shared-reports", in.SharedReportID), in, "sharedReportId")
	})

	add(t, def{
		name:        "add_shared_report",
		title:       "Add Shared Report",
		description: "Create a shared report in a workspace",
		action:      "create shared report",
	}, func(ctx context.Context, in addSharedReportInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPost, clockify.Path("workspaces", ws, "shared-reports"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_shared_report",
		title:       "Update Shared Report",
		description: "Update a shared report",
		action:      "update shared report",
	}, func(ctx context.Context, in updateSharedReportInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodPut, clockify.Path("workspaces", ws, "shared-reports", in.SharedReportID), in, "workspaceId", "sharedReportId")
	})

	add(t, def{
		name:        "delete_shared_report",
		title:       "Delete Shared Report",
		description: "Delete a shared report",
		action:      "delete shared report",
	}, func(ctx context.Context, in sharedReportRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.sendReports(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "shared-reports", in.SharedReportID), nil)
	})
}
