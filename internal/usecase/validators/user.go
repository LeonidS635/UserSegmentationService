package validators

import "github.com/LeonidS635/UserSegmentationService/internal/dto"

func IsUserValid(user dto.User) error {
	if user.ID <= 0 {
		return ErrIncorrectUserID
	}
	return nil
}
