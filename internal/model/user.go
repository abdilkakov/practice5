package model

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Gender    string    `json:"gender"`
	BirthDate time.Time `json:"birth_date"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type PaginatedResponse struct {
	Data       []User `json:"data"`
	TotalCount int    `json:"totalCount"`
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
}

// FilterParams holds all possible filter and sort options
type FilterParams struct {
	ID        *int
	Name      *string
	Email     *string
	Gender    *string
	BirthDate *time.Time
	OrderBy   string
	OrderDir  string // ASC or DESC
	Page      int
	PageSize  int
	ShowDeleted bool // false = active only, true = deleted only
}
