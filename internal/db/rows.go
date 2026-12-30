package db

func Map[R, T any](rows []R, err error, f func(R) T) ([]T, error) {
	return Try(rows, err, func(row R) (T, error) { return f(row), nil })
}

func Try[R, T any](rows []R, err error, f func(R) (T, error)) ([]T, error) {
	out := make([]T, len(rows))
	if err != nil {
		return out, err
	}

	for i, row := range rows {
		out[i], err = f(row)
		if err != nil {
			return out, err
		}
	}

	return out, nil
}

func Optional(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
