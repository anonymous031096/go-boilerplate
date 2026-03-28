package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return fld.Name
		}
		return name
	})
}

func fieldErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return "Invalid email format"
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s cannot exceed %s characters", fe.Field(), fe.Param())
	case "url":
		return "Invalid URL format"
	default:
		return "Invalid input value"
	}
}

func mapValidationErrors(err error) map[string]string {
	out := make(map[string]string)
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return map[string]string{"_error": err.Error()}
	}
	for _, fe := range verrs {
		if _, ok := out[fe.Field()]; !ok {
			out[fe.Field()] = fieldErrorMessage(fe)
		}
	}
	return out
}

// BindJSON decodes JSON r.Body into dst rồi chạy validate theo struct tag.
// Thành công: (nil, nil).
// Lỗi validate: (map tên field JSON -> message, nil).
// Lỗi decode JSON: (nil, err).
func BindJSON(r *http.Request, dst any) (map[string]string, error) {
	if err := DecodeJSON(r, dst); err != nil {
		return nil, err
	}
	if err := validate.Struct(dst); err != nil {
		return mapValidationErrors(err), nil
	}
	return nil, nil
}
