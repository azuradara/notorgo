package db

import "time"

func Period(days int) (unit string, since time.Time) {
	since = time.Now().AddDate(0, 0, -days)
	if days <= 7 {
		return "hour", since
	}

	return "day", since
}
