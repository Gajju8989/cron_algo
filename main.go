package main

import (
	"fmt"
	"time"
)

/*
Author: Gajendra
Time Complexity: o(48) Worst Case
Space Complexity: o(1)
*/

func nextSchedule(now time.Time, month, day, hour, minute int) (time.Time, error) {
	if err := validateInput(month, day, hour, minute); err != nil {
		return time.Time{}, err
	}

	t := now.Truncate(time.Minute).Add(time.Minute)
	for i := 0; i < 48; i++ {
		y, m, d := t.Year(), t.Month(), t.Day()
		// Month check
		if month != -1 && int(m) != month {
			if int(m) < month {
				t = time.Date(y, time.Month(month), 1, 0, 0, 0, 0, t.Location())
			} else {
				t = time.Date(y+1, time.Month(month), 1, 0, 0, 0, 0, t.Location())
			}
			continue
		}

		// Day check
		if day != -1 && d != day {
			maxDay := daysInMonth(m, y)
			if day > maxDay {
				t = time.Date(y, m+1, 1, 0, 0, 0, 0, t.Location())
				continue
			}
			if d < day {
				t = time.Date(y, m, day, 0, 0, 0, 0, t.Location())
			} else {
				if month == -1 {
					t = time.Date(y, m+1, day, 0, 0, 0, 0, t.Location())
				} else {
					t = time.Date(y+1, m, day, 0, 0, 0, 0, t.Location())
				}
			}
			continue
		}

		// Hour check
		if hour != -1 && t.Hour() != hour {
			if t.Hour() < hour {
				t = time.Date(y, m, d, hour, 0, 0, 0, t.Location())
			} else {
				t = time.Date(y, m, d+1, hour, 0, 0, 0, t.Location())
			}
			continue
		}

		// Minute check
		if minute != -1 && t.Minute() != minute {
			if t.Minute() < minute {
				t = time.Date(y, m, d, t.Hour(), minute, 0, 0, t.Location())
			} else {
				t = time.Date(y, m, d, t.Hour()+1, minute, 0, 0, t.Location())
			}
			continue
		}

		return t, nil
	}

	return t, nil
}

func daysInMonth(month time.Month, year int) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func validateInput(month, day, hour, minute int) error {
	// Month
	if month != -1 {
		if month < 1 || month > 12 {
			return fmt.Errorf("month must be between 1 and 12")
		}
	}

	// Day
	if day != -1 {
		if day < 1 || day > 31 {
			return fmt.Errorf("day must be between 1 and 31")
		}
	}

	// Hour
	if hour != -1 {
		if hour < 0 || hour > 23 {
			return fmt.Errorf("hour must be between 0 and 23")
		}
	}

	// Minute
	if minute != -1 {
		if minute < 0 || minute > 59 {
			return fmt.Errorf("minute must be between 0 and 59")
		}
	}

	// Month–day combination
	if month != -1 && day != -1 {
		switch month {
		case 2:
			if day > 29 {
				return fmt.Errorf("february does not have more than 29 days")
			}
		case 4, 6, 9, 11:
			if day > 30 {
				return fmt.Errorf("month %d does not have 31 days", month)
			}
		}
	}

	return nil
}

func main() {
	var month, day, hour, minute int
	fmt.Print("Month Day Hour Minute (-1 for *): ")
	fmt.Scan(&month, &day, &hour, &minute)

	now := time.Now()
	next, err := nextSchedule(now, month, day, hour, minute)
	if err != nil {
		println(err)
		return
	}

	fmt.Printf("Current: %s\n", now.Format("2006-01-02 15:04"))
	fmt.Printf("Next:    %s\n", next.Format("2006-01-02 15:04"))
}
