package validation

import "time"

const MonthYearLayout = "01-2006"

type MonthYear string

func ParseMonthYear(value string) (time.Time, error) {
	return time.Parse(MonthYearLayout, value)
}

func ParseOptionalMonthYear(value *MonthYear) (time.Time, error) {
	if value == nil || *value == "" {
		return time.Time{}, nil
	}
	return ParseMonthYear(string(*value))
}
