package helper

import (
	"github.com/go-playground/validator/v10"
	"strings"
)

func ParseValidationError(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrs {
			fieldName := getJSONFieldName(fieldErr)

			switch fieldErr.Tag() {
			case "required":
				errors[fieldName] = fieldName + " is required"
			case "min":
				errors[fieldName] = fieldName + " must be at least " + fieldErr.Param() + " characters"
			case "max":
				errors[fieldName] = fieldName + " must be at most " + fieldErr.Param() + " characters"
			case "gte":
				errors[fieldName] = fieldName + " must be greater than or equal to " + fieldErr.Param()
			case "lte":
				errors[fieldName] = fieldName + " must be less than or equal to " + fieldErr.Param()
			default:
				errors[fieldName] = "Invalid value for " + fieldName
			}
		}
		return errors
	}

	errors["error"] = err.Error()
	return errors
}

// getJSONFieldName akan membaca nama field berdasarkan tag `json:"..."`
func getJSONFieldName(fe validator.FieldError) string {
	jsonName := fe.Field()
	if fe.StructField() != "" {
		jsonTag := fe.StructField()
		if jsonTag != "" {
			jsonName = strings.ToLower(jsonTag)
		}
	}
	return jsonName
}

