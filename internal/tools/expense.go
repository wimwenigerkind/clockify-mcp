package tools

import (
	"context"
	"net/http"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type expenseRef struct {
	Workspace
	ExpenseID string `json:"expenseId" jsonschema:"The ID of the expense"`
}

type expenseCategoryRef struct {
	Workspace
	CategoryID string `json:"categoryId" jsonschema:"The ID of the expense category"`
}

type getExpensesInput struct {
	Workspace
	UserID string `json:"user-id,omitempty" jsonschema:"Filter by the user ID linked to the expense"`
	Paging
}

type expenseFields struct {
	Amount     float64 `json:"amount" jsonschema:"Expense amount"`
	Billable   *bool   `json:"billable,omitempty" jsonschema:"Whether the expense is billable"`
	CategoryID string  `json:"categoryId" jsonschema:"The ID of the expense category"`
	Date       string  `json:"date" jsonschema:"Expense date (yyyy-MM-ddThh:mm:ssZ)"`
	File       string  `json:"file" jsonschema:"Receipt file content"`
	Notes      string  `json:"notes,omitempty" jsonschema:"Notes for the expense"`
	ProjectID  string  `json:"projectId" jsonschema:"The ID of the project"`
	TaskID     string  `json:"taskId,omitempty" jsonschema:"The ID of the task"`
	UserID     string  `json:"userId" jsonschema:"The ID of the user the expense belongs to"`
}

type addExpenseInput struct {
	Workspace
	expenseFields
}

type updateExpenseInput struct {
	expenseRef
	expenseFields
	ChangeFields []string `json:"changeFields" enum:"USER,DATE,PROJECT,TASK,CATEGORY,NOTES,AMOUNT,BILLABLE,FILE" jsonschema:"The fields of the expense to change"`
}

type getExpenseCategoriesInput struct {
	Workspace
	SortColumn string `json:"sort-column,omitempty" enum:"NAME" jsonschema:"Column to sort by"`
	SortOrder  string `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Archived   *bool  `json:"archived,omitempty" jsonschema:"Filter by archived state"`
	Name       string `json:"name,omitempty" jsonschema:"Filter by name"`
	Paging
}

type expenseCategoryFields struct {
	HasUnitPrice *bool  `json:"hasUnitPrice,omitempty" jsonschema:"Whether the category has a unit price"`
	Name         string `json:"name" jsonschema:"Name of the expense category"`
	PriceInCents *int   `json:"priceInCents,omitempty" jsonschema:"Unit price in cents"`
	Unit         string `json:"unit,omitempty" jsonschema:"Unit of the expense category"`
}

type addExpenseCategoryInput struct {
	Workspace
	expenseCategoryFields
}

type updateExpenseCategoryInput struct {
	expenseCategoryRef
	expenseCategoryFields
}

type archiveExpenseCategoryInput struct {
	expenseCategoryRef
	Archived bool `json:"archived" jsonschema:"Whether to archive the category"`
}

func (t *toolset) registerExpense() {
	add(t, def{
		name:        "get_expenses",
		title:       "Get Expenses",
		description: "Get all expenses on a workspace",
		action:      "fetch expenses",
	}, func(ctx context.Context, in getExpensesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "expenses"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_expense",
		title:       "Get Expense",
		description: "Get an expense by ID",
		action:      "fetch expense",
	}, func(ctx context.Context, in expenseRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "expenses", in.ExpenseID), nil)
	})

	add(t, def{
		name:        "add_expense",
		title:       "Add Expense",
		description: "Create an expense",
		action:      "add expense",
	}, func(ctx context.Context, in addExpenseInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "expenses"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_expense",
		title:       "Update Expense",
		description: "Update an expense",
		action:      "update expense",
	}, func(ctx context.Context, in updateExpenseInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "expenses", in.ExpenseID), in, "workspaceId", "expenseId")
	})

	add(t, def{
		name:        "delete_expense",
		title:       "Delete Expense",
		description: "Delete an expense",
		action:      "delete expense",
	}, func(ctx context.Context, in expenseRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "expenses", in.ExpenseID), nil)
	})

	add(t, def{
		name:        "get_expense_categories",
		title:       "Get Expense Categories",
		description: "Get all expense categories on a workspace",
		action:      "fetch expense categories",
	}, func(ctx context.Context, in getExpenseCategoriesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "expenses", "categories"), in, "workspaceId")
	})

	add(t, def{
		name:        "add_expense_category",
		title:       "Add Expense Category",
		description: "Add an expense category",
		action:      "add expense category",
	}, func(ctx context.Context, in addExpenseCategoryInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "expenses", "categories"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_expense_category",
		title:       "Update Expense Category",
		description: "Update an expense category",
		action:      "update expense category",
	}, func(ctx context.Context, in updateExpenseCategoryInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "expenses", "categories", in.CategoryID), in, "workspaceId", "categoryId")
	})

	add(t, def{
		name:        "archive_expense_category",
		title:       "Archive Expense Category",
		description: "Archive or unarchive an expense category",
		action:      "archive expense category",
	}, func(ctx context.Context, in archiveExpenseCategoryInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "expenses", "categories", in.CategoryID, "status"), in, "workspaceId", "categoryId")
	})

	add(t, def{
		name:        "delete_expense_category",
		title:       "Delete Expense Category",
		description: "Delete an expense category",
		action:      "delete expense category",
	}, func(ctx context.Context, in expenseCategoryRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "expenses", "categories", in.CategoryID), nil)
	})
}
