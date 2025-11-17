package dto

type ListCustomersRequest struct {
	Page int `query:"page"`
	Size int `query:"size"`
}

type CustomerItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ListCustomersResponse struct {
	List []CustomerItem `json:"list"`
}

type ApiResponse struct {
	Body    interface{} `json:"body"`
	Message string      `json:"message"`
}

type CreateCustomerRequest struct {
	Name string `json:"name"`
}

type UpdateCustomerRequest struct {
	Name string `json:"name"`
}
