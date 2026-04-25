package domain

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"
)

const monthYearLayout = "01-2006"

// MonthYear: JSON "MM-YYYY", в БД — DATE на 1 число месяца.
type MonthYear struct {
	time.Time
}

func NewMonthYear(year int, month time.Month) MonthYear {
	return MonthYear{time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)}
}

func ParseMonthYear(s string) (MonthYear, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return MonthYear{}, errors.New("empty month-year value")
	}
	t, err := time.ParseInLocation(monthYearLayout, s, time.UTC)
	if err != nil {
		return MonthYear{}, fmt.Errorf("invalid month-year %q (expected MM-YYYY): %w", s, err)
	}
	return MonthYear{t}, nil
}

func (m MonthYear) String() string {
	if m.IsZero() {
		return ""
	}
	return m.Format(monthYearLayout)
}

func (m MonthYear) MarshalJSON() ([]byte, error) {
	if m.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + m.Format(monthYearLayout) + `"`), nil
}

func (m *MonthYear) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	if s == "null" || s == "" {
		*m = MonthYear{}
		return nil
	}
	parsed, err := ParseMonthYear(s)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

func (m MonthYear) Value() (driver.Value, error) {
	if m.IsZero() {
		return nil, nil
	}
	return m.Time, nil
}

func (m *MonthYear) Scan(src any) error {
	if src == nil {
		*m = MonthYear{}
		return nil
	}
	switch v := src.(type) {
	case time.Time:
		*m = MonthYear{time.Date(v.Year(), v.Month(), 1, 0, 0, 0, 0, time.UTC)}
		return nil
	case string:
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return fmt.Errorf("scan month-year: %w", err)
		}
		*m = MonthYear{time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)}
		return nil
	default:
		return fmt.Errorf("scan month-year: unsupported type %T", src)
	}
}
