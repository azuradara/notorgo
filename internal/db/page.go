package db

type Page[T any] struct {
	Data    []T  `json:"data"`
	HasMore bool `json:"has_more"`
}

func NewPage[R, T any](rows []R, err error, limit int32, f func(R) (T, error)) (Page[T], error) {
	size := min(len(rows), int(limit))
	data, err := Try(rows[:size], err, f)
	return Page[T]{Data: data, HasMore: len(rows) > size}, err
}
