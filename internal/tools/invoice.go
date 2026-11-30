package tools

import (
	"context"
	"net/http"
	"strconv"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
)

type invoiceRef struct {
	Workspace
	InvoiceID string `json:"invoiceId" jsonschema:"The ID of the invoice"`
}

type getInvoicesInput struct {
	Workspace
	Statuses   []string `json:"statuses,omitempty" enum:"UNSENT,SENT,PAID,PARTIALLY_PAID,VOID,OVERDUE" jsonschema:"Filter by invoice statuses"`
	SortColumn string   `json:"sort-column,omitempty" enum:"ID,CLIENT,DUE_ON,ISSUE_DATE,AMOUNT,BALANCE" jsonschema:"Column to sort by"`
	SortOrder  string   `json:"sort-order,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
	Paging
}

type idFilter struct {
	Contains string   `json:"contains,omitempty" enum:"CONTAINS,DOES_NOT_CONTAIN,CONTAINS_ONLY" jsonschema:"Filter type"`
	IDs      []string `json:"ids,omitempty" jsonschema:"Filter IDs"`
}

type clientFilter struct {
	idFilter
	Status string `json:"status,omitempty" enum:"ACTIVE,ARCHIVED,ALL" jsonschema:"Filter clients by status"`
}

type projectFilter struct {
	idFilter
	Status string `json:"status,omitempty" enum:"ACTIVE,ARCHIVED,ALL" jsonschema:"Filter projects by status"`
}

type issueDateRange struct {
	Start string `json:"issue-date-start,omitempty" jsonschema:"Start date (yyyy-MM-dd)"`
	End   string `json:"issue-date-end,omitempty" jsonschema:"End date (yyyy-MM-dd)"`
}

// The filter endpoint takes paging and sorting in the body with camel-case
// keys, so Paging is not embedded here.
type filterInvoicesInput struct {
	Workspace
	Clients            *clientFilter   `json:"clients,omitempty" jsonschema:"Client filter"`
	Companies          *idFilter       `json:"companies,omitempty" jsonschema:"Company filter"`
	ExactAmount        *int            `json:"exactAmount,omitempty" jsonschema:"Exact invoice amount"`
	ExactBalance       *int            `json:"exactBalance,omitempty" jsonschema:"Exact invoice balance"`
	GreaterThanAmount  *int            `json:"greaterThanAmount,omitempty" jsonschema:"Minimum invoice amount"`
	GreaterThanBalance *int            `json:"greaterThanBalance,omitempty" jsonschema:"Minimum invoice balance"`
	LessThanAmount     *int            `json:"lessThanAmount,omitempty" jsonschema:"Maximum invoice amount"`
	LessThanBalance    *int            `json:"lessThanBalance,omitempty" jsonschema:"Maximum invoice balance"`
	InvoiceNumber      string          `json:"invoiceNumber,omitempty" jsonschema:"Text contained in the invoice number"`
	IssueDate          *issueDateRange `json:"issueDate,omitempty" jsonschema:"Issue date range"`
	Statuses           []string        `json:"statuses,omitempty" enum:"UNSENT,SENT,PAID,PARTIALLY_PAID,VOID,OVERDUE" jsonschema:"Filter by invoice statuses"`
	StrictSearch       *bool           `json:"strictSearch,omitempty" jsonschema:"Search the invoice number by exact match only"`
	Page               *int            `json:"page,omitempty" minimum:"1" jsonschema:"Page number (default 1)"`
	PageSize           *int            `json:"pageSize,omitempty" minimum:"1" maximum:"1000" jsonschema:"Items per page"`
	SortColumn         string          `json:"sortColumn,omitempty" enum:"ID,CLIENT,DUE_ON,ISSUE_DATE,AMOUNT,BALANCE" jsonschema:"Column to sort by"`
	SortOrder          string          `json:"sortOrder,omitempty" enum:"ASCENDING,DESCENDING" jsonschema:"Sort order"`
}

type addInvoiceInput struct {
	Workspace
	ClientID     string `json:"clientId" jsonschema:"The ID of the client"`
	Currency     string `json:"currency" jsonschema:"Currency of the invoice"`
	DueDate      string `json:"dueDate" jsonschema:"Due date (yyyy-MM-ddThh:mm:ssZ)"`
	IssuedDate   string `json:"issuedDate" jsonschema:"Issued date (yyyy-MM-ddThh:mm:ssZ)"`
	Number       string `json:"number" jsonschema:"Invoice number"`
	TimeViewMode string `json:"timeViewMode,omitempty" enum:"TIME_SENSITIVE_VIEW,AGGREGATED_TIME_VIEW" jsonschema:"Time view mode"`
}

type updateInvoiceInput struct {
	invoiceRef
	ClientID          string  `json:"clientId,omitempty" jsonschema:"The ID of the client"`
	CompanyID         string  `json:"companyId,omitempty" jsonschema:"The ID of the company"`
	Currency          string  `json:"currency" jsonschema:"Currency of the invoice"`
	DiscountPercent   float64 `json:"discountPercent" jsonschema:"Discount in percent"`
	DueDate           string  `json:"dueDate" jsonschema:"Due date (yyyy-MM-ddThh:mm:ssZ)"`
	IssuedDate        string  `json:"issuedDate" jsonschema:"Issued date (yyyy-MM-ddThh:mm:ssZ)"`
	Note              string  `json:"note,omitempty" jsonschema:"Invoice note"`
	Number            string  `json:"number" jsonschema:"Invoice number"`
	Subject           string  `json:"subject,omitempty" jsonschema:"Invoice subject"`
	Tax2Percent       float64 `json:"tax2Percent" jsonschema:"Tax 2 in percent"`
	TaxPercent        float64 `json:"taxPercent" jsonschema:"Tax in percent"`
	TaxType           string  `json:"taxType,omitempty" enum:"COMPOUND,SIMPLE,NONE" jsonschema:"Taxation type"`
	VisibleZeroFields string  `json:"visibleZeroFields,omitempty" enum:"TAX,TAX_2,DISCOUNT" jsonschema:"Zero value field that stays visible"`
}

type exportInvoiceInput struct {
	invoiceRef
	UserLocale string `json:"userLocale" jsonschema:"Locale for the export, e.g. \"en\""`
}

type changeInvoiceStatusInput struct {
	invoiceRef
	InvoiceStatus string `json:"invoiceStatus" enum:"UNSENT,SENT,PAID,PARTIALLY_PAID,VOID,OVERDUE" jsonschema:"The status to set"`
}

type addInvoiceItemInput struct {
	invoiceRef
	ApplyTaxes  string `json:"applyTaxes" enum:"TAX1,TAX2,TAX1TAX2,NONE" jsonschema:"Taxes applied to the item"`
	Description string `json:"description" jsonschema:"Item description"`
	ItemType    string `json:"itemType" jsonschema:"Item type, e.g. \"Service\""`
	Quantity    int    `json:"quantity" jsonschema:"Item quantity"`
	UnitPrice   int    `json:"unitPrice" jsonschema:"Item unit price"`
}

type importInvoiceItemsInput struct {
	invoiceRef
	From                            string        `json:"from" jsonschema:"Start of the period (yyyy-MM-ddThh:mm:ssZ)"`
	To                              string        `json:"to" jsonschema:"End of the period (yyyy-MM-ddThh:mm:ssZ)"`
	ImportExpenses                  bool          `json:"importExpenses" jsonschema:"Also import billable expenses"`
	ProjectFilter                   projectFilter `json:"projectFilter" jsonschema:"Project filter for imported items"`
	RoundTimeEntryDuration          *bool         `json:"roundTimeEntryDuration,omitempty" jsonschema:"Round imported durations to 15 minutes"`
	TimeEntryGroupType              string        `json:"timeEntryGroupType" enum:"SINGLE_ITEM,GROUPED,DETAILED" jsonschema:"Time entry group type"`
	TimeEntryPrimaryGroupBy         string        `json:"timeEntryPrimaryGroupBy,omitempty" enum:"USER,PROJECT,DATE" jsonschema:"Primary group field for GROUPED time entries"`
	TimeEntrySecondaryGroupBy       string        `json:"timeEntrySecondaryGroupBy,omitempty" enum:"PROJECT,USER,TASK,DATE,DESCRIPTION,NONE" jsonschema:"Secondary group field for GROUPED time entries"`
	TimeEntryFieldsForDetailedGroup []string      `json:"timeEntryFieldsForDetailedGroup,omitempty" enum:"PROJECT,TASK,TAGS,DESCRIPTION,DATE,USER" jsonschema:"Fields to include for DETAILED time entries"`
	ExpensesGroupType               string        `json:"expensesGroupType,omitempty" enum:"GROUPED,DETAILED" jsonschema:"Expense group type"`
	ExpensesGroupBy                 string        `json:"expensesGroupBy,omitempty" enum:"CATEGORY,PROJECT,USER" jsonschema:"Group field for GROUPED expenses"`
	ExpenseFieldsForDetailedGroup   []string      `json:"expenseFieldsForDetailedGroup,omitempty" enum:"PROJECT,TASK,CATEGORY,NOTE,DATE,USER" jsonschema:"Fields to include for DETAILED expenses"`
}

type deleteInvoiceItemInput struct {
	invoiceRef
	Order int `json:"order" jsonschema:"The order (position) of the item in the invoice"`
}

type getInvoicePaymentsInput struct {
	invoiceRef
	Paging
}

type addInvoicePaymentInput struct {
	invoiceRef
	Amount      *int   `json:"amount,omitempty" jsonschema:"Payment amount"`
	Note        string `json:"note,omitempty" jsonschema:"Payment note"`
	PaymentDate string `json:"paymentDate,omitempty" jsonschema:"Payment date (yyyy-MM-ddThh:mm:ssZ)"`
}

type invoicePaymentRef struct {
	invoiceRef
	PaymentID string `json:"paymentId" jsonschema:"The ID of the payment"`
}

type invoiceDefaults struct {
	CompanyID   string   `json:"companyId,omitempty" jsonschema:"Default company ID"`
	DueDays     *int     `json:"dueDays,omitempty" jsonschema:"Default number of due days"`
	ItemTypeID  string   `json:"itemTypeId,omitempty" jsonschema:"Default item type ID"`
	Notes       string   `json:"notes" jsonschema:"Default invoice note"`
	Subject     string   `json:"subject" jsonschema:"Default invoice subject"`
	Tax2Percent *float64 `json:"tax2Percent,omitempty" jsonschema:"Default tax 2 in percent"`
	TaxPercent  *float64 `json:"taxPercent,omitempty" jsonschema:"Default tax in percent"`
	TaxType     string   `json:"taxType,omitempty" enum:"COMPOUND,SIMPLE,NONE" jsonschema:"Default tax type"`
}

type invoiceExportFields struct {
	ItemType  *bool `json:"itemType,omitempty" jsonschema:"Export item type"`
	Quantity  *bool `json:"quantity,omitempty" jsonschema:"Export quantity"`
	RTL       *bool `json:"rtl,omitempty" jsonschema:"Export RTL"`
	Tax       *bool `json:"tax,omitempty" jsonschema:"Export tax"`
	Tax2      *bool `json:"tax2,omitempty" jsonschema:"Export tax 2"`
	UnitPrice *bool `json:"unitPrice,omitempty" jsonschema:"Export unit price"`
}

type invoiceLabels struct {
	Amount         string `json:"amount" jsonschema:"Label for amount"`
	BillFrom       string `json:"billFrom" jsonschema:"Label for bill from"`
	BillTo         string `json:"billTo" jsonschema:"Label for bill to"`
	Description    string `json:"description" jsonschema:"Label for description"`
	Discount       string `json:"discount" jsonschema:"Label for discount"`
	DueDate        string `json:"dueDate" jsonschema:"Label for due date"`
	IssueDate      string `json:"issueDate" jsonschema:"Label for issue date"`
	ItemType       string `json:"itemType" jsonschema:"Label for item type"`
	Notes          string `json:"notes" jsonschema:"Label for notes"`
	Paid           string `json:"paid" jsonschema:"Label for paid amount"`
	Quantity       string `json:"quantity" jsonschema:"Label for quantity"`
	Subtotal       string `json:"subtotal" jsonschema:"Label for subtotal"`
	Tax            string `json:"tax" jsonschema:"Label for tax"`
	Tax2           string `json:"tax2" jsonschema:"Label for tax 2"`
	Total          string `json:"total" jsonschema:"Label for total"`
	TotalAmountDue string `json:"totalAmountDue" jsonschema:"Label for total amount due"`
	UnitPrice      string `json:"unitPrice" jsonschema:"Label for unit price"`
}

type updateInvoiceSettingsInput struct {
	Workspace
	Defaults     *invoiceDefaults     `json:"defaults,omitempty" jsonschema:"Invoice default settings"`
	ExportFields *invoiceExportFields `json:"exportFields,omitempty" jsonschema:"Invoice export fields"`
	Labels       invoiceLabels        `json:"labels" jsonschema:"Invoice label customization"`
}

func (t *toolset) registerInvoice() {
	add(t, def{
		name:        "get_invoices",
		title:       "Get Invoices",
		description: "Get all invoices on a workspace",
		action:      "fetch invoices",
	}, func(ctx context.Context, in getInvoicesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "invoices"), in, "workspaceId")
	})

	add(t, def{
		name:        "filter_invoices",
		title:       "Filter Invoices",
		description: "Filter invoices on a workspace by client, company, amount, balance and more",
		action:      "filter invoices",
	}, func(ctx context.Context, in filterInvoicesInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "invoices", "info"), in, "workspaceId")
	})

	add(t, def{
		name:        "get_invoice",
		title:       "Get Invoice",
		description: "Get an invoice by ID",
		action:      "fetch invoice",
	}, func(ctx context.Context, in invoiceRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "invoices", in.InvoiceID), nil)
	})

	add(t, def{
		name:        "add_invoice",
		title:       "Add Invoice",
		description: "Add an invoice",
		action:      "add invoice",
	}, func(ctx context.Context, in addInvoiceInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "invoices"), in, "workspaceId")
	})

	add(t, def{
		name:        "update_invoice",
		title:       "Update Invoice",
		description: "Update an invoice",
		action:      "update invoice",
	}, func(ctx context.Context, in updateInvoiceInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "invoices", in.InvoiceID), in, "workspaceId", "invoiceId")
	})

	add(t, def{
		name:        "delete_invoice",
		title:       "Delete Invoice",
		description: "Delete an invoice",
		action:      "delete invoice",
	}, func(ctx context.Context, in invoiceRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "invoices", in.InvoiceID), nil)
	})

	add(t, def{
		name:        "duplicate_invoice",
		title:       "Duplicate Invoice",
		description: "Duplicate an invoice",
		action:      "duplicate invoice",
	}, func(ctx context.Context, in invoiceRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "duplicate"), nil)
	})

	add(t, def{
		name:        "export_invoice",
		title:       "Export Invoice",
		description: "Export an invoice",
		action:      "export invoice",
	}, func(ctx context.Context, in exportInvoiceInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "export"), in, "workspaceId", "invoiceId")
	})

	add(t, def{
		name:        "change_invoice_status",
		title:       "Change Invoice Status",
		description: "Change the status of an invoice",
		action:      "change invoice status",
	}, func(ctx context.Context, in changeInvoiceStatusInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPatch, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "status"), in, "workspaceId", "invoiceId")
	})

	add(t, def{
		name:        "add_invoice_item",
		title:       "Add Invoice Item",
		description: "Add an item to an invoice",
		action:      "add invoice item",
	}, func(ctx context.Context, in addInvoiceItemInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "items"), in, "workspaceId", "invoiceId")
	})

	add(t, def{
		name:        "import_invoice_items",
		title:       "Import Invoice Items",
		description: "Import time entries and expenses into an invoice",
		action:      "import invoice items",
	}, func(ctx context.Context, in importInvoiceItemsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "items", "import"), in, "workspaceId", "invoiceId")
	})

	add(t, def{
		name:        "delete_invoice_item",
		title:       "Delete Invoice Item",
		description: "Delete an item from an invoice",
		action:      "delete invoice item",
	}, func(ctx context.Context, in deleteInvoiceItemInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "items", strconv.Itoa(in.Order)), nil)
	})

	add(t, def{
		name:        "get_invoice_payments",
		title:       "Get Invoice Payments",
		description: "Get payments of an invoice",
		action:      "fetch invoice payments",
	}, func(ctx context.Context, in getInvoicePaymentsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "payments"), in, "workspaceId", "invoiceId")
	})

	add(t, def{
		name:        "add_invoice_payment",
		title:       "Add Invoice Payment",
		description: "Add a payment to an invoice",
		action:      "add invoice payment",
	}, func(ctx context.Context, in addInvoicePaymentInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPost, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "payments"), in, "workspaceId", "invoiceId")
	})

	add(t, def{
		name:        "delete_invoice_payment",
		title:       "Delete Invoice Payment",
		description: "Delete a payment from an invoice",
		action:      "delete invoice payment",
	}, func(ctx context.Context, in invoicePaymentRef) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodDelete, clockify.Path("workspaces", ws, "invoices", in.InvoiceID, "payments", in.PaymentID), nil)
	})

	add(t, def{
		name:        "get_invoice_settings",
		title:       "Get Invoice Settings",
		description: "Get the invoice settings of a workspace",
		action:      "fetch invoice settings",
	}, func(ctx context.Context, in Workspace) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.get(ctx, clockify.Path("workspaces", ws, "invoices", "settings"), nil)
	})

	add(t, def{
		name:        "update_invoice_settings",
		title:       "Update Invoice Settings",
		description: "Change the invoice settings of a workspace",
		action:      "update invoice settings",
	}, func(ctx context.Context, in updateInvoiceSettingsInput) (any, error) {
		ws, err := t.workspace(ctx, in.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return t.send(ctx, http.MethodPut, clockify.Path("workspaces", ws, "invoices", "settings"), in, "workspaceId")
	})
}
