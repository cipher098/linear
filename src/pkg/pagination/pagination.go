package pagination

// Meta holds pagination metadata.
type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// Params holds pagination input.
type Params struct {
	Page  int
	Limit int
}

// Normalize ensures page and limit have sensible values.
func Normalize(page, limit int) Params {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return Params{Page: page, Limit: limit}
}

// Offset computes the SQL offset.
func (p Params) Offset() int {
	return (p.Page - 1) * p.Limit
}

// BuildMeta creates a Meta response from params and total count.
func BuildMeta(page, limit, total int) Meta {
	totalPages := total / limit
	if total%limit != 0 {
		totalPages++
	}
	return Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}
