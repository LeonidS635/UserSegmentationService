package validators

func IsPaginationCorrect(page, limit int) error {
	if page < 1 {
		return ErrIncorrectPageNumber
	}
	if limit < 1 {
		return ErrIncorrectLimitNumber
	}
	return nil
}
