package validators

import (
	"errors"
	"fmt"
)

var (
	ErrIncorrectUserID = errors.New("user_id must be positive integer")

	ErrEmptySegmentName        = errors.New("segment name cannot be empty")
	ErrShortSegmentName        = fmt.Errorf("segment name is shorter than %d", segmentNameMinLength)
	ErrLongSegmentName         = fmt.Errorf("segment name is longer than %d", segmentNameMaxLength)
	ErrShortSegmentDescription = fmt.Errorf("segment description is shorter than %d", segmentDescriptionMinLength)
	ErrLongSegmentDescription  = fmt.Errorf("segment description is longer than %d", segmentDescriptionMaxLength)

	ErrIncorrectPageNumber  = errors.New("page number must be greater than or equal to 1")
	ErrIncorrectLimitNumber = errors.New("limit must be greater than or equal to 1")
)
