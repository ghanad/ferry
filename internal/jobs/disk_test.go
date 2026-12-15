package jobs

import (
	"math"
	"testing"
)

func TestDownloadFreeRequirement(t *testing.T) {
	tests := []struct {
		name          string
		contentLength int64
		want          int64
	}{
		{"unknown", -1, minUnknownDownloadFree},
		{"zero", 0, 0},
		{"small file", 8593187, 8593187 + 8593187/2},
		{"one MiB", 1 << 20, 1<<20 + 1<<19},
		{"overflow guard", math.MaxInt64, math.MaxInt64},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := DownloadFreeRequirement(tc.contentLength); got != tc.want {
				t.Fatalf("DownloadFreeRequirement(%d) = %d, want %d", tc.contentLength, got, tc.want)
			}
		})
	}
}
