package pod_test

import (
	"testing"
	"time"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
)

func TestFormatAge(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		createdAt time.Time
		want      string
	}{
		{name: "seconds", createdAt: now.Add(-30 * time.Second), want: "30s"},
		{name: "minutes", createdAt: now.Add(-5 * time.Minute), want: "5m"},
		{name: "hours", createdAt: now.Add(-3 * time.Hour), want: "3h"},
		{name: "days", createdAt: now.Add(-48 * time.Hour), want: "2d"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := pod.FormatAge(tt.createdAt, now)
			if got != tt.want {
				t.Fatalf("FormatAge() = %q, want %q", got, tt.want)
			}
		})
	}
}
