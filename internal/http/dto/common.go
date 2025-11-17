package dto

type ApiResponse struct {
	Body    interface{} `json:"body"`
	Message string      `json:"message"`
}
