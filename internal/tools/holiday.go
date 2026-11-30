package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

// The users and user groups filters share their shape but not their
// descriptions, which name the kind of member.

type usersFilter struct {
	Contains string   `json:"contains,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN,CONTAINS_ONLY" jsonschema:"Whether the users list is included, excluded or exclusive"`
	IDs      []string `json:"ids,omitempty" jsonschema:"IDs of the users"`
	Status   string   `json:"status,omitempty" enum:"ALL,ACTIVE,INACTIVE,PENDING,DECLINED" jsonschema:"Status filter for the users"`
}

type userGroupsFilter struct {
	Contains string   `json:"contains,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN,CONTAINS_ONLY" jsonschema:"Whether the user groups list is included, excluded or exclusive"`
	IDs      []string `json:"ids,omitempty" jsonschema:"IDs of the user groups"`
	Status   string   `json:"status,omitempty" enum:"ALL,ACTIVE,INACTIVE,PENDING,DECLINED" jsonschema:"Status filter for the user groups"`
}

// automaticTimeEntryCreation is shared by holidays and time off policies.
type automaticTimeEntryCreation struct {
	Enabled         *bool           `json:"enabled,omitempty" jsonschema:"Whether time entries are created automatically"`
	DefaultEntities defaultEntities `json:"defaultEntities" jsonschema:"Default project and task for automatically created time entries"`
}

type defaultEntities struct {
	ProjectID string `json:"projectId,omitempty" jsonschema:"Default project ID"`
	TaskID    string `json:"taskId,omitempty" jsonschema:"Default task ID"`
}

type holidayRef struct {
	Workspace
	HolidayID string `json:"holidayId" jsonschema:"The ID of the holiday"`
}

type getHolidaysInput struct {
	Workspace
	AssignedTo string `json:"assigned-to,omitempty" jsonschema:"Only holidays assigned to this user ID"`
}

type getHolidaysInPeriodInput struct {
	Workspace
	AssignedTo string `json:"assigned-to" jsonschema:"ID of the user the holidays are assigned to"`
	Start      string `json:"start" jsonschema:"Start of the period (yyyy-MM-ddThh:mm:ssZ)"`
	End        string `json:"end" jsonschema:"End of the period (yyyy-MM-ddThh:mm:ssZ)"`
}

type datePeriod struct {
	StartDate string `json:"startDate" jsonschema:"Start date (yyyy-MM-dd)"`
	EndDate   string `json:"endDate" jsonschema:"End date (yyyy-MM-dd)"`
}

// holidayFields leaves out occursAnnually, which is optional on create and
// required on update.
type holidayFields struct {
	Name                       string                      `json:"name" jsonschema:"Name of the holiday"`
	DatePeriod                 datePeriod                  `json:"datePeriod" jsonschema:"Period of the holiday"`
	AutomaticTimeEntryCreation *automaticTimeEntryCreation `json:"automaticTimeEntryCreation,omitempty" jsonschema:"Automatic time entry creation settings"`
	Color                      string                      `json:"color,omitempty" jsonschema:"Color of the holiday (hex, e.g. #FF5722)"`
	EveryoneIncludingNew       *bool                       `json:"everyoneIncludingNew,omitempty" jsonschema:"Whether the holiday applies to everyone, including new members"`
	UserGroups                 *userGroupsFilter           `json:"userGroups,omitempty" jsonschema:"Filter describing which user groups the item is assigned to"`
	Users                      *usersFilter                `json:"users,omitempty" jsonschema:"Filter describing which users the item is assigned to"`
}

type createHolidayInput struct {
	Workspace
	holidayFields
	OccursAnnually *bool `json:"occursAnnually,omitempty" jsonschema:"Whether the holiday repeats every year"`
}

type updateHolidayInput struct {
	holidayRef
	holidayFields
	OccursAnnually bool `json:"occursAnnually" jsonschema:"Whether the holiday repeats every year"`
}

func (t *toolset) registerHoliday() {
	add(t, def{
		name:        "get_holidays",
		title:       "Get Holidays",
		description: "Get holidays on a workspace",
		action:      "fetch holidays",
	}, func(ctx context.Context, in getHolidaysInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "holidays"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_holidays_in_period",
		title:       "Get Holidays In Period",
		description: "Get holidays assigned to a user within a specific period",
		action:      "fetch holidays in period",
	}, func(ctx context.Context, in getHolidaysInPeriodInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "holidays", "in-period"), in, "workspaceId")
	})

	add(t, def{
		name:        "create_holiday",
		title:       "Create Holiday",
		description: "Create a holiday on a workspace",
		action:      "create holiday",
	}, func(ctx context.Context, in createHolidayInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "holidays"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_holiday",
		title:       "Update Holiday",
		description: "Update a holiday on a workspace",
		action:      "update holiday",
	}, func(ctx context.Context, in updateHolidayInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "holidays", in.HolidayID), in, "workspaceId", "holidayId")
	})

	add(t, def{
		name:        "delete_holiday",
		title:       "Delete Holiday",
		description: "Delete a holiday from a workspace",
		action:      "delete holiday",
	}, func(ctx context.Context, in holidayRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "holidays", in.HolidayID), nil)
	})
}
