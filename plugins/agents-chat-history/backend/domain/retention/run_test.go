package retention

import (
	"testing"
	"time"
)

func getStart() time.Time { return time.Date(2026, 12, 24, 8, 40, 0, 0, time.UTC) }

func TestARunIsSettledAfterTwoMinutesOfChecks(t *testing.T) {
	var fresh Run
	if fresh.AddCheck(time.Time{}.Add(2 * time.Minute)).IsSettled() {
		t.Error("the first check near the zero time settled the run")
	}

	cases := map[string]struct {
		checks []time.Duration
		want   bool
	}{
		"first check":       {checks: []time.Duration{0}, want: false},
		"one minute":        {checks: []time.Duration{0, time.Minute}, want: false},
		"two minutes":       {checks: []time.Duration{0, time.Minute, 2 * time.Minute}, want: true},
		"same instant":      {checks: []time.Duration{0, 2 * time.Minute, 2 * time.Minute}, want: true},
		"clock moves back":  {checks: []time.Duration{0, 3 * time.Minute, 3*time.Minute - time.Nanosecond}, want: false},
		"five minute gap":   {checks: []time.Duration{0, 5 * time.Minute}, want: true},
		"past five minutes": {checks: []time.Duration{0, 5*time.Minute + time.Nanosecond}, want: false},
		"after a stop":      {checks: []time.Duration{0, 2 * time.Minute, 8 * time.Minute}, want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var run Run
			for _, at := range tc.checks {
				run = run.AddCheck(getStart().Add(at))
			}
			if got := run.IsSettled(); got != tc.want {
				t.Errorf("settled: %t, want %t, %+v", got, tc.want, run)
			}
		})
	}
}
