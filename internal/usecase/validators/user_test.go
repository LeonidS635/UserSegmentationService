package validators

import (
	"errors"
	"testing"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func TestIsUserValid(t *testing.T) {
	tests := []struct {
		name      string
		user      dto.User
		wantedErr error
	}{
		{"zero user id", dto.User{ID: 0}, ErrIncorrectUserID},
		{"negative user id", dto.User{ID: -1}, ErrIncorrectUserID},
		{"correct", dto.User{ID: 1}, nil},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				if err := IsUserValid(tt.user); !errors.Is(err, tt.wantedErr) {
					t.Errorf("IsUserValid() = %v, wanted error = %v", err, tt.wantedErr)
				}
			},
		)
	}
}
