package validators

import "github.com/LeonidS635/UserSegmentationService/internal/dto"

func IsSegmentCorrect(segment dto.Segment) error {
	switch nameLen := len(segment.Name); {
	case nameLen == 0:
		return ErrEmptySegmentName
	case nameLen < segmentNameMinLength:
		return ErrShortSegmentName
	case nameLen > segmentNameMaxLength:
		return ErrLongSegmentName
	}

	switch descrLen := len(segment.Description); {
	case descrLen < segmentDescriptionMinLength:
		return ErrShortSegmentDescription
	case descrLen > segmentDescriptionMaxLength:
		return ErrLongSegmentDescription
	}

	return nil
}
