package dto

type ApiResponse[T any] struct {
	Body    T      `json:"body"`
	Message string `json:"message"`
}
