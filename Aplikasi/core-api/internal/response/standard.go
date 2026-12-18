package response

type ResponseForm struct {
	Status   int32  `json:"status"`
	Services string `json:"service"`
	Message  string `json:"pesan"`
	Payload  any    `json:"response_payload"`
}

func NewResponseForm(status int, services, message string, payload any) *ResponseForm {
	return &ResponseForm{
		Status:   int32(status),
		Services: services,
		Message:  message,
		Payload:  payload,
	}
}
