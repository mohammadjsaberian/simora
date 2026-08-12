package pagination

import "math"

type Result[T any] struct {
	Data       []T
	Page       int
	PerPage    int
	TotalItems int
}

func (r Result[T]) TotalPages() int {
	if r.PerPage <= 0 {
		return 0
	}

	return int(math.Ceil(float64(r.TotalItems) / float64(r.PerPage)))
}
