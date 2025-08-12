package validators

import (
	"errors"
	"testing"
)

func TestIsPaginationCorrect(t *testing.T) {
	tests := []struct {
		name      string
		page      int
		limit     int
		wantedErr error
	}{
		{"zero page", 0, 10, ErrIncorrectPageNumber},
		{"negative page", -1, 10, ErrIncorrectPageNumber},
		{"zero limit", 1, 0, ErrIncorrectLimitNumber},
		{"negative limit", 1, -1, ErrIncorrectLimitNumber},
		{"correct", 1, 10, nil},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				if err := IsPaginationCorrect(tt.page, tt.limit); !errors.Is(err, tt.wantedErr) {
					t.Errorf("IsPaginationCorrect() error = %v, wanted error = %v", err, tt.wantedErr)
				}
			},
		)
	}
}
