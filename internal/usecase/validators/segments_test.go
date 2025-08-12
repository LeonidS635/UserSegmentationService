package validators

import (
	"errors"
	"strings"
	"testing"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func TestIsSegmentCorrect(t *testing.T) {
	tests := []struct {
		name      string
		segment   dto.Segment
		wantedErr error
	}{
		{"empty name", dto.Segment{Name: "", Description: "Test segment"}, ErrEmptySegmentName},
		{"long name", dto.Segment{Name: strings.Repeat("abc", 100), Description: "Test segment"}, ErrLongSegmentName},
		{
			"long description",
			dto.Segment{Name: "TEST_SEGMENT", Description: strings.Repeat("abc", 1000)},
			ErrLongSegmentDescription,
		},
		{"correct", dto.Segment{Name: "TEST_SEGMENT", Description: "Test segment"}, nil},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				if err := IsSegmentCorrect(tt.segment); !errors.Is(err, tt.wantedErr) {
					t.Errorf("IsSegmentCorrect() = %v, wanted error = %v", err, tt.wantedErr)
				}
			},
		)
	}
}
