package journeys

import (
	"strconv"
	"testing"
	"time"
)

func TestWindow(t *testing.T) {
	zone, err := time.LoadLocation("Africa/Casablanca")
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		window   Window
		now, out string
	}{
		{Window{}, "2027-01-04 10:00", "2027-01-04 10:00"},
		{Window{From: "09:00", To: "17:00"}, "2027-01-04 08:00", "2027-01-04 09:00"},
		{Window{From: "09:00", To: "17:00"}, "2027-01-04 17:00", "2027-01-05 09:00"},
		{Window{Days: []int{1}, From: "09:00", To: "17:00"}, "2027-01-04 18:00", "2027-01-11 09:00"},
		{Window{Days: []int{6, 7}}, "2027-01-04 18:00", "2027-01-09 00:00"},
		{Window{Days: []int{1}, From: "20:00"}, "2027-01-04 23:59", "2027-01-04 23:59"},
	} {
		now, err := time.ParseInLocation("2006-01-02 15:04", c.now, zone)
		if err != nil {
			t.Fatal(err)
		}

		if got := c.window.opens(now).Format("2006-01-02 15:04"); got != c.out {
			t.Errorf("%+v at %s: got %s, want %s", c.window, c.now, got, c.out)
		}
	}
}

func TestSplit(t *testing.T) {
	s := Split{Paths: []Cohort{{ID: "a", Percent: 20}, {ID: "b", Percent: 80}}}
	n := 0
	for i := range 10000 {
		if s.pick("contact-"+strconv.Itoa(i)) == "a" {
			n++
		}
	}

	if n < 1800 || n > 2200 {
		t.Errorf("got %d of 10000 for 20%%", n)
	}
}
