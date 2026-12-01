package unix_timestamp

import (
	"errors"
	"math"
	"testing"
	"time"
)

// fixedTime is a deterministic instant used by the round-trip tests. It has a
// non-zero nanosecond component so that truncation behaviour is exercised.
var fixedTime = time.Date(2024, 3, 15, 12, 34, 56, 789_123_456, time.UTC)

func TestSecondsToTime(t *testing.T) {
	got := SecondsToTime(1_700_000_000)
	want := time.Date(2023, 11, 14, 22, 13, 20, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("SecondsToTime = %v, want %v", got, want)
	}
	if got.Location() != time.UTC {
		t.Fatalf("location = %v, want UTC", got.Location())
	}
}

func TestMillisToTime(t *testing.T) {
	got := MillisToTime(1_700_000_000_123)
	want := time.Date(2023, 11, 14, 22, 13, 20, 123_000_000, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("MillisToTime = %v, want %v", got, want)
	}
}

func TestMicrosToTime(t *testing.T) {
	got := MicrosToTime(1_700_000_000_123_456)
	want := time.Date(2023, 11, 14, 22, 13, 20, 123_456_000, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("MicrosToTime = %v, want %v", got, want)
	}
}

func TestNanosToTime(t *testing.T) {
	got := NanosToTime(1_700_000_000_123_456_789)
	want := time.Date(2023, 11, 14, 22, 13, 20, 123_456_789, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("NanosToTime = %v, want %v", got, want)
	}
}

func TestNegativeTimestamps(t *testing.T) {
	// Pre-epoch instants must floor, not truncate toward zero.
	got := MillisToTime(-1)
	want := time.Unix(-1, 999_000_000).UTC()
	if !got.Equal(want) {
		t.Fatalf("MillisToTime(-1) = %v, want %v", got, want)
	}
	if TimeToMillis(want) != -1 {
		t.Fatalf("TimeToMillis round-trip = %d, want -1", TimeToMillis(want))
	}
}

func TestTimeToSeconds(t *testing.T) {
	if got := TimeToSeconds(fixedTime); got != fixedTime.Unix() {
		t.Fatalf("TimeToSeconds = %d, want %d", got, fixedTime.Unix())
	}
}

func TestTimeToMillis(t *testing.T) {
	got := TimeToMillis(fixedTime)
	want := fixedTime.Unix()*1000 + 789
	if got != want {
		t.Fatalf("TimeToMillis = %d, want %d", got, want)
	}
}

func TestTimeToMicros(t *testing.T) {
	got := TimeToMicros(fixedTime)
	want := fixedTime.Unix()*1_000_000 + 789_123
	if got != want {
		t.Fatalf("TimeToMicros = %d, want %d", got, want)
	}
}

func TestTimeToNanos(t *testing.T) {
	got := TimeToNanos(fixedTime)
	want := fixedTime.Unix()*1_000_000_000 + 789_123_456
	if got != want {
		t.Fatalf("TimeToNanos = %d, want %d", got, want)
	}
}

func TestParseKnownUnits(t *testing.T) {
	cases := []struct {
		unit  string
		value int64
		want  time.Time
	}{
		{"s", 1, time.Unix(1, 0).UTC()},
		{"ms", 1_500, time.Unix(1, 500_000_000).UTC()},
		{"us", 1_500_000, time.Unix(1, 500_000_000).UTC()},
		{"ns", 1_500_000_000, time.Unix(1, 500_000_000).UTC()},
	}
	for _, tc := range cases {
		got, err := Parse(tc.value, tc.unit)
		if err != nil {
			t.Fatalf("Parse(%d, %q) error: %v", tc.value, tc.unit, err)
		}
		if !got.Equal(tc.want) {
			t.Fatalf("Parse(%d, %q) = %v, want %v", tc.value, tc.unit, got, tc.want)
		}
	}
}

func TestParseRejectsUnknownUnit(t *testing.T) {
	_, err := Parse(0, "minutes")
	if !errors.Is(err, ErrUnsupportedUnit) {
		t.Fatalf("Parse error = %v, want ErrUnsupportedUnit", err)
	}
}

func TestFormatRejectsUnknownUnit(t *testing.T) {
	_, err := Format(fixedTime, "fortnights")
	if !errors.Is(err, ErrUnsupportedUnit) {
		t.Fatalf("Format error = %v, want ErrUnsupportedUnit", err)
	}
}

func TestFormatRoundTrip(t *testing.T) {
	cases := []struct {
		unit string
		got  int64
	}{
		{"s", TimeToSeconds(fixedTime)},
		{"ms", TimeToMillis(fixedTime)},
		{"us", TimeToMicros(fixedTime)},
		{"ns", TimeToNanos(fixedTime)},
	}
	for _, tc := range cases {
		back, err := Parse(tc.got, tc.unit)
		if err != nil {
			t.Fatalf("Parse(%d, %q) error: %v", tc.got, tc.unit, err)
		}
		// Seconds and coarser units cannot recover the sub-unit remainder, so
		// compare against the truncated instant rather than fixedTime itself.
		want := fixedTime.Truncate(time.Duration(1) * unitDuration(tc.unit))
		if !back.Equal(want) {
			t.Fatalf("round-trip %q = %v, want %v", tc.unit, back, want)
		}
	}
}

func unitDuration(unit string) time.Duration {
	switch unit {
	case "s":
		return time.Second
	case "ms":
		return time.Millisecond
	case "us":
		return time.Microsecond
	case "ns":
		return time.Nanosecond
	default:
		return 0
	}
}

func TestFloatToleranceExample(t *testing.T) {
	// Demonstrates the required tolerance-based comparison for floats. The
	// library itself is integer-only, so this guards the test helper.
	got := float64(TimeToMillis(fixedTime)) / 1000.0
	want := float64(fixedTime.Unix()) + 0.789
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("float comparison out of tolerance: got %v want %v", got, want)
	}
}
