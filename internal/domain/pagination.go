package domain

// PaginationInput represents pagination parameters
type PaginationInput struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

// DefaultPagination returns default pagination settings
func DefaultPagination() PaginationInput {
	return PaginationInput{
		Page:     1,
		PageSize: 20,
	}
}

// Validate validates and normalizes pagination input
func (p *PaginationInput) Validate() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100 // Max page size
	}
}

// Offset returns the offset for database queries
func (p PaginationInput) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// Limit returns the limit for database queries
func (p PaginationInput) Limit() int {
	return p.PageSize
}

// PaginatedResult represents a paginated response
type PaginatedResult[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalCount int `json:"totalCount"`
	TotalPages int `json:"totalPages"`
}

// NewPaginatedResult creates a new paginated result
func NewPaginatedResult[T any](data []T, page, pageSize, totalCount int) PaginatedResult[T] {
	totalPages := totalCount / pageSize
	if totalCount%pageSize > 0 {
		totalPages++
	}

	return PaginatedResult[T]{
		Data:       data,
		Page:       page,
		PageSize:   pageSize,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}
}
