package pagination

import (
	"strings"

	"gorm.io/gorm/clause"
)

type PaginationBatchProcessingResponse[T any] struct {
	Links      PaginationLinks `json:"links"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
	Rows       []T             `json:"rows"`
}

// CommonTimeFilters contains common time-based filters such as date ranges and timestamps.
type CommonTimeFilters struct {
	DateField     string `json:"date_field"`
	CreatedAfter  string `json:"created_after"`
	UpdatedAfter  string `json:"updated_after"`
	CreatedBefore string `json:"created_before"`
	UpdatedBefore string `json:"updated_before"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
}

// PaginationParams defines the parameters for pagination.
type PaginationParams[FilterType interface{}] struct {
	Limit      int        `json:"limit"`
	Page       int        `json:"page"`
	Sort       string     `json:"sort"`
	Order      string     `json:"order"`
	TotalRows  int64      `json:"total_rows"`
	TotalPages int        `json:"total_pages"`
	Filters    FilterType `json:"filters"`
	BaseURL    string     `json:"base_url"`
}

type SortParams struct {
	Sort           string // Field to sort by
	Order          string // Sorting order ("ASC" or "DESC")
	DefaultOrderBy string // Default
}

// sortExpression maps public sort keys to fixed database columns.
// Add keys here only when their columns are safe for the intended query.
func sortExpression(sort, order string) (string, bool) {
	fields := strings.Fields(sort)
	if len(fields) == 0 || len(fields) > 2 || (len(fields) == 2 && order != "") {
		return "", false
	}
	columns := map[string]string{"id": "id", "created_at": "created_at", "updated_at": "updated_at"}
	column, ok := columns[fields[0]]
	if !ok {
		return "", false
	}
	if len(fields) == 2 {
		order = fields[1]
	}
	if order == "" {
		order = "DESC"
	}
	order = strings.ToUpper(strings.TrimSpace(order))
	if order != "ASC" && order != "DESC" {
		return "", false
	}
	return column + " " + order, true
}

// NewOrderBy returns an allowlisted order or a validated default.
func NewOrderBy(params SortParams) string {
	if order, ok := sortExpression(params.Sort, params.Order); ok {
		return order
	}
	if order, ok := sortExpression(params.DefaultOrderBy, ""); ok {
		return order
	}
	return "id DESC"
}

// safeOrderByClause converts the fixed allowlisted order expression into a
// structured GORM clause so it is quoted as an identifier, not parsed as SQL.
func safeOrderByClause(sort, order string) clause.OrderBy {
	expression := NewOrderBy(SortParams{Sort: sort, Order: order})
	parts := strings.Fields(expression)
	return clause.OrderBy{Columns: []clause.OrderByColumn{{
		Column: clause.Column{Name: parts[0]},
		Desc:   parts[1] == "DESC",
	}}}
}

type PaginationResponseSwagger[T any] struct {
	StatusCode    string                `json:"status_code"`
	StatusMessage string                `json:"status_message"`
	Data          T                     `json:"data"`
	Pagination    PaginationInfoSwagger `json:"pagination"`
}
type PaginationInfoSwagger struct {
	Links      PaginationLinks `json:"links"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
}

// PaginationResponse represents the response structure for paginated data.
type PaginationResponse struct {
	StatusCode    string         `json:"status_code"`
	StatusMessage string         `json:"status_message"`
	Data          interface{}    `json:"data"`
	Pagination    PaginationInfo `json:"pagination"`
}

// PaginationInfo contains information about the pagination.
type PaginationInfo struct {
	Links      PaginationLinks `json:"links"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
	Rows       interface{}     `json:"rows,omitempty"`
}

type Pagination[T any] struct {
	Links      PaginationLinks `json:"links"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
	Rows       T               `json:"rows"`
}

// PaginationLinks contains links for next and previous pages.
type PaginationLinks struct {
	Next     string `json:"next"`
	Previous string `json:"previous"`
}

type APIV2PaginationResponse struct {
	StatusCode    string      `json:"status_code"`
	StatusMessage string      `json:"status_message"`
	Data          interface{} `json:"data"`
	Pagination    interface{} `json:"pagination"`
}
