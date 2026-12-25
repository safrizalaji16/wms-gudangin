package util

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New()
	// Report JSON field names so clients can match errors to what they sent.
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	return v
}

// Validate returns one message per invalid field, keyed by its JSON path.
func Validate[T any](data T) map[string]string {
	res := make(map[string]string)
	err := validate.Struct(data)
	if err == nil {
		return res
	}
	var fieldErrors validator.ValidationErrors
	if !errors.As(err, &fieldErrors) {
		res["body"] = "permintaan tidak dapat divalidasi"
		return res
	}
	for _, fieldError := range fieldErrors {
		_, path, _ := strings.Cut(fieldError.Namespace(), ".")
		res[path] = validationMessage(path, fieldError)
	}
	return res
}

func validationMessage(path string, fieldError validator.FieldError) string {
	isText := fieldError.Kind() == reflect.String
	switch fieldError.ActualTag() {
	case "required":
		return fmt.Sprintf("%s wajib diisi", path)
	case "email":
		return fmt.Sprintf("%s harus berupa alamat email yang valid", path)
	case "uuid":
		return fmt.Sprintf("%s harus berupa ID yang valid", path)
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s", path, fieldError.Param())
	case "min":
		if isText {
			return fmt.Sprintf("%s minimal %s karakter", path, fieldError.Param())
		}
		return fmt.Sprintf("%s minimal %s", path, fieldError.Param())
	case "max":
		if isText {
			return fmt.Sprintf("%s maksimal %s karakter", path, fieldError.Param())
		}
		return fmt.Sprintf("%s maksimal %s", path, fieldError.Param())
	default:
		return fmt.Sprintf("%s tidak valid", path)
	}
}
