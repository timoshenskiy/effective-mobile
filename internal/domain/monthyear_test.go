package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseMonthYear(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"valid", "07-2025", false},
		{"valid leading zero month", "01-2030", false},
		{"empty", "", true},
		{"wrong order", "2025-07", true},
		{"junk", "abc", true},
		{"month out of range", "13-2025", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseMonthYear(tt.in)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestMonthYear_JSON_Roundtrip(t *testing.T) {
	type holder struct {
		Date MonthYear  `json:"date"`
		Opt  *MonthYear `json:"opt,omitempty"`
	}

	body := []byte(`{"date":"07-2025","opt":"12-2026"}`)
	var got holder
	require.NoError(t, json.Unmarshal(body, &got))
	assert.Equal(t, "07-2025", got.Date.String())
	require.NotNil(t, got.Opt)
	assert.Equal(t, "12-2026", got.Opt.String())

	out, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, string(body), string(out))
}

func TestMonthYear_JSON_NullAndMissing(t *testing.T) {
	type holder struct {
		Date MonthYear  `json:"date"`
		Opt  *MonthYear `json:"opt,omitempty"`
	}

	var got holder
	require.NoError(t, json.Unmarshal([]byte(`{"date":"07-2025"}`), &got))
	assert.Nil(t, got.Opt)

	require.NoError(t, json.Unmarshal([]byte(`{"date":"07-2025","opt":null}`), &got))
	if got.Opt != nil {
		assert.True(t, got.Opt.IsZero())
	}
}

func TestMonthYear_NewAndString(t *testing.T) {
	m := NewMonthYear(2025, 7)
	assert.Equal(t, "07-2025", m.String())
	assert.Equal(t, 2025, m.Year())
	assert.EqualValues(t, 7, m.Month())
	assert.Equal(t, 1, m.Day())
}
