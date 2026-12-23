package app

import "testing"

func TestExportPageSize(t *testing.T) {
	tests := []struct {
		name string
		size int32
		want int
	}{
		{name: "unset uses default", size: 0, want: defaultExportPageSize},
		{name: "negative uses default", size: -10, want: defaultExportPageSize},
		{name: "within cap kept", size: 1234, want: 1234},
		{name: "cap kept", size: pageSize, want: pageSize},
		{name: "over cap clamped", size: pageSize + 1, want: pageSize},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := exportPageSize(tc.size); got != tc.want {
				t.Fatalf("exportPageSize(%d) = %d, want %d", tc.size, got, tc.want)
			}
		})
	}
}
