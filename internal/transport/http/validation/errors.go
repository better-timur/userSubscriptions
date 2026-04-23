package validation

import (
	"errors"
	"strings"

	"github.com/go-playground/validator"
)

func ToSnakeCase(field string) string {
	var builder strings.Builder
	for i, r := range field {
		if i > 0 && r >= 'A' && r <= 'Z' {
			builder.WriteByte('_')
		}
		builder.WriteRune(r)
	}
	return strings.ToLower(builder.String())
}

func ValidationErrors(err error) map[string]string {
	if err == nil {
		return nil
	}

	var validationErrs validator.ValidationErrors
	if !errors.As(err, &validationErrs) {
		return map[string]string{"request": "invalid value"}
	}

	errs := make(map[string]string, len(validationErrs))
	for _, e := range validationErrs {
		field := ToSnakeCase(e.Field())
		switch e.Tag() {
		case "required":
			errs[field] = "is required"
		case "uuid":
			errs[field] = "must be valid UUID"
		case "len":
			errs[field] = "must be in MM-YYYY format"
		case "monthyear":
			errs[field] = "invalid MM-YYYY date"
		case "monthyearltefield":
			errs[field] = "must be earlier than or equal to " + ToSnakeCase(e.Param())
		case "gte":
			errs[field] = "must be >= 0"
		case "lte":
			errs[field] = "must be <= 100000"
		default:
			errs[field] = "invalid value"
		}
	}

	return errs
}
