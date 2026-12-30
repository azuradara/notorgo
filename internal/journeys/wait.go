package journeys

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

const maxDelay = 365 * 24 * time.Hour

var units = map[string]time.Duration{
	"minutes": time.Minute,
	"hours":   time.Hour,
	"days":    24 * time.Hour,
	"weeks":   7 * 24 * time.Hour,
}

type Duration struct {
	Amount int    `json:"amount" example:"2"`
	Unit   string `json:"unit" enum:"minutes,hours,days,weeks" example:"days"`
}

func (d Duration) length() time.Duration { return time.Duration(d.Amount) * units[d.Unit] }

func (d Duration) check() error {
	if d.Amount < 1 || d.Amount > int(maxDelay/time.Minute) || d.length() == 0 || d.length() > maxDelay {
		return errors.New("the wait is shorter than 1 minute or longer than 365 days")
	}

	return nil
}

type Wait struct {
	Duration
	UpTo int `json:"up_to,omitempty" doc:"Wait a random time from 'amount' to this amount"`
}

func (w Wait) length() time.Duration {
	shortest := w.Duration.length()
	if w.UpTo == 0 {
		return shortest
	}

	longest := Duration{w.UpTo, w.Unit}.length()
	return shortest + rand.N(longest-shortest)
}

func (w Wait) check() error {
	if w.UpTo != 0 && w.UpTo <= w.Amount {
		return errors.New("up_to is not higher than amount")
	}

	if err := w.Duration.check(); err != nil || w.UpTo == 0 {
		return err
	}

	return Duration{w.UpTo, w.Unit}.check()
}

type Window struct {
	Days []int  `json:"days,omitempty" maxItems:"7" doc:"Days of the week from 1 for Monday to 7 for Sunday. Defaults to every day"`
	From string `json:"from,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" doc:"Defaults to the start of the day"`
	To   string `json:"to,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" doc:"Defaults to the end of the day"`
}

func (w Window) opens(now time.Time) time.Time {
	for i := range 8 {
		day := time.Date(now.Year(), now.Month(), now.Day()+i, 0, 0, 0, 0, now.Location())
		if !w.includes(day.Weekday()) {
			continue
		}

		from := atClock(day, w.From)
		to := atClock(day, w.To)
		if w.To == "" {
			to = time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, day.Location())
		}

		if now.Before(from) {
			return from
		}

		if now.Before(to) {
			return now
		}
	}

	return now
}

func (w Window) includes(day time.Weekday) bool {
	fromMonday := (int(day)+6)%7 + 1
	return len(w.Days) == 0 || slices.Contains(w.Days, fromMonday)
}

func atClock(day time.Time, clock string) time.Time {
	t, _ := time.Parse("15:04", clock)
	return time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, day.Location())
}

func (w Window) check() error {
	for _, day := range w.Days {
		if day < 1 || day > 7 {
			return fmt.Errorf("unknown day %d", day)
		}
	}

	if w.To != "" && cmp.Or(w.From, "00:00") >= w.To {
		return errors.New("the window does not end after it starts")
	}

	return nil
}
