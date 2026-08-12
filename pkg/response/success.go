package response

import "simora/pkg/pagination"

func OK[T any](message string, data T) Response[T] {
	return Response[T]{
		Message: message,
		Data:    data,
	}
}

func Created[T any](message string, data T) Response[T] {
	return Response[T]{
		Message: message,
		Data:    data,
	}
}

func Paginated[T any](message string, result pagination.Result[T]) Response[[]T] {
	return Response[[]T]{
		Message: message,
		Data:    result.Data,
		Meta: &Meta{
			Pagination: &Pagination{
				Page:       result.Page,
				PerPage:    result.PerPage,
				TotalItems: result.TotalItems,
				TotalPages: result.TotalPages(),
			},
		},
	}
}
