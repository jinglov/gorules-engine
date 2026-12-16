package channel

import (
	"math"
	"testing"
	"time"
)

func TestGenTheDateValidTimestamps(t *testing.T) {
	futureMillis := time.Now().Add(time.Hour).UnixMilli()
	cases := []struct {
		name       string
		input      int64
		wantMillis int64
	}{
		{"minimum seconds", 946_684_800, 946_684_800_000},
		{"minimum milliseconds", 946_684_800_000, 946_684_800_000},
		{"before former millisecond boundary", 999_999_999_999, 999_999_999_999},
		{"former millisecond boundary", 1_000_000_000_000, 1_000_000_000_000},
		{"modern seconds", 1_700_000_000, 1_700_000_000_000},
		{"modern milliseconds", 1_700_000_000_123, 1_700_000_000_123},
		{"future milliseconds", futureMillis, futureMillis},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := Input{TimeStamp: tc.input}
			input.GenTheDate()
			if input.TimeStamp != tc.wantMillis {
				t.Fatalf("timestamp = %d, want %d", input.TimeStamp, tc.wantMillis)
			}
			if want := time.UnixMilli(tc.wantMillis).Format("060102"); input.TheDate != want {
				t.Fatalf("date = %s, want %s", input.TheDate, want)
			}
		})
	}
}

func TestGenTheDateUntrustedTimestamps(t *testing.T) {
	cases := []struct {
		name  string
		input int64
	}{
		{"zero", 0}, {"small value", 30}, {"negative", -1}, {"minimum int64", math.MinInt64},
		{"second before minimum", 946_684_799}, {"millisecond before minimum", 946_684_799_999},
		{"old milliseconds", 915_148_800_000},
		{"future seconds", time.Now().Add(time.Hour).Unix()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := time.Now()
			input := Input{TimeStamp: tc.input}
			input.GenTheDate()
			after := time.Now()
			if input.TimeStamp < before.UnixMilli() || input.TimeStamp > after.UnixMilli() {
				t.Fatalf("timestamp %d not between %d and %d", input.TimeStamp, before.UnixMilli(), after.UnixMilli())
			}
			if want := time.UnixMilli(input.TimeStamp).Format("060102"); input.TheDate != want {
				t.Fatalf("date = %s, want %s", input.TheDate, want)
			}
		})
	}
}
