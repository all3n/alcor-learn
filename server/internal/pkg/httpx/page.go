package httpx

// Pagination limits shared by all list endpoints.
const (
	DefaultPageSize = 20
	MaxPageSize     = 200
)

// PageQuery is embedded in list query structs: ?page=1&page_size=20.
type PageQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=200"`
}

// Normalize applies defaults and bounds.
func (p PageQuery) Normalize() PageQuery {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = DefaultPageSize
	}
	if p.PageSize > MaxPageSize {
		p.PageSize = MaxPageSize
	}
	return p
}

// Offset returns the SQL offset for the page.
func (p PageQuery) Offset() int {
	n := p.Normalize()
	return (n.Page - 1) * n.PageSize
}

// Limit returns the SQL limit for the page.
func (p PageQuery) Limit() int { return p.Normalize().PageSize }

// Page is the standard paginated payload.
type Page[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// NewPage builds a Page, guaranteeing Items is never null in JSON.
func NewPage[T any](items []T, total int64, q PageQuery) Page[T] {
	q = q.Normalize()
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}
}

// MapSlice converts a slice, returning an empty (non-nil) slice for nil input.
func MapSlice[S, T any](in []S, f func(S) T) []T {
	out := make([]T, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}
