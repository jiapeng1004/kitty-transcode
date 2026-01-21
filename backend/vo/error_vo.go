package vo

type ErrorResponseDTO struct {
	Code  int    `json:"code"`
	Error string `json:"error"`
}
