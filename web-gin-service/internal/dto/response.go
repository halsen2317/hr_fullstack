package dto

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func Success(data any) Response {
	return Response{Code: 0, Message: "success", Data: data}
}

func Error(code int, msg string) Response {
	return Response{Code: code, Message: msg}
}
