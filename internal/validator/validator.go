package validator

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func FormatErrors(err error) []ValidationError {
	var errors []ValidationError

	for _, fe := range err.(validator.ValidationErrors) {
		errors = append(errors, ValidationError{
			Field:   fieldName(fe),
			Message: fieldMessage(fe),
		})
	}

	return errors
}

// fieldName converts the struct field name to a lowercase json-friendly name.
func fieldName(fe validator.FieldError) string {
	// fe.Field() returns the struct field name e.g. "Email"
	// We lowercase it to match JSON convention
	field := fe.Field()
	if len(field) == 0 {
		return field
	}
	return string(field[0]+32) + field[1:] // simple lowercase first letter
}

// fieldMessage returns a human-readable message for each validation tag.
func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("minimum length is %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("maximum length is %s characters", fe.Param())
	case "uuid4":
		return "must be a valid UUID"
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	case "url":
		return fmt.Sprintf("must be an url: %s", fe.Field())
	case "len":
		return fmt.Sprintf("length must be %s characters", fe.Param())
	default:
		return fmt.Sprintf("failed validation: %s", fe.Tag())
	}
}
