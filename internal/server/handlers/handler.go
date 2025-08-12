package handlers

import "github.com/LeonidS635/UserSegmentationService/internal/usecase"

type Handler struct {
	us usecase.UserSegments
}

func NewHandler(us usecase.UserSegments) Handler {
	return Handler{us: us}
}
