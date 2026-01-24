package util

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func Validate[T any](data T) map[string]string {
	err := validator.New().Struct(data)
	res := make(map[string]string)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			res[err.StructField()] = TranslateTag(err)
		}
	}
	return res
}

func TranslateTag(fd validator.FieldError) string {
	switch fd.ActualTag() {
	case "required":
		return fmt.Sprintf("Field %s is required", fd.StructField())
	default:
		return "validation failed"
	}
}
