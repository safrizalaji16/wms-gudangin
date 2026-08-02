package dto

type Response[T any] struct {
	Success bool            `json:"success"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    T               `json:"data"`
	Errors  any             `json:"errors,omitempty"`
	Meta    *PaginationMeta `json:"meta,omitempty"`
}

func CreateResponseError(message string) Response[any] {
	return Response[any]{
		Success: false,
		Code:    "99",
		Message: message,
		Data:    "",
		Errors:  []string{message},
	}
}

func CreateResponseSuccess[T any](data T) Response[T] {
	return Response[T]{
		Success: true,
		Code:    "00",
		Message: "Success",
		Data:    data,
	}
}

func CreateResponseSuccessWithMeta[T any](data T, meta PaginationMeta) Response[T] {
	return Response[T]{
		Success: true,
		Code:    "00",
		Message: "Success",
		Data:    data,
		Meta:    &meta,
	}
}

func CreateResponseErrorData(message string, data map[string]string) Response[map[string]string] {
	return Response[map[string]string]{
		Success: false,
		Code:    "99",
		Message: message,
		Data:    data,
		Errors:  data,
	}
}
