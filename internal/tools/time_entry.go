package tools

import (
	"context"
	"net/http"
	"net/url"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type timeEntryRef struct {
	Workspace
	TimeEntryID string `json:"timeEntryId" jsonschema:"The ID of the time entry"`
}

type timeEntryCustomField struct {
	CustomFieldID string `json:"customFieldId" jsonschema:"The ID of the custom field"`
	SourceType    string `json:"sourceType,omitempty" enum:"WORKSPACE,PROJECT,TIMEENTRY" jsonschema:"Custom field value source type"`
	Value         any    `json:"value" jsonschema:"The value of the custom field"`
}

type timeEntryCustomAttribute struct {
	Name      string `json:"name" jsonschema:"Custom attribute name"`
	Namespace string `json:"namespace" jsonschema:"Custom attribute namespace"`
	Value     string `json:"value" jsonschema:"Custom attribute value"`
}

// timeEntryBody holds the body fields shared by creating and updating time
// entries; start differs between them and is declared by each.
type timeEntryBody struct {
	Billable     *bool                  `json:"billable,omitempty" jsonschema:"Whether the time entry is billable"`
	CustomFields []timeEntryCustomField `json:"customFields,omitempty" jsonschema:"Values for time entry custom fields"`
	Description  string                 `json:"description,omitempty" jsonschema:"Description of the time entry"`
	End          string                 `json:"end,omitempty" jsonschema:"End date (ISO 8601 format)"`
	ProjectID    string                 `json:"projectId,omitempty" jsonschema:"The ID of the project"`
	TagIDs       []string               `json:"tagIds,omitempty" jsonschema:"Array of tag IDs"`
	TaskID       string                 `json:"taskId,omitempty" jsonschema:"The ID of the task"`
	Type         string                 `json:"type,omitempty" enum:"REGULAR,BREAK" jsonschema:"Time entry type"`
}

type newTimeEntryBody struct {
	timeEntryBody
	CustomAttributes []timeEntryCustomAttribute `json:"customAttributes,omitempty" jsonschema:"Custom attributes of the time entry"`
	Start            string                     `json:"start,omitempty" jsonschema:"Start date (ISO 8601 format); omit to start a timer"`
}

type getTimeEntriesInput struct {
	Workspace
	User
	Description     string   `json:"description,omitempty" jsonschema:"Filter by description (contains)"`
	Start           string   `json:"start,omitempty" jsonschema:"Start date (ISO 8601 format)"`
	End             string   `json:"end,omitempty" jsonschema:"End date (ISO 8601 format)"`
	Project         string   `json:"project,omitempty" jsonschema:"Filter by project ID"`
	Task            string   `json:"task,omitempty" jsonschema:"Filter by task ID"`
	Tags            []string `json:"tags,omitempty" jsonschema:"Filter by tag IDs"`
	ProjectRequired *bool    `json:"project-required,omitempty" jsonschema:"Only return entries that have a project"`
	TaskRequired    *bool    `json:"task-required,omitempty" jsonschema:"Only return entries that have a task"`
	Hydrated        *bool    `json:"hydrated,omitempty" jsonschema:"Include additional information (project, task, tags) in the response"`
	InProgress      *bool    `json:"in-progress,omitempty" jsonschema:"Only return the running timer (true) or exclude it (false)"`
	GetWeekBefore   string   `json:"get-week-before,omitempty" jsonschema:"Return the last entry before this date (ISO 8601 format)"`
	TimeViewMode    string   `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode"`
	Paging
}

type getTimeEntryInput struct {
	timeEntryRef
	Hydrated *bool `json:"hydrated,omitempty" jsonschema:"Include additional information (project, task, tags) in the response"`
}

type getTimeEntriesByIDsInput struct {
	Workspace
	TimeEntryIDs []string `json:"timeEntryIds" jsonschema:"The IDs of the time entries"`
	Hydrated     *bool    `json:"hydrated,omitempty" jsonschema:"Include additional information (project, task, tags) in the response"`
}

type getInProgressTimeEntriesInput struct {
	Workspace
	Paging
}

type addTimeEntryInput struct {
	Workspace
	newTimeEntryBody
}

// addTimeEntryForUserQuery holds the fields of add_time_entry_for_user that
// go into the query; the rest of the input is the body.
type addTimeEntryForUserQuery struct {
	FromEntry    string `json:"from-entry,omitempty" jsonschema:"ID of a time entry to copy from"`
	TimeViewMode string `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode"`
}

type addTimeEntryForUserInput struct {
	Workspace
	User
	addTimeEntryForUserQuery
	newTimeEntryBody
}

type updateTimeEntryInput struct {
	timeEntryRef
	timeEntryBody
	Start string `json:"start" jsonschema:"Start date (ISO 8601 format)"`
}

type deleteUserTimeEntriesInput struct {
	Workspace
	User
	TimeEntryIDs []string `json:"timeEntryIds" jsonschema:"The IDs of the time entries to delete"`
}

type duplicateTimeEntryInput struct {
	timeEntryRef
	User
	TimeViewMode string `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode"`
}

type stopRunningTimerInput struct {
	Workspace
	User
	End string `json:"end" jsonschema:"End date (ISO 8601 format)"`
}

type bulkTimeEntry struct {
	ID string `json:"id" jsonschema:"The ID of the time entry"`
	timeEntryBody
	Start string `json:"start,omitempty" jsonschema:"Start date (ISO 8601 format)"`
}

type bulkEditTimeEntriesInput struct {
	Workspace
	User
	Hydrated     *bool           `json:"hydrated,omitempty" jsonschema:"Include additional information (project, task, tags) in the response"`
	TimeViewMode string          `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode"`
	TimeEntries  []bulkTimeEntry `json:"timeEntries" jsonschema:"The time entries to edit"`
}

type markTimeEntriesInvoicedInput struct {
	Workspace
	TimeEntryIDs []string `json:"timeEntryIds" jsonschema:"The IDs of the time entries"`
	Invoiced     bool     `json:"invoiced" jsonschema:"Whether the time entries are invoiced"`
}

func (t *toolset) registerTimeEntry() {
	add(t, def{
		name:        "get_time_entries",
		title:       "Get Time Entries",
		description: "Get time entries of a user on a workspace, optionally filtered",
		action:      "fetch time entries",
	}, func(ctx context.Context, in getTimeEntriesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "user", user, "time-entries"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "get_time_entry",
		title:       "Get Time Entry",
		description: "Get a specific time entry by ID",
		action:      "fetch time entry",
	}, func(ctx context.Context, in getTimeEntryInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "time-entries", in.TimeEntryID), in, "workspaceId", "timeEntryId")
	})

	add(t, def{
		name:        "get_time_entries_by_ids",
		title:       "Get Multiple Time Entries",
		description: "Get multiple time entries on a workspace by their IDs",
		action:      "fetch time entries",
	}, func(ctx context.Context, in getTimeEntriesByIDsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "time-entries", "batch"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_in_progress_time_entries",
		title:       "Get In-Progress Time Entries",
		description: "Get all running (in-progress) time entries on a workspace",
		action:      "fetch in-progress time entries",
	}, func(ctx context.Context, in getInProgressTimeEntriesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "time-entries", "status", "in-progress"), in, "workspaceId")
	})

	add(t, def{
		name:        "add_time_entry",
		title:       "Add Time Entry",
		description: "Add a time entry for the authenticated user. Omit end to start a running timer.",
		action:      "add time entry",
	}, func(ctx context.Context, in addTimeEntryInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "time-entries"), in.newTimeEntryBody)
	})

	add(t, def{
		name:        "add_time_entry_for_user",
		title:       "Add Time Entry For User",
		description: "Add a time entry for another user on a workspace",
		action:      "add time entry for user",
	}, func(ctx context.Context, in addTimeEntryForUserInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in.addTimeEntryForUserQuery)
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPost,
			Path:   clockify.Path("workspaces", ws, "user", user, "time-entries"),
			Query:  query,
			Body:   in.newTimeEntryBody,
		})
	})

	add(t, def{
		name:        "update_time_entry",
		title:       "Update Time Entry",
		description: "Update a time entry on a workspace",
		action:      "update time entry",
	}, func(ctx context.Context, in updateTimeEntryInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "time-entries", in.TimeEntryID), in, "workspaceId", "timeEntryId")
	})

	add(t, def{
		name:        "delete_time_entry",
		title:       "Delete Time Entry",
		description: "Delete a time entry from a workspace",
		action:      "delete time entry",
	}, func(ctx context.Context, in timeEntryRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "time-entries", in.TimeEntryID), nil)
	})

	add(t, def{
		name:        "delete_user_time_entries",
		title:       "Delete User Time Entries",
		description: "Delete multiple time entries of a user on a workspace",
		action:      "delete time entries",
	}, func(ctx context.Context, in deleteUserTimeEntriesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodDelete,
			Path:   clockify.Path("workspaces", ws, "user", user, "time-entries"),
			Query:  url.Values{"time-entry-ids": in.TimeEntryIDs},
		})
	})

	add(t, def{
		name:        "duplicate_time_entry",
		title:       "Duplicate Time Entry",
		description: "Duplicate a time entry of a user",
		action:      "duplicate time entry",
	}, func(ctx context.Context, in duplicateTimeEntryInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in, "workspaceId", "userId", "timeEntryId")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPost,
			Path:   clockify.Path("workspaces", ws, "user", user, "time-entries", in.TimeEntryID, "duplicate"),
			Query:  query,
		})
	})

	add(t, def{
		name:        "stop_running_timer",
		title:       "Stop Running Timer",
		description: "Stop the currently running timer of a user",
		action:      "stop running timer",
	}, func(ctx context.Context, in stopRunningTimerInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "user", user, "time-entries"), in, "workspaceId", "userId")
	})

	add(t, def{
		name:        "bulk_edit_time_entries",
		title:       "Bulk Edit Time Entries",
		description: "Edit multiple time entries of a user at once",
		action:      "bulk edit time entries",
	}, func(ctx context.Context, in bulkEditTimeEntriesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		user, err := t.user(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		query, err := clockify.Query(in, "workspaceId", "userId", "timeEntries")
		if err != nil {
			return nil, err
		}
		return t.api.Do(ctx, clockify.Request{
			Method: http.MethodPut,
			Path:   clockify.Path("workspaces", ws, "user", user, "time-entries"),
			Query:  query,
			Body:   in.TimeEntries,
		})
	})

	add(t, def{
		name:        "mark_time_entries_invoiced",
		title:       "Mark Time Entries Invoiced",
		description: "Mark time entries as invoiced or not invoiced",
		action:      "mark time entries as invoiced",
	}, func(ctx context.Context, in markTimeEntriesInvoicedInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "time-entries", "invoiced"), in, "workspaceId")
	})
}
